package render

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// svgTestImageDocument collects SVG image elements at any depth. The renderer
// wraps page content in transform groups (and may add nested clipping groups),
// so tests must not assume that every image is a direct child of one fixed group.
type svgTestImageDocument struct {
	Images []svgTestImage
}

type svgTestImage struct {
	Href      string `xml:"href,attr"`
	Transform string `xml:"transform,attr"`
	ClipPath  string `xml:"clip-path,attr"`
	Width     int    `xml:"width,attr"`
	Height    int    `xml:"height,attr"`
}

func (document *svgTestImageDocument) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return io.ErrUnexpectedEOF
			}
			return err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local == "image" {
				var image svgTestImage
				if err := decoder.DecodeElement(&image, &element); err != nil {
					return err
				}
				document.Images = append(document.Images, image)
			}
		case xml.EndElement:
			if element.Name == start.Name {
				return nil
			}
		}
	}
}


func TestSVGTestImageDocumentDecodesNestedImages(t *testing.T) {
	const source = `<svg xmlns="http://www.w3.org/2000/svg">
		<g transform="translate(1 2)">
			<defs><clipPath id="clip"><path d="M0 0"/></clipPath></defs>
			<g clip-path="url(#clip)">
				<image href="data:image/png;base64,AA==" width="2" height="3" transform="matrix(1 0 0 -1 0 3)"/>
				<g><image href="data:image/png;base64,AQ==" width="4" height="5"/></g>
			</g>
		</g>
	</svg>`
	var document svgTestImageDocument
	if err := xml.Unmarshal([]byte(source), &document); err != nil {
		t.Fatalf("decode nested SVG images: %v", err)
	}
	if len(document.Images) != 2 {
		t.Fatalf("decoded SVG image count = %d; want 2", len(document.Images))
	}
	if document.Images[0].Href != "data:image/png;base64,AA==" ||
		document.Images[0].Width != 2 || document.Images[0].Height != 3 ||
		document.Images[0].Transform != "matrix(1 0 0 -1 0 3)" {
		t.Errorf("first nested SVG image = %+v; attributes were not preserved", document.Images[0])
	}
	if document.Images[1].Href != "data:image/png;base64,AQ==" ||
		document.Images[1].Width != 4 || document.Images[1].Height != 5 {
		t.Errorf("second nested SVG image = %+v; attributes were not preserved", document.Images[1])
	}
}

func TestSVGTestImageDocumentRejectsTruncatedXML(t *testing.T) {
	const source = `<svg xmlns="http://www.w3.org/2000/svg"><g><image href="data:image/png;base64,AA=="`
	var document svgTestImageDocument
	if err := xml.Unmarshal([]byte(source), &document); err == nil {
		t.Fatal("decoding truncated SVG unexpectedly succeeded")
	}
}


func TestRenderEPSFilledRectangle(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 10 20 30 40\nnewpath 15 25 moveto 25 25 lineto 25 35 lineto 15 35 lineto closepath 1 0 0 setrgbcolor fill\n%%EOF\n")
	surface,info,err:=Render(source,Options{})
	if err!=nil{t.Fatal(err)}
	if info.Format.String()!="EPS"{t.Fatalf("format = %v; want EPS",info.Format)}
	if got:=surface.Bounds().Size();got!=(image.Point{X:20,Y:20}){t.Fatalf("surface size = %v; want 20x20",got)}
	if got:=surface.RGBA().RGBAAt(10,10);got!=(color.RGBA{R:255,A:255}){t.Fatalf("center pixel = %+v; want opaque blue",got)}
	for _,point:=range []image.Point{{X:0,Y:0},{X:19,Y:19}} { if got:=surface.RGBA().RGBAAt(point.X,point.Y);got.A!=0{t.Fatalf("outside pixel at %v = %+v; want transparent",point,got)} }
}

// TestRenderEPSSingularCTMCollapsedSegmentPreservesFollowingStrokeAcrossBackends
// compares a collapsed nonzero source segment with its explicit device-space
// equivalent. The following visible segment must survive every cap style.
func TestRenderEPSSingularCTMCollapsedSegmentPreservesFollowingStrokeAcrossBackends(t *testing.T) {
	for _, cap := range []struct {
		name string
		value int
	}{
		{name: "butt", value: 0},
		{name: "round", value: 1},
		{name: "square", value: 2},
	} {
		t.Run(cap.name, func(t *testing.T) {
			const header = `%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 8
1 0 0 setrgbcolor
2 setlinewidth
`
			collapsed := []byte(header + fmt.Sprintf(`%d setlinecap
[1 0 0 0 2 3] concat
newpath 0 0 moveto 0 4 lineto 10 4 lineto stroke
%%EOF
`, cap.value))
			deviceReference := []byte(header + fmt.Sprintf(`%d setlinecap
newpath 2 3 moveto 2 3 lineto 12 3 lineto stroke
%%EOF
`, cap.value))

			var gotPNG, wantPNG bytes.Buffer
			if _, err := RenderPNG(collapsed, &gotPNG, Options{}); err != nil {
				t.Fatalf("RenderPNG singular-CTM EPS: %v", err)
			}
			if _, err := RenderPNG(deviceReference, &wantPNG, Options{}); err != nil {
				t.Fatalf("RenderPNG device-space reference EPS: %v", err)
			}
			gotImage, err := png.Decode(bytes.NewReader(gotPNG.Bytes()))
			if err != nil {
				t.Fatalf("decode singular-CTM PNG: %v", err)
			}
			wantImage, err := png.Decode(bytes.NewReader(wantPNG.Bytes()))
			if err != nil {
				t.Fatalf("decode device-space PNG: %v", err)
			}
			if !reflect.DeepEqual(gotImage.Bounds(), wantImage.Bounds()) {
				t.Fatalf("PNG bounds differ: got %v, want %v", gotImage.Bounds(), wantImage.Bounds())
			}
			for y := gotImage.Bounds().Min.Y; y < gotImage.Bounds().Max.Y; y++ {
				for x := gotImage.Bounds().Min.X; x < gotImage.Bounds().Max.X; x++ {
					got := color.RGBAModel.Convert(gotImage.At(x, y)).(color.RGBA)
					want := color.RGBAModel.Convert(wantImage.At(x, y)).(color.RGBA)
					if got != want {
						t.Fatalf("PNG pixel (%d,%d) differs for %s cap: got %+v, want %+v",
							x, y, cap.name, got, want)
					}
				}
			}

			var gotSVG, wantSVG bytes.Buffer
			if _, err := RenderSVG(collapsed, &gotSVG, Options{}); err != nil {
				t.Fatalf("RenderSVG singular-CTM EPS: %v", err)
			}
			if _, err := RenderSVG(deviceReference, &wantSVG, Options{}); err != nil {
				t.Fatalf("RenderSVG device-space reference EPS: %v", err)
			}
			// SVG may encode the same page-space geometry in two valid ways:
			// retain the page Y-flip as a path transform, or fold it into the
			// path coordinates when the singular stroke fallback has already
			// moved the path into device space. Compare the resulting geometry,
			// not byte serialization against the reference's transform choice.
			wantPath := `d="M 2.000000000 5.000000000 L 2.000000000 5.000000000 L 12.000000000 5.000000000"`
			if !strings.Contains(gotSVG.String(), wantPath) {
				t.Fatalf("SVG singular-CTM path was not serialized in the expected page coordinates for %s cap: %s",
					cap.name, gotSVG.String())
			}
			if !strings.Contains(gotSVG.String(), `stroke-linecap="`+cap.name+`"`) {
				t.Fatalf("SVG lost %s line cap in singular-CTM fallback: %s", cap.name, gotSVG.String())
			}

			var gotPDF, wantPDF bytes.Buffer
			if _, err := RenderPDF(collapsed, &gotPDF, Options{}); err != nil {
				t.Fatalf("RenderPDF singular-CTM EPS: %v", err)
			}
			if _, err := RenderPDF(deviceReference, &wantPDF, Options{}); err != nil {
				t.Fatalf("RenderPDF device-space reference EPS: %v", err)
			}
			// PDF writers may choose different but equivalent content-stream
			// encodings for paths whose page transform has been folded into
			// device coordinates. Do not require byte-identical PDF files;
			// the Poppler regression below compares their rendered pixels.
			if !bytes.HasPrefix(gotPDF.Bytes(), []byte("%PDF-")) {
				t.Fatalf("singular-CTM PDF has no PDF header for %s cap", cap.name)
			}
			if !bytes.HasPrefix(wantPDF.Bytes(), []byte("%PDF-")) {
				t.Fatalf("device-space reference PDF has no PDF header for %s cap", cap.name)
			}
			for _, output := range []struct {
				name string
				data []byte
			}{{"SVG", gotSVG.Bytes()}, {"PDF", gotPDF.Bytes()}} {
				serialized := strings.ToLower(string(output.data))
				for _, invalid := range []string{"nan", "infinity", " inf", "-inf", "+inf"} {
					if strings.Contains(serialized, invalid) {
						t.Fatalf("%s serialized a non-finite coordinate for %s cap (%q): %s",
							output.name, cap.name, invalid, output.data)
					}
				}
			}
		})
	}
}

// TestRenderEPSSingularCTMCollapsedDashedStrokePreservesPhaseAcrossBackends
// compares the collapsed path with an explicit zero-device-length
// reference while the initial dash phase lies inside an off interval.
func TestRenderEPSSingularCTMCollapsedDashedStrokePreservesPhaseAcrossBackends(t *testing.T) {
	for _, cap := range []struct {
		name  string
		value int
	}{{"butt", 0}, {"round", 1}, {"square", 2}} {
		t.Run(cap.name, func(t *testing.T) {
			const header = `%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 8
1 0 0 setrgbcolor
2 setlinewidth
[3 2] 4 setdash
`
			collapsed := []byte(header + fmt.Sprintf(`%d setlinecap
[1 0 0 0 2 3] concat
newpath 0 0 moveto 0 4 lineto 10 4 lineto stroke
%%EOF
`, cap.value))
			deviceReference := []byte(header + fmt.Sprintf(`%d setlinecap
newpath 2 3 moveto 2 3 lineto 12 3 lineto stroke
%%EOF
`, cap.value))

			var gotPNG, wantPNG bytes.Buffer
			if _, err := RenderPNG(collapsed, &gotPNG, Options{}); err != nil {
				t.Fatalf("RenderPNG singular-CTM dashed EPS: %v", err)
			}
			if _, err := RenderPNG(deviceReference, &wantPNG, Options{}); err != nil {
				t.Fatalf("RenderPNG device-space dashed reference: %v", err)
			}
			gotImage, err := png.Decode(bytes.NewReader(gotPNG.Bytes()))
			if err != nil {
				t.Fatalf("decode singular-CTM dashed PNG: %v", err)
			}
			wantImage, err := png.Decode(bytes.NewReader(wantPNG.Bytes()))
			if err != nil {
				t.Fatalf("decode device-space dashed PNG: %v", err)
			}
			if !reflect.DeepEqual(gotImage.Bounds(), wantImage.Bounds()) {
				t.Fatalf("dashed PNG bounds differ: got %v, want %v", gotImage.Bounds(), wantImage.Bounds())
			}
			painted := 0
			for y := gotImage.Bounds().Min.Y; y < gotImage.Bounds().Max.Y; y++ {
				for x := gotImage.Bounds().Min.X; x < gotImage.Bounds().Max.X; x++ {
					got := color.RGBAModel.Convert(gotImage.At(x, y)).(color.RGBA)
					want := color.RGBAModel.Convert(wantImage.At(x, y)).(color.RGBA)
					if got != want {
						t.Fatalf("dashed PNG pixel (%d,%d) differs for %s cap: got %+v, want %+v",
							x, y, cap.name, got, want)
					}
					if got.A != 0 {
						painted++
					}
				}
			}
			if painted == 0 {
				t.Fatalf("singular-CTM dashed stroke painted no pixels for %s cap", cap.name)
			}

			var gotSVG bytes.Buffer
			if _, err := RenderSVG(collapsed, &gotSVG, Options{}); err != nil {
				t.Fatalf("RenderSVG singular-CTM dashed EPS: %v", err)
			}
			svg := gotSVG.String()
			if strings.Contains(svg, "stroke-dasharray=") {
				t.Fatalf("SVG delegated singular-CTM dash styling instead of expanding runs: %s", svg)
			}
			for _, fragment := range []string{
				"M 3.000000000 5.000000000 L 6.000000000 5.000000000",
				"M 8.000000000 5.000000000 L 11.000000000 5.000000000",
				`stroke-linecap="` + cap.name + `"`,
			} {
				if !strings.Contains(svg, fragment) {
					t.Fatalf("SVG omitted expected phase-expanded dash geometry %q for %s cap: %s",
						fragment, cap.name, svg)
				}
			}

			var pdf bytes.Buffer
			if _, err := RenderPDF(collapsed, &pdf, Options{}); err != nil {
				t.Fatalf("RenderPDF singular-CTM dashed EPS: %v", err)
			}
			if !bytes.HasPrefix(pdf.Bytes(), []byte("%PDF-")) {
				t.Fatalf("singular-CTM dashed PDF has no PDF header for %s cap", cap.name)
			}
			serialized := strings.ToLower(string(pdf.Bytes()))
			for _, invalid := range []string{"nan", "infinity", " inf", "-inf", "+inf"} {
				if strings.Contains(serialized, invalid) {
					t.Fatalf("PDF serialized non-finite data for %s cap (%q)", cap.name, invalid)
				}
			}
		})
	}
}

// TestRenderPDFEPSSingularCTMCollapsedStrokeWithPoppler compares the
// independent Poppler rasterization of singular-CTM output with an equivalent
// explicitly device-space EPS reference.
func TestRenderPDFEPSSingularCTMCollapsedStrokeWithPoppler(t *testing.T) {
	pdftoppm, err := exec.LookPath("pdftoppm")
	if err != nil {
		t.Skip("pdftoppm is not installed; install poppler-utils for independent PDF raster validation")
	}

	for _, cap := range []struct {
		name  string
		value int
	}{
		{name: "butt", value: 0},
		{name: "round", value: 1},
		{name: "square", value: 2},
	} {
		t.Run(cap.name, func(t *testing.T) {
			const header = `%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 8
1 0 0 setrgbcolor
2 setlinewidth
`
			collapsed := []byte(header + fmt.Sprintf(`%d setlinecap
[1 0 0 0 2 3] concat
newpath 0 0 moveto 0 4 lineto 10 4 lineto stroke
%%EOF
`, cap.value))
			deviceReference := []byte(header + fmt.Sprintf(`%d setlinecap
newpath 2 3 moveto 2 3 lineto 12 3 lineto stroke
%%EOF
`, cap.value))

			rasterize := func(name string, source []byte) image.Image {
				t.Helper()
				var pdf bytes.Buffer
				if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
					t.Fatalf("RenderPDF %s: %v", name, err)
				}
				dir := t.TempDir()
				pdfPath := filepath.Join(dir, name+".pdf")
				if err := os.WriteFile(pdfPath, pdf.Bytes(), 0600); err != nil {
					t.Fatalf("write %s PDF: %v", name, err)
				}
				prefix := filepath.Join(dir, name)
				command := exec.Command(pdftoppm, "-r", "72", "-singlefile", "-png", pdfPath, prefix)
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("pdftoppm %s: %v\n%s", name, err, output)
				}
				file, err := os.Open(prefix + ".png")
				if err != nil {
					t.Fatalf("open %s Poppler raster: %v", name, err)
				}
				defer file.Close()
				decoded, err := png.Decode(file)
				if err != nil {
					t.Fatalf("decode %s Poppler raster: %v", name, err)
				}
				return decoded
			}

			got := rasterize("singular-ctm", collapsed)
			want := rasterize("device-reference", deviceReference)
			if got.Bounds() != want.Bounds() {
				t.Fatalf("Poppler bounds differ for %s cap: got %v, want %v",
					cap.name, got.Bounds(), want.Bounds())
			}
			painted := 0
			for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
				for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
					gotPixel := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					wantPixel := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
					if gotPixel != wantPixel {
						t.Fatalf("Poppler pixel (%d,%d) differs for %s cap: got %+v, want %+v",
							x, y, cap.name, gotPixel, wantPixel)
					}
					if gotPixel.R < 245 || gotPixel.G < 245 || gotPixel.B < 245 {
						painted++
					}
				}
			}
			if painted == 0 {
				t.Fatalf("Poppler rendered no visible stroke pixels for %s cap", cap.name)
			}
		})
	}
}

func TestRenderPNGAndJPEG(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\nnewpath 1 1 moveto 7 1 lineto 7 7 lineto 1 7 lineto closepath 0 0 1 setrgbcolor fill\n")
	var pngBytes bytes.Buffer
	if _,err:=RenderPNG(source,&pngBytes,Options{});err!=nil{t.Fatal(err)}
	decoded,err:=png.Decode(&pngBytes);if err!=nil{t.Fatal(err)}
	r,g,b,a:=decoded.At(4,4).RGBA()
	if r!=0||g!=0||b!=65535||a!=65535{t.Fatalf("PNG center pixel channels = %d,%d,%d,%d; want opaque blue",r,g,b,a)}
	var jpegBytes bytes.Buffer
	if _,err:=RenderJPEG(source,&jpegBytes,85,nil,Options{});err!=nil{t.Fatal(err)}
	if len(jpegBytes.Bytes())<2||jpegBytes.Bytes()[0]!=0xff||jpegBytes.Bytes()[1]!=0xd8{t.Fatalf("JPEG output has invalid signature: %x",jpegBytes.Bytes()[:2])}
}

// TestRenderEPSAffineDashedStrokePreservesNestedClipChainsAcrossBackends exercises
// an actual EPS program with a sheared CTM, intersecting nonzero/even-odd clips,
// and an expanded dashed stroke through raster and vector renderers.
func TestRenderEPSAffineDashedStrokePreservesNestedClipChainsAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
[1 0.5 0.25 1 2 1] concat
newpath 0 0 moveto 20 0 lineto 20 10 lineto 0 10 lineto closepath clip
newpath 2 2 moveto 18 2 lineto 10 8 lineto closepath eoclip
4 1 12 8 rectclip
1 0 0 setrgbcolor
2 setlinewidth
1 setlinecap
[3 2] 0 setdash
newpath 0 5 moveto 20 5 lineto stroke
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG nested affine dashed EPS: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode nested affine dashed EPS PNG: %v", err)
	}
	painted := 0
	for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
		for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
			if pixel.A == 0 {
				continue
			}
			painted++
			if pixel.R != 255 || pixel.G != 0 || pixel.B != 0 {
				t.Fatalf("unexpected non-red pixel at (%d,%d): %+v", x, y, pixel)
			}
		}
	}
	if painted == 0 || painted >= decoded.Bounds().Dx()*decoded.Bounds().Dy() {
		t.Fatalf("raster painted pixel count = %d; want nonempty output constrained by both clips", painted)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG nested affine dashed EPS: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<clipPath id="); got != 3 {
		t.Fatalf("SVG clip path count = %d; want three chained affine clip regions: %s", got, svg)
	}
	if !strings.Contains(svg, "clip-rule=\"evenodd\"") {
		t.Fatalf("SVG omitted even-odd rule for the inner EPS clip: %s", svg)
	}
	if got := strings.Count(svg, `clip-path="url(#clip-`); got != 3 {
		t.Fatalf("SVG clip reference count = %d; want two nested clip links plus the paint path reference: %s", got, svg)
	}
	// Page content is wrapped in a transform group only when the page/device
	// coordinate mapping is non-identity. With an identity mapping, <defs> and
	// paint paths are direct children of <svg>; collect both layouts.
	var clipDocument struct {
		Definitions []struct {
			ClipPaths []struct {
				ID string `xml:"id,attr"`
				Paths []struct {
					ClipPath string `xml:"clip-path,attr"`
				} `xml:"path"`
			} `xml:"clipPath"`
		} `xml:"defs"`
		Paths []struct {
			Fill string `xml:"fill,attr"`
			Stroke string `xml:"stroke,attr"`
			ClipPath string `xml:"clip-path,attr"`
		} `xml:"path"`
		Groups []struct {
			Definitions []struct {
				ClipPaths []struct {
					ID string `xml:"id,attr"`
					Paths []struct {
						ClipPath string `xml:"clip-path,attr"`
					} `xml:"path"`
				} `xml:"clipPath"`
			} `xml:"defs"`
			Paths []struct {
				Fill string `xml:"fill,attr"`
				Stroke string `xml:"stroke,attr"`
				ClipPath string `xml:"clip-path,attr"`
			} `xml:"path"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(svgOutput.Bytes(), &clipDocument); err != nil {
		t.Fatalf("decode nested affine dashed EPS SVG clip chain: %v", err)
	}
	clipDefinitions := make([]struct {
		ID string `xml:"id,attr"`
		Paths []struct {
			ClipPath string `xml:"clip-path,attr"`
		} `xml:"path"`
	}, 0, 3)
	paintPaths := make([]struct {
		Fill string `xml:"fill,attr"`
		Stroke string `xml:"stroke,attr"`
		ClipPath string `xml:"clip-path,attr"`
	}, 0)
	for _, definition := range clipDocument.Definitions {
		clipDefinitions = append(clipDefinitions, definition.ClipPaths...)
	}
	paintPaths = append(paintPaths, clipDocument.Paths...)
	for _, group := range clipDocument.Groups {
		for _, definition := range group.Definitions {
			clipDefinitions = append(clipDefinitions, definition.ClipPaths...)
		}
		paintPaths = append(paintPaths, group.Paths...)
	}
	if len(clipDefinitions) != 3 {
		t.Fatalf("decoded SVG clip definitions = %d; want three: %+v", len(clipDefinitions), clipDefinitions)
	}
	if len(clipDefinitions[0].Paths) != 1 || clipDefinitions[0].Paths[0].ClipPath != "" ||
		len(clipDefinitions[1].Paths) != 1 || clipDefinitions[1].Paths[0].ClipPath != "url(#"+clipDefinitions[0].ID+")" ||
		len(clipDefinitions[2].Paths) != 1 || clipDefinitions[2].Paths[0].ClipPath != "url(#"+clipDefinitions[1].ID+")" {
		t.Fatalf("SVG clip definitions do not form the expected source-ordered nested chain: %+v", clipDefinitions)
	}
	paintReferencesFinalClip := false
	for _, path := range paintPaths {
		if path.Fill == "none" && path.Stroke != "" && path.ClipPath == "url(#"+clipDefinitions[2].ID+")" {
			paintReferencesFinalClip = true
			break
		}
	}
	if !paintReferencesFinalClip {
		t.Fatalf("SVG stroked paint path does not reference the final nested clip %q: %+v", clipDefinitions[2].ID, paintPaths)
	}
	if !strings.Contains(svg, "stroke-linecap=\"round\"") || strings.Contains(svg, "stroke-dasharray=") {
		t.Fatalf("SVG did not preserve round caps with explicit affine dash runs: %s", svg)
	}
	if !strings.Contains(svg, "matrix(1.000000000 -0.500000000 0.250000000 -1.000000000") {
		t.Fatalf("SVG omitted the EPS/page-composed affine transform: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF nested affine dashed EPS: %v", err)
	}
	pdf := pdfOutput.String()
	operators, err := pdfContentOperators(pdf)
	if err != nil {
		t.Fatalf("read nested affine dashed EPS PDF operators: %v", err)
	}
	nonzeroClips, evenOddClips := 0, 0
	clipOperatorIndices := make([]int, 0, 3)
	strokeOperatorIndex := -1
	for index, operator := range operators {
		switch operator {
		case "W":
			nonzeroClips++
			clipOperatorIndices = append(clipOperatorIndices, index)
		case "W*":
			evenOddClips++
			clipOperatorIndices = append(clipOperatorIndices, index)
		case "S":
			if strokeOperatorIndex < 0 {
				strokeOperatorIndex = index
			}
		}
	}
	if nonzeroClips != 2 || evenOddClips != 1 {
		t.Fatalf("PDF clip operators W/W* = %d/%d; want two nonzero and one even-odd clip: %v", nonzeroClips, evenOddClips, operators)
	}
	if len(clipOperatorIndices) != 3 ||
		operators[clipOperatorIndices[0]] != "W" ||
		operators[clipOperatorIndices[1]] != "W*" ||
		operators[clipOperatorIndices[2]] != "W" ||
		strokeOperatorIndex <= clipOperatorIndices[2] {
		t.Fatalf("PDF did not apply nonzero/even-odd/nonzero clip chain in source order before the dashed stroke: clip indices %v, stroke index %d, operators: %v", clipOperatorIndices, strokeOperatorIndex, operators)
	}
	if !containsString(operators, "cm") || !containsString(operators, "S") {
		t.Fatalf("PDF omitted affine transform or explicit dashed stroke path: %v", operators)
	}
	if strings.Contains(pdf, "[3.000000 2.000000] 0.000000 d") {
		t.Fatalf("PDF emitted native dash styling instead of expanded affine dash geometry: %s", pdf)
	}
}

// TestRenderEPSGRestoreRestoresClipForSubsequentPaint verifies that a clip
// introduced inside gsave constrains only the saved-state paint and is removed
// by grestore for raster, SVG and PDF output.
func TestRenderEPSGRestoreRestoresClipForSubsequentPaint(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
newpath 2 2 moveto 22 2 lineto 22 14 lineto 2 14 lineto closepath clip
gsave
8 5 8 6 rectclip
1 0 0 setrgbcolor
0 0 24 16 rectfill
grestore
0 0 1 setrgbcolor
0 0 24 16 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG gsave/grestore clipping EPS: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode gsave/grestore clipping PNG: %v", err)
	}
	for _, sample := range []struct {
		point image.Point
		want color.RGBA
		name string
	}{
		{point: image.Pt(4, 8), want: color.RGBA{B: 255, A: 255}, name: "inside outer clip, outside restored inner clip"},
		{point: image.Pt(12, 8), want: color.RGBA{B: 255, A: 255}, name: "inside both clips after later blue paint"},
		{point: image.Pt(1, 8), want: color.RGBA{}, name: "outside outer clip"},
	} {
		got := color.RGBAModel.Convert(decoded.At(sample.point.X, sample.point.Y)).(color.RGBA)
		if got != sample.want {
			t.Errorf("%s pixel at %v = %+v; want %+v", sample.name, sample.point, got, sample.want)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG gsave/grestore clipping EPS: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<clipPath id="); got != 3 {
		t.Fatalf("SVG clipPath count = %d; want two clips for the saved paint and one restored outer clip: %s", got, svg)
	}
	bluePaint := strings.Index(svg, `fill="#0000ff"`)
	if bluePaint < 0 {
		t.Fatalf("SVG omitted the post-grestore blue paint: %s", svg)
	}
	bluePathStart := strings.LastIndex(svg[:bluePaint], "<path ")
	bluePathEnd := strings.Index(svg[bluePaint:], "/>")
	if bluePathStart < 0 || bluePathEnd < 0 {
		t.Fatalf("SVG post-grestore blue path is malformed: %s", svg)
	}
	bluePath := svg[bluePathStart : bluePaint+bluePathEnd+2]
	if !strings.Contains(bluePath, `clip-path="url(#clip-1-0)"`) {
		t.Fatalf("post-grestore blue path did not retain only the outer clip: %s", bluePath)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF gsave/grestore clipping EPS: %v", err)
	}
	operators, err := pdfContentOperators(pdfOutput.String())
	if err != nil {
		t.Fatalf("read gsave/grestore clipping PDF operators: %v", err)
	}
	clipOperators, restoreOperators := 0, 0
	clipIndices := make([]int, 0, 3)
	fillIndices := make([]int, 0, 2)
	restoreIndices := make([]int, 0, 4)
	for index, operator := range operators {
		if operator == "W" || operator == "W*" {
			clipOperators++
			clipIndices = append(clipIndices, index)
		}
		if operator == "f" || operator == "f*" {
			fillIndices = append(fillIndices, index)
		}
		if operator == "Q" {
			restoreOperators++
			restoreIndices = append(restoreIndices, index)
		}
	}
	if clipOperators != 3 {
		t.Errorf("PDF emitted %d clip operators; want two for the saved paint and one for the restored outer clip: %v", clipOperators, operators)
	}
	if restoreOperators < 2 {
		t.Errorf("PDF emitted %d graphics-state restores; want paint-level restores for both operations: %v", restoreOperators, operators)
	}
	if len(fillIndices) != 2 || len(clipIndices) != 3 {
		t.Errorf("PDF fill/clip operator counts = %d/%d; want two fills and three clips: %v", len(fillIndices), len(clipIndices), operators)
	} else {
		firstPaintClips, restoredPaintClips := 0, 0
		for _, clipIndex := range clipIndices {
			if clipIndex < fillIndices[0] {
				firstPaintClips++
			} else if clipIndex > fillIndices[0] && clipIndex < fillIndices[1] {
				restoredPaintClips++
			}
		}
		if firstPaintClips != 2 || restoredPaintClips != 1 {
			t.Errorf("PDF clip scope leaked across grestore: first paint has %d clips and restored paint has %d; want 2 then 1: %v", firstPaintClips, restoredPaintClips, operators)
		}
		restoredBetweenPaints := false
		for _, restoreIndex := range restoreIndices {
			if restoreIndex > fillIndices[0] && restoreIndex < fillIndices[1] {
				restoredBetweenPaints = true
				break
			}
		}
		if !restoredBetweenPaints {
			t.Errorf("PDF did not restore graphics state between clipped red paint and post-grestore blue paint: %v", operators)
		}
	}

}

func TestRenderEPSRectClipToPNG(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n0 0 4 4 rectclip\n1 0 0 setrgbcolor\n0 0 8 8 rectfill\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderPNG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	inside := color.RGBAModel.Convert(decoded.At(2, 6)).(color.RGBA)
	if inside != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside rectclip = %+v; want opaque red", inside)
	}
	outside := color.RGBAModel.Convert(decoded.At(6, 6)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside rectclip = %+v; want transparent", outside)
	}
}

func TestRenderEPSIntersectingRectClipsAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
1 1 10 10 rectclip
3 3 4 4 rectclip
1 0 0 setrgbcolor
0 0 12 12 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	inside := color.RGBAModel.Convert(decoded.At(5, 8)).(color.RGBA)
	if inside != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel in intersected clip = %+v; want opaque red", inside)
	}
	outside := color.RGBAModel.Convert(decoded.At(2, 8)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside intersected clip = %+v; want transparent", outside)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if got := strings.Count(svg.String(), "<clipPath id="); got != 2 {
		t.Fatalf("SVG clip path count = %d; want two intersecting clip regions: %s", got, svg.String())
	}
	if !strings.Contains(svg.String(), `clip-path="url(#clip-`) {
		t.Fatalf("SVG does not chain the second clip region to the first: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	clipOperators := 0
	for _, operator := range operators {
		if operator == "W" {
			clipOperators++
		}
	}
	if clipOperators != 2 {
		t.Fatalf("PDF nonzero clip operator count = %d; want two intersecting regions: %v", clipOperators, operators)
	}
}

func TestRenderEPSRectClipWithNegativeWidthAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
5 1 -4 4 rectclip
1 0 0 setrgbcolor
0 0 12 12 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	inside := color.RGBAModel.Convert(decoded.At(2, 8)).(color.RGBA)
	if inside != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside negative-width rectclip = %+v; want opaque red", inside)
	}
	outside := color.RGBAModel.Convert(decoded.At(7, 8)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside negative-width rectclip = %+v; want transparent", outside)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted negative-width rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted nonzero rectangle clipping operator: %v", operators)
	}
}

func TestRenderEPSRectClipWithShearedCTMAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 16
[1 0.5 0.5 1 0 0] concat
2 2 4 4 rectclip
1 0 0 setrgbcolor
0 0 16 16 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	inside := color.RGBAModel.Convert(decoded.At(6, 10)).(color.RGBA)
	if inside != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside sheared rectclip = %+v; want opaque red", inside)
	}
	outside := color.RGBAModel.Convert(decoded.At(3, 10)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside sheared rectclip = %+v; want transparent", outside)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted sheared rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted nonzero sheared rectangle clipping operator: %v", operators)
	}
}

// TestRenderAffineDashedEPSFixtureAcrossBackends exercises an actual checked-in
// EPS file through PNG, JPEG, SVG, and PDF rather than constructing paint
// operations directly in the test.
// TestRenderSetDashEquivalentPhasesAcrossVectorBackends verifies that
// phase values separated by complete dash-pattern cycles produce identical
// geometry after PostScript interpretation, not only in graphics.DashPath.
func TestRenderSetDashEquivalentPhasesAcrossVectorBackends(t *testing.T) {
	phaseGroups := []struct {
		name   string
		values []string
	}{
		{name: "same on interval after cycles", values: []string{"0.5", "10.5", "-4.5"}},
		{name: "same off interval boundary", values: []string{"3", "-2", "8"}},
	}
	for _, group := range phaseGroups {
		t.Run(group.name, func(t *testing.T) {
			var wantSVG, wantPDF []float64
			for index, phase := range group.values {
				source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 30 10\n" +
					"[3 2] " + phase + " setdash\nnewpath 0 5 moveto 25 5 lineto stroke\n%%EOF\n")
				var svg bytes.Buffer
				if _, err := RenderSVG(source, &svg, Options{}); err != nil {
					t.Fatalf("RenderSVG phase %s: %v", phase, err)
				}
				svgStart := strings.Index(svg.String(), "<path d=\"")
				if svgStart < 0 {
					t.Fatalf("SVG phase %s has no path data: %s", phase, svg.String())
				}
				svgStart += len("<path d=\"")
				svgEnd := strings.Index(svg.String()[svgStart:], "\"")
				if svgEnd < 0 {
					t.Fatalf("SVG phase %s has unterminated path data", phase)
				}
				svgCoordinates, err := svgPathCoordinateValues(svg.String()[svgStart : svgStart+svgEnd])
				if err != nil {
					t.Fatalf("parse SVG phase %s path: %v", phase, err)
				}

				var pdf bytes.Buffer
				if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
					t.Fatalf("RenderPDF phase %s: %v", phase, err)
				}
				pdfCoordinates, err := pdfPathCoordinates(pdf.String())
				if err != nil {
					t.Fatalf("parse PDF phase %s path: %v", phase, err)
				}
				if !reflect.DeepEqual(svgCoordinates, pdfCoordinates) {
					t.Fatalf("phase %s SVG/PDF path coordinates differ: SVG=%v PDF=%v", phase, svgCoordinates, pdfCoordinates)
				}
				if index == 0 {
					wantSVG, wantPDF = svgCoordinates, pdfCoordinates
					continue
				}
				if !reflect.DeepEqual(svgCoordinates, wantSVG) || !reflect.DeepEqual(pdfCoordinates, wantPDF) {
					t.Fatalf("equivalent phase %s changed vector geometry: SVG=%v (want %v), PDF=%v (want %v)",
						phase, svgCoordinates, wantSVG, pdfCoordinates, wantPDF)
				}
			}
		})
	}
}

func TestRenderAffineDashedEPSFixtureAcrossBackends(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/affine-dashed-stroke.eps")
	if err != nil { t.Fatalf("read affine dashed EPS fixture: %v", err) }

	var pngOutput bytes.Buffer
	pngInfo, err := RenderPNG(source, &pngOutput, Options{})
	if err != nil { t.Fatalf("RenderPNG: %v", err) }
	if pngInfo.Format.String() != "EPS" { t.Fatalf("PNG source format = %v; want EPS", pngInfo.Format) }
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	if got := decoded.Bounds().Size(); got != (image.Point{X: 40, Y: 30}) {
		t.Fatalf("PNG fixture dimensions = %v; want 40x30", got)
	}
	var painted, redPainted, nonRedPainted int
	for y := 0; y < decoded.Bounds().Dy(); y++ {
		for x := 0; x < decoded.Bounds().Dx(); x++ {
			pixel := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
			if pixel.A == 0 {
				continue
			}
			painted++
			if pixel.R == 255 && pixel.G == 0 && pixel.B == 0 {
				redPainted++
			} else {
				nonRedPainted++
			}
		}
	}
	if painted == 0 || painted >= 40*30 {
		t.Fatalf("PNG fixture painted pixel count = %d; want a nonempty clipped stroke", painted)
	}
	if redPainted != painted || nonRedPainted != 0 {
		t.Fatalf("PNG fixture red/non-red painted pixels = %d/%d; want every painted pixel to match the EPS red stroke", redPainted, nonRedPainted)
	}

	// The first two dash runs must paint while the intervening dash gap stays
	// transparent. These interior samples avoid antialiased stroke boundaries.
	for _, point := range []image.Point{{X: 6, Y: 22}, {X: 11, Y: 20}} {
		pixel := color.RGBAModel.Convert(decoded.At(point.X, point.Y)).(color.RGBA)
		if pixel != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("PNG fixture dash sample at %v = %+v; want opaque red", point, pixel)
		}
	}
	gap := color.RGBAModel.Convert(decoded.At(8, 21)).(color.RGBA)
	if gap.A != 0 {
		t.Errorf("PNG fixture dash-gap sample = %+v; want transparent", gap)
	}
	// The source stroke continues beyond the x=22 clipping edge. This sample
	// lies on that continuation and must be removed by the transformed clip.
	clipped := color.RGBAModel.Convert(decoded.At(28, 11)).(color.RGBA)
	if clipped.A != 0 {
		t.Errorf("PNG fixture clipped-stroke sample = %+v; want transparent", clipped)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 90, nil, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	if data := jpegOutput.Bytes(); len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 || data[len(data)-2] != 0xff || data[len(data)-1] != 0xd9 {
		t.Fatalf("JPEG fixture output has invalid SOI/EOI markers")
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
	svg := svgOutput.String()
	for _, fragment := range []string{
		"<clipPath id=",
		`transform="matrix(1.000000000 -0.500000000 0.250000000 -1.000000000 4.000000000 27.000000000)"`,
		`stroke-width="2.000000"`,
	} {
		if !strings.Contains(svg, fragment) { t.Errorf("SVG fixture output omitted %q: %s", fragment, svg) }
	}

	// Parse the actual SVG XML and locate its red stroke path. Dash runs must
	// remain separate subpaths instead of collapsing into a continuous stroke.
	var svgDashPath string
	svgDecoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		token, decodeErr := svgDecoder.Token()
		if decodeErr == io.EOF { break }
		if decodeErr != nil { t.Fatalf("decode SVG fixture: %v", decodeErr) }
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "path" { continue }
		attributes := make(map[string]string, len(start.Attr))
		for _, attribute := range start.Attr { attributes[attribute.Name.Local] = attribute.Value }
		if attributes["stroke"] == "#ff0000" { svgDashPath = attributes["d"] }
	}
	if svgDashPath == "" { t.Fatalf("SVG fixture has no red stroke path: %s", svg) }
	expectedDashPath := "M 0.000000000 4.000000000 L 2.500000000 4.000000000 M 4.500000000 4.000000000 L 7.500000000 4.000000000 M 9.500000000 4.000000000 L 12.500000000 4.000000000 M 14.500000000 4.000000000 L 17.500000000 4.000000000 M 19.500000000 4.000000000 L 22.500000000 4.000000000 M 24.500000000 4.000000000 L 25.000000000 4.000000000"
	if svgDashPath != expectedDashPath {
		t.Fatalf("SVG dashed stroke path = %q; want exact phase-expanded geometry %q", svgDashPath, expectedDashPath)
	}
	svgDashRuns := strings.Count(svgDashPath, "M ")
	if svgDashRuns < 3 || strings.Count(svgDashPath, "L ") != svgDashRuns {
		t.Fatalf("SVG dashed stroke path = %q; want at least three independent move/line dash runs", svgDashPath)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
	pdf := pdfOutput.String()
	for _, fragment := range []string{
		"1.000000 -0.500000 0.250000 -1.000000 4.000000 27.000000 cm",
		"W\nn",
		"S\n",
	} {
		if !strings.Contains(pdf, fragment) { t.Errorf("PDF fixture output omitted %q: %s", fragment, pdf) }
	}
	pdfOperators, err := pdfContentOperators(pdf)
	if err != nil { t.Fatalf("read PDF fixture operators: %v", err) }
	lastClip, strokePaint := -1, -1
	for index, operator := range pdfOperators {
		if operator == "W" { lastClip = index }
		if operator == "S" { strokePaint = index }
	}
	if lastClip < 0 || strokePaint <= lastClip+1 {
		t.Fatalf("PDF fixture has no clipped stroke path: %v", pdfOperators)
	}
	strokeStart := lastClip + 2 // the token immediately after W n
	pdfDashRuns, pdfDashLines := 0, 0
	for _, operator := range pdfOperators[strokeStart:strokePaint] {
		if operator == "m" { pdfDashRuns++ }
		if operator == "l" { pdfDashLines++ }
	}
	if pdfDashRuns < 3 || pdfDashLines != pdfDashRuns {
		t.Fatalf("PDF dashed stroke has %d move and %d line segments; want at least three paired dash runs: %v", pdfDashRuns, pdfDashLines, pdfOperators[strokeStart:strokePaint])
	}
	expectedPDFDashPath := strings.Fields("0.000000 4.000000 m 2.500000 4.000000 l 4.500000 4.000000 m 7.500000 4.000000 l 9.500000 4.000000 m 12.500000 4.000000 l 14.500000 4.000000 m 17.500000 4.000000 l 19.500000 4.000000 m 22.500000 4.000000 l 24.500000 4.000000 m 25.000000 4.000000 l")
	if !reflect.DeepEqual(pdfOperators[strokeStart:strokePaint], expectedPDFDashPath) {
		t.Fatalf("PDF dashed stroke path = %v; want exact phase-expanded geometry %v", pdfOperators[strokeStart:strokePaint], expectedPDFDashPath)
	}
	if pdfDashRuns != svgDashRuns {
		t.Fatalf("SVG/PDF dash-run counts differ: SVG=%d PDF=%d", svgDashRuns, pdfDashRuns)
	}
}

func TestRenderEPSRectClipWithRotatedCTMAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 16
[0 1 -1 0 12 0] concat
2 2 4 4 rectclip
1 0 0 setrgbcolor
0 0 16 16 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	inside := color.RGBAModel.Convert(decoded.At(8, 11)).(color.RGBA)
	if inside != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside rotated rectclip = %+v; want opaque red", inside)
	}
	outside := color.RGBAModel.Convert(decoded.At(3, 11)).(color.RGBA)
	if outside.A != 0 {
		t.Fatalf("pixel outside rotated rectclip = %+v; want transparent", outside)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted rotated rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted nonzero rotated rectangle clipping operator: %v", operators)
	}
}

func TestRenderEPSRectClipWithZeroWidthAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
4 2 0 6 rectclip
1 0 0 setrgbcolor
0 0 12 12 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for _, point := range []image.Point{{X: 4, Y: 5}, {X: 8, Y: 5}} {
		got := color.RGBAModel.Convert(decoded.At(point.X, point.Y)).(color.RGBA)
		if got.A != 0 {
			t.Fatalf("pixel at %v after zero-width rectclip = %+v; want transparent", point, got)
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted zero-width rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted nonzero rectangle clipping operator for zero-width path: %v", operators)
	}
}

func TestRenderEPSRectClipWithZeroHeightAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
2 4 6 0 rectclip
1 0 0 setrgbcolor
0 0 12 12 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for _, point := range []image.Point{{X: 5, Y: 5}, {X: 5, Y: 8}} {
		got := color.RGBAModel.Convert(decoded.At(point.X, point.Y)).(color.RGBA)
		if got.A != 0 {
			t.Fatalf("pixel at %v after zero-height rectclip = %+v; want transparent", point, got)
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted zero-height rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted nonzero rectangle clipping operator for zero-height path: %v", operators)
	}
}

func TestRenderEPSRectClipWithZeroAreaAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
5 5 0 0 rectclip
1 0 0 setrgbcolor
0 0 12 12 rectfill
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for _, point := range []image.Point{{X: 1, Y: 1}, {X: 5, Y: 5}, {X: 10, Y: 10}} {
		got := color.RGBAModel.Convert(decoded.At(point.X, point.Y)).(color.RGBA)
		if got.A != 0 {
			t.Fatalf("pixel at %v after zero-area rectclip = %+v; want transparent", point, got)
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	if !strings.Contains(svg.String(), "<clipPath id=") {
		t.Fatalf("SVG omitted zero-area rectangle clip: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsString(operators, "W") {
		t.Fatalf("PDF omitted clipping operator for zero-area rectangle: %v", operators)
	}
}

func TestRenderRejectsMissingBoundsAndInvalidOptions(t *testing.T) {
	if _,_,err:=Render([]byte("%!PS\nnewpath"),Options{});err!=ErrMissingPageBounds{t.Fatalf("missing bounds error = %v",err)}
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n")
	if _,_,err:=Render(source,Options{Width:-1});err!=ErrInvalidOptions{t.Fatalf("invalid options error = %v",err)}
	if _,err:=RenderPNG(source,nil,Options{});err==nil{t.Fatal("RenderPNG accepted nil writer")}
	if _,err:=RenderJPEG(source,nil,80,nil,Options{});err==nil{t.Fatal("RenderJPEG accepted nil writer")}
}

func TestRenderValidatesOptionsBeforeParsingInput(t *testing.T) {
	// Invalid options take precedence over malformed input and are rejected
	// consistently by every backend that shares the render pipeline.
	invalid := Options{Width: -1}
	malformed := []byte("not a PostScript document")
	if _, _, err := Render(malformed, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("Render error = %v; want ErrInvalidOptions before parsing", err)
	}
	var output bytes.Buffer
	if _, err := RenderPNG(malformed, &output, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("RenderPNG error = %v; want ErrInvalidOptions before parsing", err)
	}
	output.Reset()
	if _, err := RenderJPEG(malformed, &output, 80, nil, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("RenderJPEG error = %v; want ErrInvalidOptions before parsing", err)
	}
	output.Reset()
	if _, err := RenderSVG(malformed, &output, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("RenderSVG error = %v; want ErrInvalidOptions before parsing", err)
	}
	output.Reset()
	if _, err := RenderPDF(malformed, &output, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("RenderPDF error = %v; want ErrInvalidOptions before parsing", err)
	}
}

func TestRenderPageAPIsValidateOptionsBeforeParsingInput(t *testing.T) {
	malformed := []byte("not a PostScript document")
	invalid := Options{Height: -1}
	if _, _, err := RenderPages(malformed, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("RenderPages error = %v; want ErrInvalidOptions before parsing", err)
	}
	if _, _, err := RenderPNGPages(malformed, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("RenderPNGPages error = %v; want ErrInvalidOptions before parsing", err)
	}
	if _, _, err := RenderJPEGPages(malformed, 80, nil, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("RenderJPEGPages error = %v; want ErrInvalidOptions before parsing", err)
	}
	if _, _, err := RenderSVGPages(malformed, invalid); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("RenderSVGPages error = %v; want ErrInvalidOptions before parsing", err)
	}
}

func TestRenderJPEGPagesQualityValidationPrecedesRenderOptions(t *testing.T) {
	_, _, err := RenderJPEGPages([]byte("not a PostScript document"), 0, nil, Options{Width: -1})
	if !errors.Is(err, raster.ErrInvalidJPEGQuality) {
		t.Fatalf("RenderJPEGPages error = %v; want ErrInvalidJPEGQuality before option validation and parsing", err)
	}
}

func TestRenderMapsPostScriptYAxisToRasterCoordinates(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
newpath 1 1 moveto 9 1 lineto 9 5 lineto 1 5 lineto closepath 0 1 0 setrgbcolor fill
`)
	surface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(5, 7); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("lower-page pixel = %+v; want opaque green", got)
	}
	if got := surface.RGBA().RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("upper-page pixel = %+v; want transparent", got)
	}
}


func TestRenderEPSSetGrayRectFill(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n0.25 setgray 2 2 6 6 rectfill\n")
	surface, _, err := Render(source, Options{})
	if err != nil { t.Fatal(err) }
	got := surface.RGBA().RGBAAt(5, 5)
	if got != (color.RGBA{R:64, G:64, B:64, A:255}) {
		t.Fatalf("gray rectfill pixel = %+v; want opaque 64 gray", got)
	}
}


func TestRenderEPSRectStrokeWithMatrix(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
0 0 1 setrgbcolor 1 setlinewidth
1 1 4 2 [1 0 0 1 12 0] rectstroke
1 10 2 2 rectfill
`)
	surface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	// The optional matrix is applied after rectangle construction. Its
	// translation must not move the rectangle away from x=1..5, y=1..3.
	if got := surface.RGBA().RGBAAt(1, 17); got.B != 255 || got.A != 255 {
		t.Fatalf("rectstroke edge = %+v; want opaque blue at original geometry", got)
	}
	// rectstroke's optional matrix is temporary and must not leak into the CTM.
	if got := surface.RGBA().RGBAAt(2, 9); got.B != 255 || got.A != 255 {
		t.Fatalf("subsequent rectfill = %+v; want opaque blue at untransformed coordinates", got)
	}
}

func TestSVGStrokeUsesInverseMappedGeometryAndClip(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}},
		ClipPaths: []graphics.ClipRegion{{
			Path: []graphics.Subpath{{Points: []graphics.Point{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 8}}, Closed: true}},
			Rule: graphics.ClipNonZero,
		}},
		Stroke: true,
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: math.Sqrt2,
		VectorLineWidth: 1,
		StrokeCTM: graphics.Matrix{A: 2, D: 1},
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 7); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := output.String()
	for _, fragment := range []string{
		"d=\"M 1.000000000 3.000000000 L 5.000000000 3.000000000\"",
		"transform=\"matrix(2.000000000 0.000000000 0.000000000 1.000000000 0.000000000 0.000000000)\"",
		"stroke-width=\"1.000000\"",
		"clip-7-stroke-0",
		"d=\"M 0.000000000 0.000000000 L 5.000000000 0.000000000 L 5.000000000 8.000000000 Z\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG affine stroke output omitted %q: %s", fragment, svg)
		}
	}
}

func TestSVGCombinedAffineFillStrokeUsesSeparateClipSpaces(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{
			{X: 2, Y: 3}, {X: 10, Y: 3}, {X: 10, Y: 8},
		}, Closed: true}},
		ClipPaths: []graphics.ClipRegion{{
			Path: []graphics.Subpath{{Points: []graphics.Point{
				{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 8},
			}, Closed: true}},
			Rule: graphics.ClipNonZero,
		}},
		Fill: true, Stroke: true,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: math.Sqrt2, VectorLineWidth: 1,
		StrokeCTM: graphics.Matrix{A: 2, D: 1},
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 9); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := output.String()
	for _, fragment := range []string{
		"d=\"M 2.000000000 3.000000000 L 10.000000000 3.000000000 L 10.000000000 8.000000000 Z\" clip-path=\"url(#clip-9-fill-0)\"",
		"d=\"M 1.000000000 3.000000000 L 5.000000000 3.000000000 L 5.000000000 8.000000000 Z\" clip-path=\"url(#clip-9-stroke-0)\"",
		"d=\"M 0.000000000 0.000000000 L 10.000000000 0.000000000 L 10.000000000 8.000000000 Z\"",
		"d=\"M 0.000000000 0.000000000 L 5.000000000 0.000000000 L 5.000000000 8.000000000 Z\"",
		"transform=\"matrix(2.000000000 0.000000000 0.000000000 1.000000000 0.000000000 0.000000000)\"",
		"stroke-width=\"1.000000\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG combined affine paint omitted %q: %s", fragment, svg)
		}
	}
	if strings.Contains(svg, "clip-9-fill-0") && strings.Contains(svg, "clip-9-stroke-0") {
		return
	}
	t.Fatalf("SVG combined affine paint did not keep independent fill/stroke clip identities: %s", svg)
}

func TestSVGCombinedAffineFillStrokeRoundTripsShearAndRotation(t *testing.T) {
	tests := []struct {
		name   string
		matrix graphics.Matrix
	}{
		{name: "shear", matrix: graphics.Matrix{A: 1, B: 0.5, C: 0.25, D: 1, TX: 2, TY: 1}},
		{name: "rotation with translation", matrix: graphics.Matrix{A: 0, B: 1, C: -1, D: 0, TX: 20, TY: 0}},
	}
	localPath := []graphics.Subpath{{Points: []graphics.Point{
		{X: 1, Y: 2}, {X: 5, Y: 2}, {X: 5, Y: 6},
	}, Closed: true}}
	localClip := []graphics.Subpath{{Points: []graphics.Point{
		{X: 0, Y: 0}, {X: 8, Y: 0}, {X: 8, Y: 7},
	}, Closed: true}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			devicePath, valid := graphics.TransformSubpaths(localPath, test.matrix)
			if !valid { t.Fatal("transform path failed") }
			deviceClip, valid := graphics.TransformSubpaths(localClip, test.matrix)
			if !valid { t.Fatal("transform clip failed") }
			operation := graphics.PaintOperation{
				Path: devicePath,
				ClipPaths: []graphics.ClipRegion{{Path: deviceClip, Rule: graphics.ClipNonZero}},
				Fill: true, Stroke: true,
				FillColor: color.RGBA{R: 255, A: 255},
				StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 3, VectorLineWidth: 2, StrokeCTM: test.matrix,
			}
			var output strings.Builder
			if err := writeSVGPaintOperation(&output, operation, 10); err != nil {
				t.Fatalf("writeSVGPaintOperation: %v", err)
			}
			svg := output.String()
			fillPath, _ := svgPathData(devicePath)
			fillClip, _ := svgPathData(deviceClip)
			strokePath, _ := svgPathData(localPath)
			strokeClip, _ := svgPathData(localClip)
			matrixAttribute := fmt.Sprintf("transform=\"matrix(%.9f %.9f %.9f %.9f %.9f %.9f)\"",
				test.matrix.A, test.matrix.B, test.matrix.C, test.matrix.D, test.matrix.TX, test.matrix.TY)
			for _, fragment := range []string{
				fmt.Sprintf("d=\"%s\" clip-path=\"url(#clip-10-fill-0)\"", fillPath),
				fmt.Sprintf("d=\"%s\" clip-path=\"url(#clip-10-stroke-0)\"", strokePath),
				fmt.Sprintf("d=\"%s\" clip-rule=\"nonzero\"/>", fillClip),
				fmt.Sprintf("d=\"%s\" clip-rule=\"nonzero\"/>", strokeClip),
				matrixAttribute,
				"stroke-width=\"2.000000\"",
			} {
				if !strings.Contains(svg, fragment) {
					t.Errorf("SVG %s combined affine paint omitted %q: %s", test.name, fragment, svg)
				}
			}
			if fillPath == strokePath || fillClip == strokeClip {
				t.Fatalf("test setup did not distinguish device and user spaces: fillPath=%q strokePath=%q fillClip=%q strokeClip=%q",
					fillPath, strokePath, fillClip, strokeClip)
			}
		})
	}
}

func TestSVGAffineStrokeExpandsDashesBeforeInverseMapping(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 18, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 2, VectorLineWidth: 1, StrokeCTM: graphics.Matrix{A: 2, D: 1},
		DashArray: []float64{2, 2},
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 8); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := output.String()
	for _, fragment := range []string{
		"d=\"M 1.000000000 3.000000000 L 3.000000000 3.000000000 M 5.000000000 3.000000000 L 7.000000000 3.000000000\"",
		"transform=\"matrix(2.000000000 0.000000000 0.000000000 1.000000000 0.000000000 0.000000000)\"",
		"stroke-width=\"1.000000\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG dashed affine stroke omitted %q: %s", fragment, svg)
		}
	}
}

func TestPDFCombinedAffineFillStrokeRoundTripsShearAndRotation(t *testing.T) {
	tests := []struct {
		name   string
		matrix graphics.Matrix
	}{
		{name: "shear", matrix: graphics.Matrix{A: 1, B: 0.5, C: 0.25, D: 1, TX: 2, TY: 1}},
		{name: "rotation with translation", matrix: graphics.Matrix{A: 0, B: 1, C: -1, D: 0, TX: 20, TY: 0}},
	}
	localPath := []graphics.Subpath{{Points: []graphics.Point{
		{X: 1, Y: 2}, {X: 5, Y: 2}, {X: 5, Y: 6},
	}, Closed: true}}
	localClip := []graphics.Subpath{{Points: []graphics.Point{
		{X: 0, Y: 0}, {X: 8, Y: 0}, {X: 8, Y: 7},
	}, Closed: true}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			devicePath, valid := graphics.TransformSubpaths(localPath, test.matrix)
			if !valid { t.Fatal("transform path failed") }
			deviceClip, valid := graphics.TransformSubpaths(localClip, test.matrix)
			if !valid { t.Fatal("transform clip failed") }
			operation := graphics.PaintOperation{
				Path: devicePath,
				ClipPaths: []graphics.ClipRegion{{Path: deviceClip, Rule: graphics.ClipNonZero}},
				Fill: true, Stroke: true,
				FillColor: color.RGBA{R: 255, A: 255},
				StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 3, VectorLineWidth: 2, StrokeCTM: test.matrix,
			}
			content, err := pdfContent([]graphics.PaintOperation{operation}, 40, 40, 40, 40)
			if err != nil { t.Fatalf("pdfContent: %v", err) }
			pdf := string(content)
			pathText := func(path []graphics.Subpath) string {
				var output bytes.Buffer
				if err := pdfWritePath(&output, path); err != nil { t.Fatalf("pdfWritePath: %v", err) }
				return output.String()
			}
			fillClipText := pathText(deviceClip)
			fillPathText := pathText(devicePath)
			strokeClipText := pathText(localClip)
			strokePathText := pathText(localPath)
			matrixCommand := fmt.Sprintf("%s %s %s %s %s %s cm",
				pdfFormatMatrixNumber(test.matrix.A), pdfFormatMatrixNumber(test.matrix.B),
				pdfFormatMatrixNumber(test.matrix.C), pdfFormatMatrixNumber(test.matrix.D),
				pdfFormatMatrixNumber(test.matrix.TX), pdfFormatMatrixNumber(test.matrix.TY))
			fillClipIndex := strings.Index(pdf, fillClipText)
			fillPathIndex := strings.Index(pdf, fillPathText)
			matrixIndex := strings.Index(pdf, matrixCommand)
			strokeClipIndex := strings.Index(pdf, strokeClipText)
			strokePathIndex := strings.Index(pdf, strokePathText)
			if fillClipIndex < 0 || fillPathIndex <= fillClipIndex {
				t.Fatalf("PDF did not apply device-space clip before device-space fill path: %s", pdf)
			}
			if matrixIndex <= fillPathIndex || strokeClipIndex <= matrixIndex || strokePathIndex <= strokeClipIndex {
				t.Fatalf("PDF did not restore the affine stroke CTM before local clip/path: %s", pdf)
			}
			if !strings.Contains(pdf, "2.000000 w") || !strings.Contains(pdf, "f\n") || !strings.Contains(pdf, "S\n") {
				t.Fatalf("PDF combined affine paint lost user-space width, fill, or stroke: %s", pdf)
			}
			if fillPathText == strokePathText || fillClipText == strokeClipText {
				t.Fatalf("test setup did not distinguish device and user spaces")
			}
		})
	}
}

func TestVectorBackendsCombinedAffineDashPreservesFillGeometryAndStrokeClip(t *testing.T) {
	matrix := graphics.Matrix{A: 1, B: 0.5, C: 0.25, D: 1, TX: 2, TY: 1}
	localPath := []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 2}, {X: 17, Y: 2}}}}
	localClip := []graphics.Subpath{{Points: []graphics.Point{
		{X: 0, Y: 0}, {X: 20, Y: 0}, {X: 20, Y: 8}, {X: 0, Y: 8},
	}, Closed: true}}
	localEvenOddClip := []graphics.Subpath{{Points: []graphics.Point{
		{X: 3, Y: 1}, {X: 18, Y: 1}, {X: 11, Y: 7},
	}, Closed: true}}
	devicePath, valid := graphics.TransformSubpaths(localPath, matrix)
	if !valid { t.Fatal("transform path failed") }
	deviceClip, valid := graphics.TransformSubpaths(localClip, matrix)
	if !valid { t.Fatal("transform clip failed") }
	deviceEvenOddClip, valid := graphics.TransformSubpaths(localEvenOddClip, matrix)
	if !valid { t.Fatal("transform even-odd clip failed") }
	dashedDevicePath := graphics.DashPath(devicePath, []float64{2, 2}, 0.5, matrix)
	inverse, ok := matrix.Inverse()
	if !ok { t.Fatal("test matrix unexpectedly singular") }
	expectedStrokePath, valid := graphics.TransformSubpaths(dashedDevicePath, inverse)
	if !valid { t.Fatal("inverse-map dashed path failed") }
	fillPathData, err := svgPathData(devicePath)
	if err != nil { t.Fatalf("svgPathData fill: %v", err) }
	strokePathData, err := svgPathData(expectedStrokePath)
	if err != nil { t.Fatalf("svgPathData stroke: %v", err) }
	fillClipData, err := svgPathData(deviceClip)
	if err != nil { t.Fatalf("svgPathData fill clip: %v", err) }
	fillEvenOddClipData, err := svgPathData(deviceEvenOddClip)
	if err != nil { t.Fatalf("svgPathData fill even-odd clip: %v", err) }
	strokeClipData, err := svgPathData(localClip)
	if err != nil { t.Fatalf("svgPathData stroke clip: %v", err) }
	strokeEvenOddClipData, err := svgPathData(localEvenOddClip)
	if err != nil { t.Fatalf("svgPathData stroke even-odd clip: %v", err) }
	operation := graphics.PaintOperation{
		Path: devicePath,
		ClipPaths: []graphics.ClipRegion{
			{Path: deviceClip, Rule: graphics.ClipNonZero},
			{Path: deviceEvenOddClip, Rule: graphics.ClipEvenOdd},
		},
		Fill: true, Stroke: true,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 3, VectorLineWidth: 2, StrokeCTM: matrix,
		DashArray: []float64{2, 2}, DashPhase: 0.5,
	}
	var svgOutput strings.Builder
	if err := writeSVGPaintOperation(&svgOutput, operation, 11); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := svgOutput.String()
	for _, fragment := range []string{
		fmt.Sprintf("d=\"%s\" clip-path=\"url(#clip-11-fill-1)\"", fillPathData),
		fmt.Sprintf("d=\"%s\" clip-path=\"url(#clip-11-stroke-1)\"", strokePathData),
		fmt.Sprintf("d=\"%s\" clip-rule=\"nonzero\"", fillClipData),
		fmt.Sprintf("d=\"%s\" clip-rule=\"evenodd\" clip-path=\"url(#clip-11-fill-0)\"", fillEvenOddClipData),
		fmt.Sprintf("d=\"%s\" clip-rule=\"nonzero\"", strokeClipData),
		fmt.Sprintf("d=\"%s\" clip-rule=\"evenodd\" clip-path=\"url(#clip-11-stroke-0)\"", strokeEvenOddClipData),
		"stroke-width=\"2.000000\"",
		"transform=\"matrix(1.000000000 0.500000000 0.250000000 1.000000000 2.000000000 1.000000000)\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG combined dashed affine paint omitted %q: %s", fragment, svg)
		}
	}

	pdfContentBytes, err := pdfContent([]graphics.PaintOperation{operation}, 40, 40, 40, 40)
	if err != nil { t.Fatalf("pdfContent: %v", err) }
	pdf := string(pdfContentBytes)
	pathText := func(path []graphics.Subpath) string {
		var output bytes.Buffer
		if err := pdfWritePath(&output, path); err != nil { t.Fatalf("pdfWritePath: %v", err) }
		return output.String()
	}
	fillClipText := pathText(deviceClip)
	fillEvenOddClipText := pathText(deviceEvenOddClip)
	fillPathText := pathText(devicePath)
	strokeClipText := pathText(localClip)
	strokeEvenOddClipText := pathText(localEvenOddClip)
	strokePathText := pathText(expectedStrokePath)
	matrixCommand := fmt.Sprintf("%s %s %s %s %s %s cm",
		pdfFormatMatrixNumber(matrix.A), pdfFormatMatrixNumber(matrix.B),
		pdfFormatMatrixNumber(matrix.C), pdfFormatMatrixNumber(matrix.D),
		pdfFormatMatrixNumber(matrix.TX), pdfFormatMatrixNumber(matrix.TY))
	fillClipIndex := strings.Index(pdf, fillClipText)
	fillEvenOddClipIndex := strings.Index(pdf, fillEvenOddClipText)
	fillPathIndex := strings.Index(pdf, fillPathText)
	matrixIndex := strings.Index(pdf, matrixCommand)
	strokeClipIndex := strings.Index(pdf, strokeClipText)
	strokeEvenOddClipIndex := strings.Index(pdf, strokeEvenOddClipText)
	strokePathIndex := strings.Index(pdf, strokePathText)
	if fillClipIndex < 0 || fillEvenOddClipIndex <= fillClipIndex || fillPathIndex <= fillEvenOddClipIndex ||
		matrixIndex <= fillPathIndex || strokeClipIndex <= matrixIndex ||
		strokeEvenOddClipIndex <= strokeClipIndex || strokePathIndex <= strokeEvenOddClipIndex {
		t.Fatalf("PDF combined dashed affine paint used inconsistent nested fill/stroke clip spaces: %s", pdf)
	}
	if strings.Count(pdf, "W*\nn") != 2 {
		t.Fatalf("PDF did not preserve the even-odd rule for both independently transformed clip chains: %s", pdf)
	}
	if !strings.Contains(pdf, "2.000000 w") || !strings.Contains(pdf, "f\n") || !strings.Contains(pdf, "S\n") {
		t.Fatalf("PDF combined dashed affine paint lost user-space width, fill, or stroke: %s", pdf)
	}
}

func TestPDFStrokeUsesInverseMappedGeometryAndClip(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}, {X: 10, Y: 8}, {X: 2, Y: 8}}, Closed: true}},
		ClipPaths: []graphics.ClipRegion{{
			Path: []graphics.Subpath{{Points: []graphics.Point{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 8}}, Closed: true}},
			Rule: graphics.ClipNonZero,
		}},
		Stroke: true,
		Fill: true,
		StrokeColor: color.RGBA{B: 255, A: 255},
		FillColor: color.RGBA{R: 255, A: 255},
		LineWidth: math.Sqrt2,
		VectorLineWidth: 1,
		StrokeCTM: graphics.Matrix{A: 2, D: 1},
	}
	content, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
	if err != nil {
		t.Fatalf("pdfContent: %v", err)
	}
	pdf := string(content)
	for _, fragment := range []string{
		"2.000000 0 0 1.000000 0 0 cm",
		"0.000000 0.000000 m\n5.000000 0.000000 l\n5.000000 8.000000 l\nh",
		"2.000000 3.000000 m\n10.000000 3.000000 l\n10.000000 8.000000 l\n2.000000 8.000000 l\nh",
		"1.000000 3.000000 m\n5.000000 3.000000 l\n5.000000 8.000000 l\n1.000000 8.000000 l\nh",
		"1.000000 w",
		"S\n",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF affine stroke output omitted %q: %s", fragment, pdf)
		}
	}
	if strings.Contains(pdf, "2.000000 w") {
		t.Fatalf("PDF used scalar geometric-mean width instead of user-space width: %s", pdf)
	}
}

func TestPDFAffineStrokeComposesWithPageTransform(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 2, VectorLineWidth: 1, StrokeCTM: graphics.Matrix{A: 2, D: 1},
	}
	events := []paintEvent{{paint: &operation}}
	content, _, _, err := pdfContentOrderedWithImagesForPage(
		events, 20, 20,
		document.Box{LLX: 10, LLY: 20, URX: 50, URY: 60},
		document.Box{LLX: 0, LLY: 0, URX: 100, URY: 100},
	)
	if err != nil {
		t.Fatalf("pdfContentOrderedWithImagesForPage: %v", err)
	}
	pdf := string(content)
	pageIndex := strings.Index(pdf, "2.000000 0 0 -2.000000 10.000000 60.000000 cm")
	strokeIndex := strings.Index(pdf, "2.000000 0 0 1.000000 0 0 cm")
	if pageIndex < 0 || strokeIndex < 0 || pageIndex >= strokeIndex {
		t.Fatalf("PDF did not apply page transform before stroke CTM: %s", pdf)
	}
	if !strings.Contains(pdf, "1.000000 3.000000 m\n5.000000 3.000000 l") {
		t.Fatalf("PDF did not preserve local stroke coordinates: %s", pdf)
	}
}

// TestRenderPDFEPSAffineDashedStrokePreservesNestedClipChain verifies that
// the PDF backend keeps both pre- and post-CTM clips in the stroke's local
// coordinate space, while composing the page transform before the affine pen
// transform and expanding dash runs before serialization.
// TestRenderPDFEPSAffineDashedStrokeWithPoppler compares actual PDF raster
// output for clipped and unclipped affine dashed strokes. CI installs
// poppler-utils; developer environments without pdftoppm skip this optional
// independent-renderer check.
func TestRenderPDFEPSAffineDashedStrokeWithPoppler(t *testing.T) {
	pdftoppm, err := exec.LookPath("pdftoppm")
	if err != nil {
		t.Skip("pdftoppm is not installed; install poppler-utils for independent PDF raster validation")
	}

	makeSource := func(withClip, dashed bool, matrix string) []byte {
		clip := ""
		postClipRight := "32"
		if withClip {
			clipLeft, clipRight, clipTop := "0", "70", "50"
			if strings.Contains(matrix, "[0 1 -1 0") {
				// With postClipRight=20, the post-CTM clip maps to device X=12..40, Y=5..25.
				// The rotated stroke runs vertically at X=30, Y=6..43.
				// Restrict the pre-CTM device clip to Y=0..20 so the
				// intersection retains a visible segment but excludes its tail.
				clipLeft, clipTop = "25", "20"
				postClipRight = "20"
			}
			clip = "newpath " + clipLeft + " 0 moveto " + clipRight + " 0 lineto " + clipRight + " " + clipTop + " lineto " + clipLeft + " " + clipTop + " lineto closepath clip\n"
		}
		dash := ""
		if dashed {
			dash = "[5 3] 1 setdash\n"
		}
		return []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
			"%%BoundingBox: 0 0 80 60\n" + clip +
			matrix + " concat\n" +
			"newpath 0 0 moveto " + postClipRight + " 0 lineto " + postClipRight + " 28 lineto 0 28 lineto closepath clip\n" +
			"2 setlinewidth\n0 setlinecap\n0 setlinejoin\n" + dash +
			"0 0 1 setrgbcolor\nnewpath 1 10 moveto 38 10 lineto 38 27 lineto stroke\n%%EOF\n")
	}

	render := func(name string, source []byte) *image.RGBA {
		t.Helper()
		var pdf bytes.Buffer
		if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
			t.Fatalf("RenderPDF %s: %v", name, err)
		}
		pdfPath := filepath.Join(t.TempDir(), name+".pdf")
		if err := os.WriteFile(pdfPath, pdf.Bytes(), 0600); err != nil {
			t.Fatalf("write %s PDF: %v", name, err)
		}
		prefix := filepath.Join(t.TempDir(), name)
		command := exec.Command(pdftoppm, "-r", "72", "-singlefile", "-png", pdfPath, prefix)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("pdftoppm %s: %v\n%s", name, err, output)
		}
		pngFile, err := os.Open(prefix + ".png")
		if err != nil {
			t.Fatalf("open %s raster: %v", name, err)
		}
		defer pngFile.Close()
		decoded, err := png.Decode(pngFile)
		if err != nil {
			t.Fatalf("decode %s raster: %v", name, err)
		}
		rgba, ok := decoded.(*image.RGBA)
		if ok {
			return rgba
		}
		converted := image.NewRGBA(decoded.Bounds())
		draw.Draw(converted, converted.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
		return converted
	}

	clipped := render("sheared-clipped-dashed", makeSource(true, true, "[2 0.5 0.25 1 4 3]"))
	unclipped := render("sheared-unclipped-dashed", makeSource(false, true, "[2 0.5 0.25 1 4 3]"))
	solid := render("sheared-clipped-solid", makeSource(true, false, "[2 0.5 0.25 1 4 3]"))
	rotatedClipped := render("rotated-clipped-dashed", makeSource(true, true, "[0 1 -1 0 40 5]"))
	rotatedUnclipped := render("rotated-unclipped-dashed", makeSource(false, true, "[0 1 -1 0 40 5]"))
	rotatedSolid := render("rotated-clipped-solid", makeSource(true, false, "[0 1 -1 0 40 5]"))
	for name, pixels := range map[string]*image.RGBA{
		"sheared unclipped": unclipped, "sheared solid": solid,
		"rotated clipped": rotatedClipped, "rotated unclipped": rotatedUnclipped, "rotated solid": rotatedSolid,
	} {
		if clipped.Bounds().Size() != pixels.Bounds().Size() {
			t.Fatalf("Poppler page size differs for %s: clipped=%v other=%v", name, clipped.Bounds(), pixels.Bounds())
		}
	}
	countPainted := func(pixels *image.RGBA) int {
		count := 0
		for y := pixels.Bounds().Min.Y; y < pixels.Bounds().Max.Y; y++ {
			for x := pixels.Bounds().Min.X; x < pixels.Bounds().Max.X; x++ {
				pixel := pixels.RGBAAt(x, y)
				if pixel.R < 245 || pixel.G < 245 || pixel.B < 245 {
					count++
				}
			}
		}
		return count
	}
	clippedCount, unclippedCount := countPainted(clipped), countPainted(unclipped)
	solidCount := countPainted(solid)
	if clippedCount == 0 || clippedCount >= unclippedCount {
		t.Fatalf("independent PDF rasterizer painted %d clipped pixels and %d unclipped pixels; want a nonempty strict subset", clippedCount, unclippedCount)
	}
	if solidCount <= clippedCount {
		t.Fatalf("independent PDF rasterizer painted %d pixels for the clipped dashed stroke and %d for the clipped solid stroke; want dash gaps to reduce coverage", clippedCount, solidCount)
	}
	rotatedClippedCount := countPainted(rotatedClipped)
	rotatedUnclippedCount := countPainted(rotatedUnclipped)
	rotatedSolidCount := countPainted(rotatedSolid)
	if rotatedClippedCount == 0 || rotatedClippedCount >= rotatedUnclippedCount {
		t.Fatalf("rotated affine raster painted %d clipped pixels and %d unclipped pixels; want a nonempty strict subset", rotatedClippedCount, rotatedUnclippedCount)
	}
	if rotatedSolidCount <= rotatedClippedCount {
		t.Fatalf("rotated affine raster painted %d dashed pixels and %d solid pixels; want dash gaps to reduce coverage", rotatedClippedCount, rotatedSolidCount)
	}
	for y := clipped.Bounds().Min.Y; y < clipped.Bounds().Max.Y; y++ {
		for x := clipped.Bounds().Min.X; x < clipped.Bounds().Max.X; x++ {
			clippedPixel, unclippedPixel := clipped.RGBAAt(x, y), unclipped.RGBAAt(x, y)
			if (clippedPixel.R < 245 || clippedPixel.G < 245 || clippedPixel.B < 245) &&
				unclippedPixel.R >= 245 && unclippedPixel.G >= 245 && unclippedPixel.B >= 245 {
				t.Fatalf("clipped PDF raster introduced painted coverage at (%d,%d)", x, y)
			}
		}
	}
}

func TestRenderPDFEPSAffineDashedStrokePreservesNestedClipChain(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 80 60
newpath 0 0 moveto 70 0 lineto 70 50 lineto 0 50 lineto closepath clip
[2 0.5 0.25 1 4 3] concat
newpath 0 0 moveto 32 0 lineto 32 28 lineto 0 28 lineto closepath clip
2 setlinewidth
0 setlinecap
0 setlinejoin
[5 3] 1 setdash
newpath 1 10 moveto 38 10 lineto 38 27 lineto stroke
%%EOF
`)

	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF nested affine dashed EPS stroke: %v", err)
	}
	pdf := output.String()
	operators, err := pdfContentOperators(pdf)
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}

	pageMatrixIndex := -1
	strokeMatrixIndex := -1
	clipIndices := make([]int, 0, 2)
	strokeIndex := -1
	for i, operator := range operators {
		if operator == "cm" {
			if pageMatrixIndex < 0 {
				pageMatrixIndex = i
			} else if strokeMatrixIndex < 0 {
				strokeMatrixIndex = i
			}
		}
		if operator == "W" || operator == "W*" {
			clipIndices = append(clipIndices, i)
		}
		if operator == "S" {
			strokeIndex = i
		}
	}
	if pageMatrixIndex < 0 || strokeMatrixIndex <= pageMatrixIndex {
		t.Fatalf("PDF did not compose the page transform before the affine stroke transform: %v", operators)
	}
	if len(clipIndices) != 2 {
		t.Fatalf("PDF emitted %d clipping operations; want both nested clip regions: %v", len(clipIndices), operators)
	}
	if !(strokeMatrixIndex < clipIndices[0] && clipIndices[0] < clipIndices[1] && clipIndices[1] < strokeIndex) {
		t.Fatalf("PDF did not apply the affine CTM before both nested clips and the stroke: %v", operators)
	}
	// PDF content is already in page coordinates after the initial Y-flip.
	// Inspect the six operands immediately preceding the source CTM's cm
	// operator rather than searching the complete token stream.
	wantStrokeMatrix := []string{"2.000000", "-0.500000", "0.250000", "-1.000000", "4.000000", "57.000000"}
	if strokeMatrixIndex < 6 || strings.Join(operators[strokeMatrixIndex-6:strokeMatrixIndex], " ") != strings.Join(wantStrokeMatrix, " ") {
		var got []string
		if strokeMatrixIndex >= 6 {
			got = operators[strokeMatrixIndex-6:strokeMatrixIndex]
		}
		t.Fatalf("PDF emitted unexpected page-composed source affine matrix: got %v, want %v; operators: %v", got, wantStrokeMatrix, operators)
	}
	if !containsOperatorSequence(operators, "[]", "0", "d") {
		t.Fatalf("PDF did not serialize expanded dash runs with a solid stroke state: %v", operators)
	}
	if strings.Contains(pdf, "[5.000000 3.000000] 1.000000 d") {
		t.Fatalf("PDF delegated affine dash geometry to the native dash operator: %s", pdf)
	}
	if strings.Count(pdf, "W\nn\n") != 2 {
		t.Fatalf("PDF did not preserve both nested nonzero clip regions: %s", pdf)
	}
}

func TestPDFAffineStrokeExpandsDashesBeforeInverseMapping(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 18, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 2, VectorLineWidth: 1, StrokeCTM: graphics.Matrix{A: 2, D: 1},
		DashArray: []float64{2, 2},
	}
	content, err := pdfContent([]graphics.PaintOperation{operation}, 24, 12, 24, 12)
	if err != nil {
		t.Fatalf("pdfContent: %v", err)
	}
	pdf := string(content)
	for _, fragment := range []string{
		"1.000000 3.000000 m\n3.000000 3.000000 l",
		"5.000000 3.000000 m\n7.000000 3.000000 l",
		"[] 0 d",
		"1.000000 w",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF dashed affine stroke omitted %q: %s", fragment, pdf)
		}
	}
	if strings.Contains(pdf, "1.000000 3.000000 m\n9.000000 3.000000 l") {
		t.Fatalf("PDF emitted an unsegmented dashed stroke: %s", pdf)
	}
}

func TestPDFAffineStrokeSingularMatrixFallsBackToDeviceGeometry(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 1.5, VectorLineWidth: 1,
		StrokeCTM: graphics.Matrix{A: 1, B: 0, C: 2, D: 0},
	}
	content, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
	if err != nil {
		t.Fatalf("pdfContent: %v", err)
	}
	pdf := string(content)
	if !strings.Contains(pdf, "2.000000 3.000000 m\n10.000000 3.000000 l") {
		t.Fatalf("singular CTM fallback changed device-space path: %s", pdf)
	}
	if !strings.Contains(pdf, "1.500000 w") {
		t.Fatalf("singular CTM fallback did not retain scalar width: %s", pdf)
	}
	if strings.Contains(pdf, "1.000000 3.000000 m\n5.000000 3.000000 l") {
		t.Fatalf("singular CTM unexpectedly inverse-mapped the path: %s", pdf)
	}
}

func TestVectorBackendsSingularAffineStrokeFallbackAgree(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 1.5, VectorLineWidth: 1,
		StrokeCTM: graphics.Matrix{A: 1, B: 0, C: 2, D: 0},
	}

	var svgOutput strings.Builder
	if err := writeSVGPaintOperation(&svgOutput, operation, 17); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := svgOutput.String()
	for _, fragment := range []string{
		"d=\"M 2.000000000 3.000000000 L 10.000000000 3.000000000\"",
		"stroke-width=\"1.500000\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG singular-CTM fallback omitted %q: %s", fragment, svg)
		}
	}
	if strings.Contains(svg, "transform=\"matrix(") {
		t.Fatalf("SVG singular-CTM fallback emitted a non-invertible transform: %s", svg)
	}

	pdfContentBytes, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
	if err != nil {
		t.Fatalf("pdfContent: %v", err)
	}
	pdf := string(pdfContentBytes)
	for _, fragment := range []string{
		"2.000000 3.000000 m\n10.000000 3.000000 l",
		"1.500000 w",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF singular-CTM fallback omitted %q: %s", fragment, pdf)
		}
	}
	if strings.Contains(pdf, "1.000000 3.000000 m\n5.000000 3.000000 l") {
		t.Fatalf("PDF singular-CTM fallback inverse-mapped device geometry: %s", pdf)
	}
}

func TestVectorBackendsSingularAffineDashFallbackAgree(t *testing.T) {
	ctm := graphics.Matrix{A: 1, B: 0, C: 2, D: 0}
	devicePath := []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}}
	for _, phase := range []float64{0, -1, 1} {
		t.Run(fmt.Sprintf("phase_%g", phase), func(t *testing.T) {
			operation := graphics.PaintOperation{
				Path: devicePath, Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 1.5, VectorLineWidth: 1, StrokeCTM: ctm,
				DashArray: []float64{2, 2}, DashPhase: phase,
			}
			expectedRuns := graphics.DashPath(devicePath, operation.DashArray, phase, ctm)
			expectedSVGPath, err := svgPathData(expectedRuns)
			if err != nil {
				t.Fatalf("svgPathData expected runs: %v", err)
			}
			var expectedPDFPath bytes.Buffer
			if err := pdfWritePath(&expectedPDFPath, expectedRuns); err != nil {
				t.Fatalf("pdfWritePath expected runs: %v", err)
			}

			var svgOutput strings.Builder
			if err := writeSVGPaintOperation(&svgOutput, operation, 18); err != nil {
				t.Fatalf("writeSVGPaintOperation: %v", err)
			}
			svg := svgOutput.String()
			if !strings.Contains(svg, fmt.Sprintf("d=\"%s\"", expectedSVGPath)) {
				t.Fatalf("SVG dash geometry differs from device-metric fallback %q: %s", expectedSVGPath, svg)
			}
			if !strings.Contains(svg, "stroke-width=\"1.500000\"") || strings.Contains(svg, "transform=\"matrix(") {
				t.Fatalf("SVG singular-CTM fallback changed width or emitted a singular transform: %s", svg)
			}

			pdfBytes, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
			if err != nil {
				t.Fatalf("pdfContent: %v", err)
			}
			pdf := string(pdfBytes)
			if !strings.Contains(pdf, expectedPDFPath.String()) {
				t.Fatalf("PDF dash geometry differs from device-metric fallback %q: %s", expectedPDFPath.String(), pdf)
			}
			if !strings.Contains(pdf, "1.500000 w") || !strings.Contains(pdf, "[] 0 d") {
				t.Fatalf("PDF singular-CTM fallback changed width or failed to serialize expanded dash runs: %s", pdf)
			}
		})
	}
}

func TestVectorBackendsSingularAffineDashFallbackPreservesDeviceClip(t *testing.T) {
	ctm := graphics.Matrix{A: 1, B: 0, C: 2, D: 0}
	deviceClip := []graphics.Subpath{{Points: []graphics.Point{
		{X: 3, Y: 2}, {X: 8, Y: 2}, {X: 8, Y: 4}, {X: 3, Y: 4},
	}, Closed: true}}
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 2, Y: 3}, {X: 10, Y: 3}}}},
		Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 1.5, VectorLineWidth: 1, StrokeCTM: ctm,
		DashArray: []float64{2, 2}, DashPhase: 1,
		ClipPaths: []graphics.ClipRegion{{Path: deviceClip, Rule: graphics.ClipNonZero}},
	}

	var svgOutput strings.Builder
	if err := writeSVGPaintOperation(&svgOutput, operation, 19); err != nil {
		t.Fatalf("writeSVGPaintOperation: %v", err)
	}
	svg := svgOutput.String()
	for _, fragment := range []string{
		"<clipPath", "clip-path=\"url(#clip-19-stroke-0)\"",
		"d=\"M 3.000000000 2.000000000 L 8.000000000 2.000000000 L 8.000000000 4.000000000 L 3.000000000 4.000000000 Z\"",
		"stroke-width=\"1.500000\"",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG singular-CTM fallback omitted device-space clip fragment %q: %s", fragment, svg)
		}
	}
	if strings.Contains(svg, "transform=\"matrix(") {
		t.Fatalf("SVG singular-CTM fallback transformed device-space clip or stroke: %s", svg)
	}

	pdfBytes, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
	if err != nil {
		t.Fatalf("pdfContent: %v", err)
	}
	operators := pdfContentTokens(pdfBytes)
	clipIndex, strokeIndex := -1, -1
	for index, operator := range operators {
		if index+1 < len(operators) && operator == "W" && operators[index+1] == "n" && clipIndex < 0 {
			clipIndex = index
		}
		if operator == "S" && strokeIndex < 0 {
			strokeIndex = index
		}
	}
	if clipIndex < 0 || strokeIndex <= clipIndex {
		t.Fatalf("PDF singular-CTM fallback did not apply its device-space clip before stroke: %v", operators)
	}
	// The page CTM flips Y around pageHeight=20; the clip is serialized
	// in device coordinates before that page transform. Compare PDF tokens
	// so harmless whitespace or stream line-ending changes cannot fail it.
	if !containsOperatorSequence(operators,
		"3.000000", "2.000000", "m",
		"8.000000", "2.000000", "l",
		"8.000000", "4.000000", "l",
		"3.000000", "4.000000", "l",
		"h", "W", "n") {
		t.Fatalf("PDF singular-CTM fallback changed serialized device-space clip path: %v", operators)
	}
	// The singular-CTM fallback expands the [2 2] dash pattern into
	// independent visible subpaths in device space. Preserve all three runs,
	// rather than expecting the original undashed centerline as one segment.
	if !containsOperatorSequence(operators,
		"2.000000", "3.000000", "m",
		"3.000000", "3.000000", "l",
		"5.000000", "3.000000", "m",
		"7.000000", "3.000000", "l",
		"9.000000", "3.000000", "m",
		"10.000000", "3.000000", "l") ||
		!strings.Contains(string(pdfBytes), "1.500000 w") {
		t.Fatalf("PDF singular-CTM fallback changed device-space dash runs or scalar width: %s", pdfBytes)
	}
}

func TestVectorBackendsPreserveClosedDashSeamAndStrokeStyle(t *testing.T) {
	joins := []struct {
		name, svg string
		value int
	}{
		{name: "miter", svg: "miter", value: 0},
		{name: "round", svg: "round", value: 1},
		{name: "bevel", svg: "bevel", value: 2},
	}
	for _, join := range joins {
		t.Run(join.name, func(t *testing.T) {
			path := []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}, {X: 11, Y: 0}, {X: 11, Y: 10}, {X: 0, Y: 10}},
				Closed: true,
			}}
			operation := graphics.PaintOperation{
				Path: path, Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 1.5, VectorLineWidth: 1.5, StrokeCTM: graphics.Identity(),
				LineCap: 2, LineJoin: join.value, MiterLimit: 2,
				DashArray: []float64{2, 2},
			}
			expectedRuns := graphics.DashPath(path, operation.DashArray, operation.DashPhase, operation.StrokeCTM)
			if len(expectedRuns) != 10 {
				t.Fatalf("closed contour produced %d runs after seam merge; want 10: %+v", len(expectedRuns), expectedRuns)
			}
			seam := expectedRuns[0]
			if len(seam.Points) < 3 || seam.Points[0] != (graphics.Point{X: 0, Y: 2}) ||
				seam.Points[1] != (graphics.Point{X: 0, Y: 0}) ||
				seam.Points[2] != (graphics.Point{X: 2, Y: 0}) {
				t.Fatalf("first dash run does not traverse the closed seam continuously: %+v", seam.Points)
			}
			if seam.Closed || seam.Points[0] == seam.Points[len(seam.Points)-1] {
				t.Fatalf("partial seam-crossing dash was incorrectly closed or retained a duplicate seam endpoint: %+v", seam)
			}

			expectedSVGPath, err := svgPathData(expectedRuns)
			if err != nil {
				t.Fatalf("svgPathData: %v", err)
			}
			var svgOutput strings.Builder
			if err := writeSVGPaintOperation(&svgOutput, operation, 23); err != nil {
				t.Fatalf("writeSVGPaintOperation: %v", err)
			}
			svg := svgOutput.String()
			if !strings.Contains(svg, fmt.Sprintf("d=\"%s\"", expectedSVGPath)) {
				t.Fatalf("SVG output changed the seam-merged dash geometry %q: %s", expectedSVGPath, svg)
			}
			if strings.Count(svg, " M ") != 9 || !strings.Contains(svg, "stroke-linecap=\"square\"") ||
				!strings.Contains(svg, fmt.Sprintf("stroke-linejoin=\"%s\"", join.svg)) ||
				!strings.Contains(svg, "stroke-miterlimit=\"2.000000\"") {
				t.Fatalf("SVG output has unexpected subpath count or %s stroke style: %s", join.name, svg)
			}

			pdfBytes, err := pdfContent([]graphics.PaintOperation{operation}, 20, 20, 20, 20)
			if err != nil {
				t.Fatalf("pdfContent: %v", err)
			}
			pdf := string(pdfBytes)
			if strings.Count(pdf, " m\n") != 10 || !strings.Contains(pdf, "2 J\n") ||
				!strings.Contains(pdf, fmt.Sprintf("%d j\n", join.value)) || !strings.Contains(pdf, "2.000000 M\n") {
				t.Fatalf("PDF output has unexpected subpath count or %s stroke style: %s", join.name, pdf)
			}
		})
	}
}

func TestPDFStrokeRoundTripsShearAndRotation(t *testing.T) {
	tests := []struct {
		name   string
		matrix graphics.Matrix
	}{
		{name: "shear", matrix: graphics.Matrix{A: 1, B: 0.5, C: 0.25, D: 1, TX: 2, TY: 1}},
		{name: "rotation with translation", matrix: graphics.Matrix{A: 0, B: 1, C: -1, D: 0, TX: 20, TY: 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := []graphics.Subpath{{Points: []graphics.Point{
				test.matrix.Transform(graphics.Point{X: 1, Y: 2}),
				test.matrix.Transform(graphics.Point{X: 5, Y: 2}),
			}}}
			operation := graphics.PaintOperation{
				Path: path, Stroke: true, StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 3, VectorLineWidth: 2, StrokeCTM: test.matrix,
			}
			content, err := pdfContent([]graphics.PaintOperation{operation}, 32, 32, 32, 32)
			if err != nil {
				t.Fatalf("pdfContent: %v", err)
			}
			pdf := string(content)
			localPath := "1.000000 2.000000 m\n5.000000 2.000000 l"
			if !strings.Contains(pdf, localPath) {
				t.Fatalf("PDF did not restore local stroke coordinates %q: %s", localPath, pdf)
			}
			matrixCommand := fmt.Sprintf("%s %s %s %s %s %s cm",
				pdfFormatMatrixNumber(test.matrix.A), pdfFormatMatrixNumber(test.matrix.B),
				pdfFormatMatrixNumber(test.matrix.C), pdfFormatMatrixNumber(test.matrix.D),
				pdfFormatMatrixNumber(test.matrix.TX), pdfFormatMatrixNumber(test.matrix.TY))
			if !strings.Contains(pdf, matrixCommand) {
				t.Fatalf("PDF omitted stroke CTM %q: %s", matrixCommand, pdf)
			}
			if !strings.Contains(pdf, "2.000000 w") {
				t.Fatalf("PDF did not preserve vector user-space width: %s", pdf)
			}
		})
	}
}

func TestRenderVectorBackendsPreserveRectStrokeMatrix(t *testing.T) {
	matrixSource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
0 0 1 setrgbcolor 1 setlinewidth
1 1 4 2 [2 0 0 2 0 0] rectstroke
`)
	plainSource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
0 0 1 setrgbcolor 1 setlinewidth
1 1 4 2 rectstroke
`)

	var matrixSVG, plainSVG bytes.Buffer
	if _, err := RenderSVG(matrixSource, &matrixSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG matrix rectstroke: %v", err)
	}
	if _, err := RenderSVG(plainSource, &plainSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG plain rectstroke: %v", err)
	}
	if !strings.Contains(matrixSVG.String(), "<path ") ||
		!strings.Contains(matrixSVG.String(), "stroke=\"#0000ff\"") {
		t.Fatalf("SVG matrix rectstroke lost vector geometry or stroke color: %s", matrixSVG.String())
	}
	if !strings.Contains(matrixSVG.String(), `stroke-width="1.000000"`) ||
		!strings.Contains(matrixSVG.String(), `transform="matrix(2.000000000 0.000000000 0.000000000 -2.000000000 0.000000000 20.000000000)"`) {
		t.Fatalf("SVG did not preserve the rectstroke user-space width and optional affine matrix: %s", matrixSVG.String())
	}
	if strings.Contains(plainSVG.String(), `transform="matrix(2.000000000 0.000000000 0.000000000 -2.000000000 0.000000000 20.000000000)"`) {
		t.Fatalf("plain SVG unexpectedly used the optional rectstroke matrix: %s", plainSVG.String())
	}

	var matrixPDF, plainPDF bytes.Buffer
	if _, err := RenderPDF(matrixSource, &matrixPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF matrix rectstroke: %v", err)
	}
	if _, err := RenderPDF(plainSource, &plainPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF plain rectstroke: %v", err)
	}
	pdfTokens := strings.Fields(matrixPDF.String())
	containsPDFSequence := func(want ...string) bool {
		for start := 0; start+len(want) <= len(pdfTokens); start++ {
			matched := true
			for offset := range want {
				if pdfTokens[start+offset] != want[offset] {
					matched = false
					break
				}
			}
			if matched {
				return true
			}
		}
		return false
	}
	if !containsPDFSequence("0.000000", "0.000000", "1.000000", "RG") ||
		!containsPDFSequence("m") || !containsPDFSequence("l") ||
		!containsPDFSequence("h") || !containsPDFSequence("S") {
		t.Fatalf("PDF matrix rectstroke lost stroke color, path, or paint tokens: %s", matrixPDF.String())
	}
	if bytes.Equal(matrixPDF.Bytes(), plainPDF.Bytes()) {
		t.Fatal("PDF output did not reflect the optional rectstroke stroke matrix")
	}
}

func TestRenderRectStrokeArrayNegativeDimensionsWithCTMAndMatrixAcrossBackends(t *testing.T) {
	transforms := []struct {
		name   string
		matrix string
	}{
		{name: "sheared", matrix: "[1 0.5 0.25 1 2 1] concat"},
		{name: "rotated", matrix: "[0 1 -1 0 24 0] concat"},
	}
	negative := "[6 2 -4 4 14 8 -4 -4] [0 1 -1 0 20 0] rectstroke"
	normalized := "[2 2 4 4 10 4 4 4] [0 1 -1 0 20 0] rectstroke"

	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			makeSource := func(rectangles string) []byte {
				return []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 48 48\n" +
					transform.matrix + "\n" + rectangles + "\n%%EOF\n")
			}
			negativeSource := makeSource(negative)
			normalizedSource := makeSource(normalized)

			negativeRaster, _, err := Render(negativeSource, Options{})
			if err != nil {
				t.Fatalf("Render(negative dimensions): %v", err)
			}
			normalizedRaster, _, err := Render(normalizedSource, Options{})
			if err != nil {
				t.Fatalf("Render(normalized dimensions): %v", err)
			}
			if !bytes.Equal(negativeRaster.RGBA().Pix, normalizedRaster.RGBA().Pix) {
				t.Fatal("negative-dimension rectangle array differs from normalized geometry in raster output")
			}

			var negativeSVG, normalizedSVG bytes.Buffer
			if _, err := RenderSVG(negativeSource, &negativeSVG, Options{}); err != nil {
				t.Fatalf("RenderSVG(negative dimensions): %v", err)
			}
			if _, err := RenderSVG(normalizedSource, &normalizedSVG, Options{}); err != nil {
				t.Fatalf("RenderSVG(normalized dimensions): %v", err)
			}
			negativeSVGCoordinates, err := svgFirstPathCoordinates(negativeSVG.String())
			if err != nil {
				t.Fatalf("negative SVG path coordinates: %v", err)
			}
			normalizedSVGCoordinates, err := svgFirstPathCoordinates(normalizedSVG.String())
			if err != nil {
				t.Fatalf("normalized SVG path coordinates: %v", err)
			}
			if !reflect.DeepEqual(negativeSVGCoordinates, normalizedSVGCoordinates) {
				t.Fatalf("SVG rectangle-array geometry differs: negative=%v normalized=%v",
					negativeSVGCoordinates, normalizedSVGCoordinates)
			}

			var negativePDF, normalizedPDF bytes.Buffer
			if _, err := RenderPDF(negativeSource, &negativePDF, Options{}); err != nil {
				t.Fatalf("RenderPDF(negative dimensions): %v", err)
			}
			if _, err := RenderPDF(normalizedSource, &normalizedPDF, Options{}); err != nil {
				t.Fatalf("RenderPDF(normalized dimensions): %v", err)
			}
			negativePDFCoordinates, err := pdfPathCoordinates(negativePDF.String())
			if err != nil {
				t.Fatalf("negative PDF path coordinates: %v", err)
			}
			normalizedPDFCoordinates, err := pdfPathCoordinates(normalizedPDF.String())
			if err != nil {
				t.Fatalf("normalized PDF path coordinates: %v", err)
			}
			if !reflect.DeepEqual(negativePDFCoordinates, normalizedPDFCoordinates) {
				t.Fatalf("PDF rectangle-array geometry differs: negative=%v normalized=%v",
					negativePDFCoordinates, normalizedPDFCoordinates)
			}
		})
	}
}

func TestRenderPagesCapturesShowPageSnapshots(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
`)
	pages, _, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("rendered pages = %d; want 2", len(pages))
	}
	if got := pages[0].RGBA().RGBAAt(4, 4); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first page center = %+v; want red", got)
	}
	if got := pages[1].RGBA().RGBAAt(4, 4); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("second page center = %+v; want blue", got)
	}
	if pages[0].RGBA().RGBAAt(4, 4) == pages[1].RGBA().RGBAAt(4, 4) {
		t.Fatal("page snapshots alias or contain identical pixels")
	}
}

func TestRenderPagesUsesDeliveredCountInsteadOfDSCPageHint(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 8 8
%%Pages: 100000
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
`)
	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 {
		t.Fatalf("rendered pages = %d; want 1", len(pages))
	}
	if info.Pages != 1 {
		t.Fatalf("Info.Pages = %d; want actual delivered count 1", info.Pages)
	}
}
func TestRenderPagesIncludesFinalUndeliveredPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 1 0 setrgbcolor 1 1 7 7 rectfill
`)
	pages, _, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("rendered pages = %d; want 2", len(pages))
	}
	if got := pages[1].RGBA().RGBAAt(4, 4); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("final page center = %+v; want green", got)
	}
}

func TestRenderPagesWithoutShowPageReturnsOnePage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 8 8
0 0 1 setrgbcolor 1 1 7 7 rectfill
`)
	pages, _, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 {
		t.Fatalf("rendered pages = %d; want 1", len(pages))
	}
	if got := pages[0].RGBA().RGBAAt(4, 4); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("page center = %+v; want blue", got)
	}
}

func TestRenderEPSShowPageKeepsCompletedRasterPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
1 0 0 setrgbcolor 2 2 6 6 rectfill showpage
`)
	surface, _, err := Render(source, Options{})
	if err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(5, 5); got != (color.RGBA{R: 255, A: 255}) { t.Fatalf("pixel after showpage = %+v; want retained opaque red page", got) }
}

func TestRenderSVGPreservesVectorPaths(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
1 0 0 setrgbcolor newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath fill
0 0 1 setrgbcolor newpath 1 5 moveto 9 5 lineto stroke
`)
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil { t.Fatal(err) }
	for _, fragment := range []string{`<svg`, `<path`, `fill="#ff0000"`, `stroke="#0000ff"`, `viewBox="0 0 10 10"`} {
		if !bytes.Contains(output.Bytes(), []byte(fragment)) { t.Errorf("SVG output missing %q: %s", fragment, output.String()) }
	}
	if bytes.Contains(output.Bytes(), []byte("data:image/")) { t.Fatal("SVG unexpectedly rasterized vector paths") }
}

func TestRenderSVGPreservesFractionalHiResBoundingBox(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%HiResBoundingBox: 0.25 0.5 10.75 10.5
%%BoundingBox: 0 0 11 11
newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath 1 0 0 setrgbcolor fill
`)
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	for _, fragment := range []string{
		`width="10.5" height="10" viewBox="0 0 10.5 10"`,
		`scale(0.954545455 1.000000000)`,
			`fill="#ff0000"`,
	} {
		if !strings.Contains(output.String(), fragment) {
			t.Errorf("SVG is missing fractional HiRes geometry %q: %s", fragment, output.String())
		}
	}
	if err := xml.Unmarshal(output.Bytes(), new(struct{})); err != nil {
		t.Fatalf("SVG is not well-formed XML: %v", err)
	}

	var explicitlySized bytes.Buffer
	if _, err := RenderSVG(source, &explicitlySized, Options{Width: 21, Height: 8}); err != nil {
		t.Fatalf("RenderSVG with explicit dimensions: %v", err)
	}
	if !strings.Contains(explicitlySized.String(), `width="21" height="8" viewBox="0 0 21 8"`) {
		t.Fatalf("explicit SVG dimensions were not retained: %s", explicitlySized.String())
	}
}

func TestRenderSVGPagesPreservesVectorPaintAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
0 1 0 setrgbcolor 1 1 7 7 rectfill
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 3 || info.Pages != 3 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 3", len(pages), info.Pages)
	}
	want := []string{`fill="#ff0000"`, `fill="#0000ff"`, `fill="#00ff00"`}
	unwanted := [][]string{
		{`fill="#0000ff"`, `fill="#00ff00"`},
		{`fill="#ff0000"`, `fill="#00ff00"`},
		{`fill="#ff0000"`, `fill="#0000ff"`},
	}
	for index, page := range pages {
		if !bytes.Contains(page, []byte(`<svg`)) || !bytes.Contains(page, []byte(want[index])) {
			t.Errorf("SVG page %d does not contain its expected vector paint %q: %s", index, want[index], page)
		}
		for _, fragment := range unwanted[index] {
			if bytes.Contains(page, []byte(fragment)) {
				t.Errorf("SVG page %d leaked paint from another page (%q): %s", index, fragment, page)
			}
		}
		if bytes.Contains(page, []byte("data:image/")) {
			t.Errorf("SVG page %d unexpectedly rasterized vector paths", index)
		}
	}
}

// showpage delivers the current page but does not reset the PostScript
// graphics state or text cursor. Both vector backends must preserve the CTM,
// selected font, and current text position for the next page.
func TestVectorBackendsPreserveGraphicsStateAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont 12 scalefont setfont
[1 0.25 0.5 1 10 5] concat
5 30 moveto
(A) show
showpage
(B) show
showpage
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving graphics state: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	readSVGTextMatrix := func(page []byte, glyph string) [6]float64 {
		t.Helper()
		document := string(page)
		marker := `transform="matrix(`
		glyphIndex := strings.Index(document, ">"+glyph+"</text>")
		if glyphIndex < 0 {
			t.Fatalf("SVG page is missing glyph %q: %s", glyph, document)
		}
		start := strings.LastIndex(document[:glyphIndex], marker)
		if start < 0 {
			t.Fatalf("SVG page has no text matrix for glyph %q: %s", glyph, document)
		}
		start += len(marker)
		end := strings.Index(document[start:], `)"`)
		if end < 0 {
			t.Fatalf("SVG text matrix for glyph %q is unterminated: %s", glyph, document)
		}
		var matrix [6]float64
		if count, scanErr := fmt.Sscanf(document[start:start+end], "%f %f %f %f %f %f",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); scanErr != nil || count != len(matrix) {
			t.Fatalf("parse SVG text matrix for %q: read %d values, %v", glyph, count, scanErr)
		}
		return matrix
	}
	firstMatrix := readSVGTextMatrix(svgPages[0], "A")
	secondMatrix := readSVGTextMatrix(svgPages[1], "B")
	for index := 0; index < 4; index++ {
		if math.Abs(firstMatrix[index]-secondMatrix[index]) > 1e-6 {
			t.Errorf("SVG page 2 text basis component %d = %.9f; page 1 = %.9f", index, secondMatrix[index], firstMatrix[index])
		}
	}
	if math.Abs(firstMatrix[4]-secondMatrix[4])+math.Abs(firstMatrix[5]-secondMatrix[5]) < 1e-6 {
		t.Errorf("SVG text cursor did not advance across showpage: page 1 origin=(%.9f,%.9f), page 2 origin=(%.9f,%.9f)",
			firstMatrix[4], firstMatrix[5], secondMatrix[4], secondMatrix[5])
	}
	if !bytes.Contains(svgPages[1], []byte(`font-family="Helvetica"`)) {
		t.Errorf("SVG page 2 lost the selected Helvetica font: %s", svgPages[1])
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving graphics state: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.Bytes()
	pdfObject := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	if !strings.Contains(pdfObject(4), "<41> Tj") {
		t.Errorf("PDF first-page content lost glyph A: %s", pdfObject(4))
	}
	if !strings.Contains(pdfObject(6), "<42> Tj") {
		t.Errorf("PDF second-page content lost glyph B: %s", pdfObject(6))
	}
	if got := strings.Count(string(pdf), "/BaseFont /Helvetica"); got != 2 {
		t.Errorf("PDF Helvetica font dictionaries = %d; want one page-local resource per page", got)
	}
}

// TestVectorBackendsPreserveCurrentPathAcrossShowPage verifies that page
// delivery clears completed paint snapshots without discarding the live
// PostScript current path. A path started on one side of showpage and painted
// on the other must belong entirely to the page where stroke executes.
func TestVectorBackendsPreserveCurrentPathAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
newpath 1 1 moveto 4 1 lineto
showpage
8 1 lineto 8 8 lineto closepath stroke
showpage
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving current path: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	if strings.Contains(string(svgPages[0]), "<path ") {
		t.Fatalf("first SVG page unexpectedly contains the unpainted current path: %s", svgPages[0])
	}
	if !strings.Contains(string(svgPages[1]), "<path ") {
		t.Fatalf("second SVG page lost the current path continued across showpage: %s", svgPages[1])
	}

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages preserving current path: %v", err)
	}
	if len(pngPages) != 2 || pngInfo.Pages != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	countPaintedPixels := func(data []byte) int {
		t.Helper()
		decoded, decodeErr := png.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			t.Fatalf("decode PNG page: %v", decodeErr)
		}
		painted := 0
		bounds := decoded.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				_, _, _, alpha := decoded.At(x, y).RGBA()
				if alpha != 0 {
					painted++
				}
			}
		}
		return painted
	}
	if got := countPaintedPixels(pngPages[0]); got != 0 {
		t.Fatalf("first PNG page contains %d painted pixels from an unfinished path; want 0", got)
	}
	if got := countPaintedPixels(pngPages[1]); got == 0 {
		t.Fatal("second PNG page contains no painted pixels after continuing the current path across showpage")
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 100, nil, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages preserving current path: %v", err)
	}
	if len(jpegPages) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	countNonWhitePixels := func(data []byte) int {
		t.Helper()
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page: %v", decodeErr)
		}
		nonWhite := 0
		bounds := decoded.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, _ := decoded.At(x, y).RGBA()
				if red < 0xf000 || green < 0xf000 || blue < 0xf000 {
					nonWhite++
				}
			}
		}
		return nonWhite
	}
	if got := countNonWhitePixels(jpegPages[0]); got != 0 {
		t.Fatalf("first JPEG page contains %d non-white pixels from an unfinished path; want 0", got)
	}
	if got := countNonWhitePixels(jpegPages[1]); got == 0 {
		t.Fatal("second JPEG page contains no non-white pixels after continuing the current path across showpage")
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving current path: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	contentStream := func(objectNumber int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		start := strings.Index(pdf, string(header))
		if start < 0 {
			t.Fatalf("PDF content object %d is missing", objectNumber)
		}
		start += len(header)
		end := strings.Index(pdf[start:], "\nendobj")
		if end < 0 {
			t.Fatalf("PDF content object %d is unterminated", objectNumber)
		}
		body := pdf[start : start+end]
		stream := strings.Index(body, "stream\n")
		if stream < 0 {
			t.Fatalf("PDF content object %d has no stream: %s", objectNumber, body)
		}
		stream += len("stream\n")
		streamEnd := strings.Index(body[stream:], "endstream")
		if streamEnd < 0 {
			t.Fatalf("PDF content object %d has no endstream marker", objectNumber)
		}
		return body[stream : stream+streamEnd]
	}
	pageContentObjects := make([]int, 0, 2)
	pageSearchOffset := 0
	for {
		pageOffset := strings.Index(pdf[pageSearchOffset:], "/Type /Page /Parent ")
		if pageOffset < 0 {
			break
		}
		pageOffset += pageSearchOffset
		pageEnd := strings.Index(pdf[pageOffset:], "endobj")
		if pageEnd < 0 {
			t.Fatalf("PDF page dictionary at byte %d is unterminated", pageOffset)
		}
		pageDictionary := pdf[pageOffset : pageOffset+pageEnd]
		contentsOffset := strings.Index(pageDictionary, "/Contents ")
		if contentsOffset < 0 {
			t.Fatalf("PDF page dictionary has no /Contents reference: %s", pageDictionary)
		}
		var contentObject int
		if _, err := fmt.Sscanf(pageDictionary[contentsOffset:], "/Contents %d 0 R", &contentObject); err != nil {
			t.Fatalf("parse page /Contents reference: %v", err)
		}
		pageContentObjects = append(pageContentObjects, contentObject)
		pageSearchOffset = pageOffset + pageEnd + len("endobj")
	}
	if len(pageContentObjects) != 2 {
		t.Fatalf("PDF page content objects = %v; want exactly two page streams", pageContentObjects)
	}
	firstPageContent := contentStream(pageContentObjects[0])
	secondPageContent := contentStream(pageContentObjects[1])
	if strings.Contains(firstPageContent, "S\n") {
		t.Fatalf("first PDF page unexpectedly painted the unfinished path: %s", firstPageContent)
	}
	if !strings.Contains(secondPageContent, "S\n") {
		t.Fatalf("second PDF page lost the path stroke after showpage: %s", secondPageContent)
	}
}

// showpage must preserve the current clipping path as part of the
// PostScript graphics state, even though each vector output page is isolated.
func TestVectorBackendsPreserveClipAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
newpath 2 2 moveto 8 2 lineto 8 8 lineto 2 8 lineto closepath clip
newpath
showpage
0 0 10 10 rectfill
showpage
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving clipping path: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	firstSVG, secondSVG := string(svgPages[0]), string(svgPages[1])
	if strings.Contains(firstSVG, "<clipPath ") || strings.Contains(firstSVG, "<path ") {
		t.Errorf("empty first SVG page unexpectedly contains clipping or paint elements: %s", firstSVG)
	}
	if !strings.Contains(secondSVG, "<clipPath ") ||
		!strings.Contains(secondSVG, `clip-path="url(#clip-0-0)"`) ||
		!strings.Contains(secondSVG, "<path ") {
		t.Errorf("second SVG page did not retain and apply the first-page clipping path: %s", secondSVG)
	}
	if err := xml.Unmarshal(svgPages[1], new(struct{})); err != nil {
		t.Errorf("second SVG page is not well-formed XML: %v", err)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving clipping path: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.Bytes()
	contentObject := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF content object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF content object %d is unterminated", number)
		}
		body := string(pdf[start : start+end])
		stream := strings.Index(body, "stream\n")
		if stream < 0 {
			t.Fatalf("PDF object %d has no content stream: %s", number, body)
		}
		stream += len("stream\n")
		streamEnd := strings.Index(body[stream:], "endstream")
		if streamEnd < 0 {
			t.Fatalf("PDF object %d has no endstream marker: %s", number, body)
		}
		return body[stream : stream+streamEnd]
	}
	if strings.Contains(contentObject(4), "W\n") {
		t.Errorf("first PDF page unexpectedly contains a clipping operator: %s", contentObject(4))
	}
	secondContent := contentObject(6)
	if !strings.Contains(secondContent, "W\nn\n") || !strings.Contains(secondContent, "f\n") {
		t.Errorf("second PDF page did not retain and apply the clipping path: %s", secondContent)
	}
}

// showpage delivers pixels but does not reset the PostScript fill color.
func TestVectorBackendsPreserveFillColorAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
1 0 0 setrgbcolor
1 1 8 8 rectfill
showpage
1 1 8 8 rectfill
showpage
`)

	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving fill color: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		if !bytes.Contains(page, []byte(`fill="#ff0000"`)) {
			t.Errorf("SVG page %d did not retain red fill color: %s", index+1, page)
		}
	}

	var output bytes.Buffer
	pdfInfo, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving fill color: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := output.Bytes()
	for index, objectNumber := range []int{4, 6} {
		header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF page %d content object %d is missing", index+1, objectNumber)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF page %d content object is unterminated", index+1)
		}
		body := string(pdf[start : start+end])
		stream := strings.Index(body, "stream\n")
		if stream < 0 {
			t.Fatalf("PDF page %d has no content stream: %s", index+1, body)
		}
		stream += len("stream\n")
		streamEnd := strings.Index(body[stream:], "endstream")
		if streamEnd < 0 {
			t.Fatalf("PDF page %d content stream is unterminated: %s", index+1, body)
		}
		content := body[stream : stream+streamEnd]
		if !strings.Contains(content, "1.000000 0.000000 0.000000 rg") ||
			!strings.Contains(content, "f\n") {
			t.Errorf("PDF page %d did not retain and paint with red fill color: %s", index+1, content)
		}
	}
}

func TestVectorBackendsPreserveStrokeStyleAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 20 12
4 setlinewidth
2 setlinecap
2 setlinejoin
newpath 2 8 moveto 8 8 lineto stroke
showpage
newpath 2 4 moveto 8 4 lineto stroke
showpage
`)

	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving stroke style: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		for _, fragment := range []string{
			`stroke-width="4.000000"`,
			`stroke-linecap="square"`,
			`stroke-linejoin="bevel"`,
		} {
			if !bytes.Contains(page, []byte(fragment)) {
				t.Errorf("SVG page %d omitted retained stroke style %q: %s", index+1, fragment, page)
			}
		}
	}

	var pdf bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdf, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving stroke style: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdfSource := pdf.String()
	for _, fragment := range []string{"4.000000 w\n", "2 J\n", "2 j\n"} {
		if count := strings.Count(pdfSource, fragment); count != 2 {
			t.Errorf("PDF stroke operator %q count = %d; want one on each of two pages", strings.TrimSpace(fragment), count)
		}
	}
}

func TestVectorBackendsPreserveStrokeDashAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 20 12
4 setlinewidth
[3 2] 1 setdash
newpath 2 8 moveto 18 8 lineto stroke
showpage
newpath 2 4 moveto 18 4 lineto stroke
showpage
`)

	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages preserving dash pattern: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		if bytes.Contains(page, []byte(`stroke-dasharray=`)) {
			t.Errorf("SVG page %d unexpectedly serialized a native dash array instead of explicit runs: %s", index+1, page)
		}
		// The path remains in PostScript user space; the SVG matrix
		// performs the page-local Y inversion (12 - y).
		y := "8.000000000"
		if index == 1 {
			y = "4.000000000"
		}
		expected := fmt.Sprintf("M 2.000000000 %s L 4.000000000 %s", y, y)
		if !bytes.Contains(page, []byte(expected)) {
			t.Errorf("SVG page %d did not retain the dash pattern and phase (%q): %s", index+1, expected, page)
		}
	}

	var pdf bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdf, Options{})
	if err != nil {
		t.Fatalf("RenderPDF preserving dash pattern: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdfSource := pdf.String()
	for _, y := range []string{"8.000000", "4.000000"} {
		expected := fmt.Sprintf("2.000000 %s m\n4.000000 %s l", y, y)
		if !strings.Contains(pdfSource, expected) {
			t.Errorf("PDF did not retain dash pattern and phase on page at y=%s: missing %q", y, expected)
		}
	}
	if strings.Contains(pdfSource, "[3.000000 2.000000] 1.000000 d") {
		t.Fatalf("PDF unexpectedly emitted an unexpanded dash operator: %s", pdfSource)
	}
}

func TestRenderSVGPagesKeepsTextPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont 12 scalefont setfont
5 30 moveto (A) show
showpage
/Courier findfont 12 scalefont setfont
5 20 moveto (B) show
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with text: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index, err)
		}
	}
	first, second := string(pages[0]), string(pages[1])
	if !strings.Contains(first, "<text") || !strings.Contains(first, ">A</text>") {
		t.Errorf("first SVG page is missing its Helvetica text: %s", first)
	}
	if strings.Contains(first, ">B</text>") || strings.Contains(second, ">A</text>") {
		t.Errorf("SVG text leaked across page boundary: first=%s second=%s", first, second)
	}
	if !strings.Contains(second, ">B</text>") || !strings.Contains(second, `font-family="Courier"`) {
		t.Errorf("second SVG page is missing its Courier text: %s", second)
	}
}

func TestRenderSVGPagesKeepsImageResourcesPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 2 2
2 2 8 [1 0 0 -1 0 2] <ff000080> image
showpage
2 2 8 [1 0 0 -1 0 2] <008080ff> image
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with images: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	const prefix = "data:image/png;base64,"
	decoded := make([]image.Image, len(pages))
	for index, page := range pages {
		decoder := xml.NewDecoder(bytes.NewReader(page))
		var imageHrefs []string
		for {
			token, tokenErr := decoder.Token()
			if tokenErr == io.EOF {
				break
			}
			if tokenErr != nil {
				t.Fatalf("decode SVG page %d: %v", index, tokenErr)
			}
			element, ok := token.(xml.StartElement)
			if !ok || element.Name.Local != "image" {
				continue
			}
			for _, attribute := range element.Attr {
				if attribute.Name.Local == "href" {
					imageHrefs = append(imageHrefs, attribute.Value)
					break
				}
			}
		}
		if len(imageHrefs) != 1 {
			t.Fatalf("SVG page %d image count = %d; want 1: %s", index, len(imageHrefs), page)
		}
		href := imageHrefs[0]
		if !strings.HasPrefix(href, prefix) {
			t.Fatalf("SVG page %d image href = %q; want embedded PNG", index, href)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
		if err != nil {
			t.Fatalf("decode SVG page %d image data: %v", index, err)
		}
		decoded[index], err = png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG page %d embedded PNG: %v", index, err)
		}
		if got := decoded[index].Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Errorf("SVG page %d image size = %v; want 2x2", index, got)
		}
	}

	wantPixels := [][]color.RGBA{
		{{R: 255, G: 255, B: 255, A: 255}, {A: 255}, {A: 255}, {R: 128, G: 128, B: 128, A: 255}},
		{{A: 255}, {R: 128, G: 128, B: 128, A: 255}, {R: 128, G: 128, B: 128, A: 255}, {R: 255, G: 255, B: 255, A: 255}},
	}
	for pageIndex, want := range wantPixels {
		for pixelIndex, expected := range want {
			x, y := pixelIndex%2, pixelIndex/2
			got := color.RGBAModel.Convert(decoded[pageIndex].At(x, y)).(color.RGBA)
			if got != expected {
				t.Errorf("SVG page %d embedded pixel (%d,%d) = %+v; want %+v", pageIndex, x, y, got, expected)
			}
		}
	}
}

func TestRenderSVGPagesKeepsMixedContentPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
1 0 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 12 scalefont setfont
2 8 moveto (A) show
2 2 8 [1 0 0 -1 0 2] <ff000080> image
showpage
0 0 1 setrgbcolor 1 1 8 8 rectfill
/Courier findfont 12 scalefont setfont
2 8 moveto (B) show
2 2 8 [1 0 0 -1 0 2] <008080ff> image
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with mixed content: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	required := [][]string{
		{`fill="#ff0000"`, `font-family="Helvetica"`, `>A</text>`, "<path", "<text", "<image"},
		{`fill="#0000ff"`, `font-family="Courier"`, `>B</text>`, "<path", "<text", "<image"},
	}
	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index, err)
		}
		for _, fragment := range required[index] {
			if !bytes.Contains(page, []byte(fragment)) {
				t.Errorf("SVG page %d is missing mixed-content element %q: %s", index, fragment, page)
			}
		}
	}
	first, second := string(pages[0]), string(pages[1])
	if strings.Contains(first, `fill="#0000ff"`) || strings.Contains(first, `font-family="Courier"`) || strings.Contains(first, ">B</text>") {
		t.Errorf("second-page content leaked into first SVG: %s", first)
	}
	if strings.Contains(second, `fill="#ff0000"`) || strings.Contains(second, `font-family="Helvetica"`) || strings.Contains(second, ">A</text>") {
		t.Errorf("first-page content leaked into second SVG: %s", second)
	}
	if strings.Count(first, "<image ") != 1 || strings.Count(second, "<image ") != 1 {
		t.Errorf("each SVG page must contain exactly one image: first=%s second=%s", first, second)
	}
}

func TestRenderMixedContentAcrossAllBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
1 0 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 12 scalefont setfont
2 8 moveto (A) show
2 2 8 [1 0 0 -1 0 2] <ff000080> image
showpage
0 0 1 setrgbcolor 1 1 8 8 rectfill
/Courier findfont 12 scalefont setfont
2 8 moveto (B) show
2 2 8 [1 0 0 -1 0 2] <008080ff> image
showpage
`)

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages mixed content: %v", err)
	}
	if len(pngPages) != 2 || pngInfo.Pages != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 10, Y: 10}) {
			t.Errorf("PNG page %d dimensions = %v; want 10x10", index+1, got)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 90, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages mixed content: %v", err)
	}
	if len(jpegPages) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 10, Y: 10}) {
			t.Errorf("JPEG page %d dimensions = %v; want 10x10", index+1, got)
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages mixed content: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for index, page := range svgPages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
	}
	firstSVG, secondSVG := string(svgPages[0]), string(svgPages[1])
	for _, fragment := range []string{`fill="#ff0000"`, `font-family="Helvetica"`, `>A</text>`, "<path", "<text", "<image"} {
		if !strings.Contains(firstSVG, fragment) {
			t.Errorf("first SVG page missing %q: %s", fragment, firstSVG)
		}
	}
	for _, fragment := range []string{`fill="#0000ff"`, `font-family="Courier"`, `>B</text>`, "<path", "<text", "<image"} {
		if !strings.Contains(secondSVG, fragment) {
			t.Errorf("second SVG page missing %q: %s", fragment, secondSVG)
		}
	}
	if strings.Contains(firstSVG, `fill="#0000ff"`) || strings.Contains(firstSVG, `font-family="Courier"`) || strings.Contains(firstSVG, ">B</text>") {
		t.Errorf("second-page content leaked into first SVG: %s", firstSVG)
	}
	if strings.Contains(secondSVG, `fill="#ff0000"`) || strings.Contains(secondSVG, `font-family="Helvetica"`) || strings.Contains(secondSVG, ">A</text>") {
		t.Errorf("first-page content leaked into second SVG: %s", secondSVG)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF mixed content: %v", err)
	}
	if pdfInfo.Pages != 2 || strings.Count(pdfOutput.String(), "/Type /Page /Parent 2 0 R") != 2 {
		t.Fatalf("PDF page count = %d; want exactly 2 page objects", pdfInfo.Pages)
	}
	pdf := pdfOutput.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	firstPage, secondPage := objectBody(4), objectBody(6)
	for _, fragment := range []string{"1.000000 0.000000 0.000000 rg", "<41> Tj", "/Im1 Do"} {
		if !strings.Contains(firstPage, fragment) {
			t.Errorf("first PDF page content missing %q: %s", fragment, firstPage)
		}
	}
	for _, fragment := range []string{"0.000000 0.000000 1.000000 rg", "<42> Tj", "/Im1 Do"} {
		if !strings.Contains(secondPage, fragment) {
			t.Errorf("second PDF page content missing %q: %s", fragment, secondPage)
		}
	}
	if strings.Contains(firstPage, "0.000000 0.000000 1.000000 rg") || strings.Contains(firstPage, "<42> Tj") {
		t.Errorf("second-page content leaked into first PDF page: %s", firstPage)
	}
	if strings.Contains(secondPage, "1.000000 0.000000 0.000000 rg") || strings.Contains(secondPage, "<41> Tj") {
		t.Errorf("first-page content leaked into second PDF page: %s", secondPage)
	}
	for pageNumber, pageObject := range []int{3, 5} {
		body := objectBody(pageObject)
		if !strings.Contains(body, "/Font << /F1 ") || !strings.Contains(body, "/XObject << /Im1 ") {
			t.Errorf("PDF page %d does not bind its own font and image resources: %s", pageNumber+1, body)
		}
	}
}

func pdfContentOperators(source string) ([]string, error) {
	start := strings.Index(source, "stream\n")
	if start < 0 { return nil, fmt.Errorf("PDF content stream not found") }
	start += len("stream\n")
	end := strings.Index(source[start:], "endstream")
	if end < 0 { return nil, fmt.Errorf("PDF content stream terminator not found") }
	return strings.Fields(source[start:start+end]), nil
}

func containsString(values []string, expected string) bool {
	for _, value := range values { if value == expected { return true } }
	return false
}

func containsOperatorSequence(values []string, sequence ...string) bool {
	if len(sequence) == 0 || len(sequence) > len(values) { return false }
	for i := 0; i <= len(values)-len(sequence); i++ {
		match := true
		for j := range sequence { if values[i+j] != sequence[j] { match = false; break } }
		if match { return true }
	}
	return false
}

func TestVectorBackendsUsePostScriptNonzeroWindingFill(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
newpath
1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath
3 3 moveto 7 3 lineto 7 7 lineto 3 7 lineto closepath
fill
`)

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG(nonzero fill): %v", err)
	}
	if !strings.Contains(svg.String(), `fill-rule="nonzero"`) {
		t.Fatalf("SVG does not declare PostScript's nonzero winding rule: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF(nonzero fill): %v", err)
	}
	pdfOperators, err := pdfContentOperators(pdf.String())
	if err != nil { t.Fatalf("read PDF content operators: %v", err) }
	if !containsString(pdfOperators, "f") {
		t.Fatalf("PDF does not use the nonzero winding fill operator: %s", pdf.String())
	}
	if containsString(pdfOperators, "f*") {
		t.Fatalf("PDF unexpectedly uses the even-odd fill operator: %s", pdf.String())
	}
}

func TestVectorBackendsPreserveNonZeroWindingUnderReflection(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 16 16
[-1 0 0 1 12 0] concat
newpath
1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath
3 3 moveto 3 7 lineto 7 7 lineto 7 3 lineto closepath
1 0 0 setrgbcolor fill
`)

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG(reflected compound fill): %v", err)
	}
	svgOutput := svg.String()
	if !strings.Contains(svgOutput, `fill-rule="nonzero"`) {
		t.Fatalf("SVG lost the nonzero winding rule: %s", svgOutput)
	}
	for _, fragment := range []string{
		"M 11.000000000 15.000000000 L 3.000000000 15.000000000 L 3.000000000 7.000000000 L 11.000000000 7.000000000 Z",
		"M 9.000000000 13.000000000 L 9.000000000 9.000000000 L 5.000000000 9.000000000 L 5.000000000 13.000000000 Z",
	} {
		if !strings.Contains(svgOutput, fragment) {
			t.Errorf("SVG did not preserve reflected contour direction %q: %s", fragment, svgOutput)
		}
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF(reflected compound fill): %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read reflected PDF operators: %v", err)
	}
	if !containsString(operators, "f") || containsString(operators, "f*") {
		t.Fatalf("PDF did not retain nonzero fill semantics: %v", operators)
	}
	moveCount := 0
	for _, operator := range operators {
		if operator == "m" {
			moveCount++
		}
	}
	if moveCount != 2 {
		t.Fatalf("PDF compound path move operators = %d; want 2: %v", moveCount, operators)
	}
}

func TestVectorBackendsSerializeEvenOddClipping(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
gsave
newpath 1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath 3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath eoclip
newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath fill
`)
	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil { t.Fatalf("RenderSVG(eoclip): %v", err) }
	if !strings.Contains(svg.String(), `clip-rule="evenodd"`) { t.Fatalf("SVG does not preserve even-odd clip rule: %s", svg.String()) }
	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil { t.Fatalf("RenderPDF(eoclip): %v", err) }
	operators, err := pdfContentOperators(pdf.String())
	if err != nil { t.Fatal(err) }
	if !containsString(operators, "W*") { t.Fatalf("PDF does not use W* for even-odd clipping: %s", pdf.String()) }
}

func TestVectorBackendsPreserveBezierClippingPaths(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 32 32
newpath 2 8 moveto 2 2 10 2 10 8 curveto 10 10 lineto 2 10 lineto closepath clip
newpath 0 0 moveto 32 0 lineto 32 32 lineto 0 32 lineto closepath fill
`)
	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil { t.Fatalf("RenderSVG(cubic clip): %v", err) }
	if !strings.Contains(svg.String(), "<clipPath") || !strings.Contains(svg.String(), " C ") {
		t.Fatalf("SVG did not preserve cubic clipping geometry: %s", svg.String())
	}
	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil { t.Fatalf("RenderPDF(cubic clip): %v", err) }
	operators, err := pdfContentOperators(pdf.String())
	if err != nil { t.Fatal(err) }
	if !containsString(operators, "c") || !containsOperatorSequence(operators, "W", "n") {
		t.Fatalf("PDF did not preserve cubic clipping geometry and nonzero clip operator: %s", pdf.String())
	}
}

func TestVectorBackendsSerializeNestedClippingPaths(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
newpath 1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath clip
newpath 3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath clip
newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath 1 0 0 setrgbcolor fill
`)
	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil { t.Fatalf("RenderSVG(clipping): %v", err) }
	if got := strings.Count(svg.String(), "<clipPath "); got != 2 { t.Fatalf("SVG clipPath count = %d; want 2: %s", got, svg.String()) }
	if !strings.Contains(svg.String(), "clip-path=\"url(#clip-") { t.Fatalf("SVG paint does not reference its clipping path: %s", svg.String()) }
	if !strings.Contains(svg.String(), "clip-rule=\"nonzero\"") { t.Fatalf("SVG clipping path does not use nonzero winding: %s", svg.String()) }

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil { t.Fatalf("RenderPDF(clipping): %v", err) }
	nestedClipOperators, parseErr := pdfContentOperators(pdf.String())
	if parseErr != nil { t.Fatalf("read PDF content operators: %v", parseErr) }
	if !containsOperatorSequence(nestedClipOperators, "W", "n") { t.Fatalf("PDF nonzero clip operators missing: %s", pdf.String()) }
	if !containsString(nestedClipOperators, "f") { t.Fatalf("PDF clipped paint missing nonzero fill operator: %s", pdf.String()) }
}

func TestVectorBackendsPreserveEvenOddClippingRule(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
newpath
1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath
3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath
eoclip
newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath
1 0 0 setrgbcolor fill
`)
	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG(even-odd clipping): %v", err)
	}
	if !strings.Contains(svg.String(), `clip-rule="evenodd"`) {
		t.Fatalf("SVG did not preserve even-odd clipping rule: %s", svg.String())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF(even-odd clipping): %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsOperatorSequence(operators, "W*", "n") {
		t.Fatalf("PDF did not preserve even-odd clipping operators: %s", pdf.String())
	}

	surface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render(even-odd clipping): %v", err)
	}
	if got := surface.RGBA().RGBAAt(2, 9); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside even-odd clip = %+v; want opaque red", got)
	}
	if got := surface.RGBA().RGBAAt(6, 6); got.A != 0 {
		t.Fatalf("pixel in even-odd hole = %+v; want transparent", got)
	}
}

func TestRenderSVGPreservesNativeCubicCommands(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
		"newpath 10 10 moveto 20 80 80 80 90 10 curveto stroke\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil { t.Fatal(err) }
	if !strings.Contains(output.String(), " C ") { t.Fatalf("SVG did not preserve cubic command: %s", output.String()) }
	if strings.Contains(output.String(), " L ") { t.Fatalf("SVG flattened native cubic into lines: %s", output.String()) }
}

func TestRenderSVGRejectsNilWriter(t *testing.T) {
	if _, err := RenderSVG([]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n"), nil, Options{}); err == nil { t.Fatal("nil SVG writer accepted") }
}

func TestRenderPDFProducesNativeVectorPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 10 20 30 40
1 0 0 setrgbcolor newpath 12 22 moveto 28 22 lineto 28 38 lineto 12 38 lineto closepath fill
0 0 1 setrgbcolor newpath 12 30 moveto 28 30 lineto stroke
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil { t.Fatal(err) }
	if info.Format.String() != "EPS" { t.Fatalf("format = %v; want EPS", info.Format) }
	pdf := output.String()
	for _, fragment := range []string{"%PDF-1.4", "/Type /Catalog", "/Type /Pages", "/Type /Page", "/MediaBox [0 0 20.000000 20.000000]", "/Length ", "1.000000 0.000000 0.000000 rg", "0.000000 0.000000 1.000000 RG", "f", "\nS\n", "xref", "startxref", "%%EOF"} {
		if !strings.Contains(pdf, fragment) { t.Errorf("PDF missing %q", fragment) }
	}
	if !strings.Contains(pdf, " m\n") || !strings.Contains(pdf, " l\n") { t.Fatal("PDF content does not contain native vector path operators") }
	if strings.Contains(pdf, "/Subtype /Image") { t.Fatal("PDF unexpectedly embeds a raster image") }
}
func TestRenderPDFCreatesMultiplePageTreeEntriesForShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if info.Pages != 2 {
		t.Fatalf("rendered PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.String()
	for _, fragment := range []string{
		"/Type /Pages /Kids [ 3 0 R 5 0 R ] /Count 2",
		"/Type /Page /Parent 2 0 R",
		"1.000000 0.000000 0.000000 rg",
		"0.000000 0.000000 1.000000 rg",
		"f\n", // PDF path operators are newline-delimited, not space-prefixed.
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("multi-page PDF missing %q", fragment)
		}
	}
	if strings.Contains(pdf, "/Subtype /Image") {
		t.Fatal("vector-only multi-page PDF unexpectedly contains raster image XObjects")
	}
	if got := strings.Count(pdf, "1.000000 0.000000 0.000000 rg"); got != 1 {
		t.Fatalf("red vector paint commands = %d; want 1 (page events must not leak across showpage)", got)
	}
	if got := strings.Count(pdf, "0.000000 0.000000 1.000000 rg"); got != 1 {
		t.Fatalf("blue vector paint commands = %d; want 1 (page events must not leak across showpage)", got)
	}
	if got := strings.Count(pdf, "/Type /Page /Parent 2 0 R"); got != 2 {
		t.Fatalf("PDF page objects = %d; want 2", got)
	}
	if !strings.Contains(pdf, "startxref") || !strings.HasSuffix(strings.TrimSpace(pdf), "%%EOF") {
		t.Fatal("multi-page PDF has incomplete cross-reference/trailer")
	}
}

func TestRenderPDFKeepsImageResourcesPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 2 2
2 2 8 [1 0 0 -1 0 2] { <ff000000> } { <0000ff00> } { <000000ff> } true 3 colorimage
showpage
2 2 8 [1 0 0 -1 0 2] { <00ff0000> } { <ff000000> } { <0000ffff> } true 3 colorimage
showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with multi-page color images: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte("\nendobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	imageReference := func(pageObject int) int {
		t.Helper()
		body := objectBody(pageObject)
		start := strings.Index(body, "/XObject <<")
		if start < 0 {
			t.Fatalf("page object %d has no XObject resources: %s", pageObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start:], "/XObject << /Im1 %d 0 R", &number); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		return number
	}
	firstImage, secondImage := imageReference(3), imageReference(5)
	if firstImage == secondImage {
		t.Fatalf("both pages reference image object %d; want independent XObjects", firstImage)
	}
	firstBody, secondBody := objectBody(firstImage), objectBody(secondImage)
	if !strings.Contains(firstBody, "/ColorSpace /DeviceRGB") ||
		!strings.Contains(secondBody, "/ColorSpace /DeviceRGB") {
		t.Fatalf("page image objects are not DeviceRGB: first=%s second=%s", firstBody, secondBody)
	}
	streams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(streams) != 2 {
		t.Fatalf("PDF RGB image streams = %d; want 2", len(streams))
	}
	if !bytes.Equal(streams[0], []byte{255, 0, 0, 0, 0, 0, 0, 255, 0, 0, 0, 255}) {
		t.Fatalf("first page RGB samples = %v; want red/black/green/blue", streams[0])
	}
	if !bytes.Equal(streams[1], []byte{0, 255, 0, 255, 0, 0, 0, 0, 255, 0, 0, 255}) {
		t.Fatalf("second page RGB samples = %v; want green/red/blue/blue", streams[1])
	}
	if !strings.Contains(objectBody(4), "/Im1 Do") || !strings.Contains(objectBody(6), "/Im1 Do") {
		t.Fatal("both page content streams must draw their own image resource")
	}
}

func TestRenderPDFKeepsTextEncodingAndToUnicodePageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 30 moveto (A) show
showpage
/Courier findfont dup /Encoding get dup 65 /C put pop
12 scalefont setfont 5 20 moveto (A) show
showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF multi-page custom encodings: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte("\nendobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	pageFont := func(pageObject int) int {
		t.Helper()
		body := objectBody(pageObject)
		const marker = "/Font << /F1 "
		start := strings.Index(body, marker)
		if start < 0 {
			t.Fatalf("page object %d has no F1 resource: %s", pageObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(marker):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d font reference: %v", pageObject, err)
		}
		return number
	}
	toUnicode := func(fontObject int) string {
		t.Helper()
		body := objectBody(fontObject)
		start := strings.Index(body, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start:], "/ToUnicode %d 0 R", &number); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		return objectBody(number)
	}

	firstFont, secondFont := pageFont(3), pageFont(5)
	if firstFont == secondFont {
		t.Fatalf("both pages share font object %d; want independent page-local resources", firstFont)
	}
	firstFontBody, secondFontBody := objectBody(firstFont), objectBody(secondFont)
	for index, check := range []struct {
		name, body, baseFont, difference, unicode string
	}{
		{"first page", firstFontBody, "/BaseFont /Helvetica", "/Differences [ 65 /B ]", "<41> <0042>"},
		{"second page", secondFontBody, "/BaseFont /Courier", "/Differences [ 65 /C ]", "<41> <0043>"},
	} {
		if !strings.Contains(check.body, check.baseFont) || !strings.Contains(check.body, check.difference) {
			t.Errorf("%s font dictionary lost its base font or encoding: %s", check.name, check.body)
		}
		fontObject := firstFont
		if index == 1 {
			fontObject = secondFont
		}
		cmap := toUnicode(fontObject)
		if !strings.Contains(cmap, check.unicode) {
			t.Errorf("%s ToUnicode stream is missing %q: %s", check.name, check.unicode, cmap)
		}
	}
	if firstCMap, secondCMap := toUnicode(firstFont), toUnicode(secondFont); firstCMap == secondCMap {
		t.Fatal("both pages share identical ToUnicode streams; expected page-specific character mappings")
	}
	if !strings.Contains(objectBody(4), "<41> Tj") || !strings.Contains(objectBody(6), "<41> Tj") {
		t.Fatal("both page content streams must retain their own text-show operation")
	}
}


func TestRenderPDFKeepsMultipleFontEncodingsDistinctWithinOnePage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 30 moveto (A) show
/Helvetica findfont dup /Encoding get dup 65 /C put pop
12 scalefont setfont 5 15 moveto (A) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with same-page encoding changes: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte("\nendobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	page := objectBody(3)
	fontDictionaryStart := strings.Index(page, "/Font <<")
	if fontDictionaryStart < 0 {
		t.Fatalf("page has no font resource dictionary: %s", page)
	}
	fontDictionaryEnd := strings.Index(page[fontDictionaryStart:], ">>")
	if fontDictionaryEnd < 0 {
		t.Fatalf("page has an unterminated font resource dictionary: %s", page)
	}
	fontDictionary := page[fontDictionaryStart : fontDictionaryStart+fontDictionaryEnd+2]
	fontRefs := make(map[string]int)
	fields := strings.Fields(strings.NewReplacer("<<", " ", ">>", " ").Replace(fontDictionary))
	for index := 0; index+2 < len(fields); index++ {
		if !strings.HasPrefix(fields[index], "/F") || fields[index+1] == "" {
			continue
		}
		var objectNumber int
		if _, err := fmt.Sscanf(fields[index+1], "%d", &objectNumber); err == nil && fields[index+2] == "0" {
			fontRefs[strings.TrimPrefix(fields[index], "/")] = objectNumber
		}
	}
	if len(fontRefs) != 2 {
		t.Fatalf("page font resources = %v; want two distinct encoding resources: %s", fontRefs, page)
	}
	firstFont, firstOK := fontRefs["F1"]
	secondFont, secondOK := fontRefs["F2"]
	if !firstOK || !secondOK || firstFont == secondFont {
		t.Fatalf("expected distinct F1/F2 font objects, got %v", fontRefs)
	}
	fontAndCMap := func(fontObject int) (string, string) {
		t.Helper()
		fontBody := objectBody(fontObject)
		start := strings.Index(fontBody, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, fontBody)
		}
		var cmapObject int
		if _, err := fmt.Sscanf(fontBody[start:], "/ToUnicode %d 0 R", &cmapObject); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		return fontBody, objectBody(cmapObject)
	}
	firstDictionary, firstCMap := fontAndCMap(firstFont)
	secondDictionary, secondCMap := fontAndCMap(secondFont)
	if !strings.Contains(firstDictionary, "/BaseFont /Helvetica") ||
		!strings.Contains(firstDictionary, "/Differences [ 65 /B ]") {
		t.Errorf("F1 does not retain the first encoding: %s", firstDictionary)
	}
	if !strings.Contains(secondDictionary, "/BaseFont /Helvetica") ||
		!strings.Contains(secondDictionary, "/Differences [ 65 /C ]") {
		t.Errorf("F2 does not retain the second encoding: %s", secondDictionary)
	}
	if !strings.Contains(firstCMap, "<41> <0042>") {
		t.Errorf("F1 ToUnicode mapping is incorrect: %s", firstCMap)
	}
	if !strings.Contains(secondCMap, "<41> <0043>") {
		t.Errorf("F2 ToUnicode mapping is incorrect: %s", secondCMap)
	}
	if firstCMap == secondCMap {
		t.Fatal("same-page font encodings unexpectedly share a ToUnicode stream")
	}
	content := objectBody(4)
	if strings.Count(content, "BT\n") != 2 ||
		!strings.Contains(content, "/F1 1000 Tf") ||
		!strings.Contains(content, "/F2 1000 Tf") ||
		strings.Count(content, "<41> Tj") != 2 {
		t.Fatalf("page content does not select both encoded fonts for their respective text: %s", content)
	}
}

func TestRenderPDFMultipageXrefOffsetsPointToObjects(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 6 6
1 0 0 setrgbcolor 0 0 6 6 rectfill showpage
0 0 1 setrgbcolor 0 0 6 6 rectfill showpage
`)
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatal(err)
	}
	pdf := output.Bytes()
	start := bytes.LastIndex(pdf, []byte("startxref\n"))
	if start < 0 {
		t.Fatal("missing startxref")
	}
	var xrefOffset int
	if _, err := fmt.Sscanf(string(pdf[start:]), "startxref\n%d", &xrefOffset); err != nil {
		t.Fatalf("parse startxref: %v", err)
	}
	if xrefOffset < 0 || xrefOffset >= len(pdf) || !bytes.HasPrefix(pdf[xrefOffset:], []byte("xref\n")) {
		t.Fatalf("startxref offset %d does not point to xref", xrefOffset)
	}
	lines := strings.Split(string(pdf[xrefOffset:]), "\n")
	if len(lines) < 4 || lines[0] != "xref" {
		t.Fatalf("malformed xref section: %q", lines[:min(len(lines), 4)])
	}
	var firstObject, objectCount int
	if _, err := fmt.Sscanf(lines[1], "%d %d", &firstObject, &objectCount); err != nil {
		t.Fatalf("parse xref subsection: %v", err)
	}
	if firstObject != 0 || objectCount < 7 {
		t.Fatalf("xref subsection = %d %d; want object zero and all page/resource objects", firstObject, objectCount)
	}
	if len(lines) < objectCount+2 {
		t.Fatalf("xref has %d entries; want %d", len(lines)-2, objectCount)
	}
	for objectNumber := 1; objectNumber < objectCount; objectNumber++ {
		var offset, generation int
		var status byte
		if _, err := fmt.Sscanf(lines[2+objectNumber], "%d %d %c", &offset, &generation, &status); err != nil {
			t.Fatalf("parse xref entry %d: %v", objectNumber, err)
		}
		if status != 'n' || generation != 0 {
			t.Fatalf("xref entry %d = offset %d generation %d status %q", objectNumber, offset, generation, status)
		}
		expected := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		if offset < 0 || offset >= len(pdf) || !bytes.HasPrefix(pdf[offset:], expected) {
			t.Fatalf("xref entry %d offset %d does not point to its object", objectNumber, offset)
		}
	}
}

func decodePDFSoftMaskSamples(t *testing.T, pdf []byte) []byte {
	t.Helper()
	const reference = "/SMask "
	index := bytes.Index(pdf, []byte(reference))
	if index < 0 {
		t.Fatal("PDF image has no soft-mask reference")
	}
	var objectNumber int
	if _, err := fmt.Sscanf(string(pdf[index:]), "/SMask %d 0 R", &objectNumber); err != nil || objectNumber <= 0 {
		t.Fatalf("parse PDF soft-mask reference: object=%d err=%v", objectNumber, err)
	}
	marker := []byte(fmt.Sprintf("%d 0 obj", objectNumber))
	objectAt := bytes.Index(pdf, marker)
	if objectAt < 0 {
		t.Fatalf("PDF soft-mask object %d is missing", objectNumber)
	}
	streamMarker := []byte("stream\n")
	streamRelative := bytes.Index(pdf[objectAt:], streamMarker)
	if streamRelative < 0 {
		t.Fatal("PDF soft-mask stream is missing")
	}
	streamAt := objectAt + streamRelative + len(streamMarker)
	dictionary := string(pdf[objectAt:streamAt])
	lengthAt := strings.Index(dictionary, "/Length ")
	if lengthAt < 0 {
		t.Fatal("PDF soft-mask stream has no length")
	}
	var compressedLength int
	if _, err := fmt.Sscanf(dictionary[lengthAt:], "/Length %d", &compressedLength); err != nil || compressedLength < 0 || streamAt+compressedLength > len(pdf) {
		t.Fatalf("invalid PDF soft-mask stream length %d: %v", compressedLength, err)
	}
	reader, err := zlib.NewReader(bytes.NewReader(pdf[streamAt:streamAt+compressedLength]))
	if err != nil {
		t.Fatalf("open PDF soft-mask stream: %v", err)
	}
	data, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil {
		t.Fatalf("decode PDF soft-mask samples: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("close PDF soft-mask stream: %v", closeErr)
	}
	return data
}
func decodePDFFlateImageStreams(t *testing.T, pdf []byte, colorSpace string) [][]byte {
	t.Helper()
	marker := []byte("/ColorSpace " + colorSpace)
	var decoded [][]byte
	for searchFrom := 0; ; {
		relative := bytes.Index(pdf[searchFrom:], marker)
		if relative < 0 {
			break
		}
		dictAt := searchFrom + relative
		streamMarker := []byte("stream\n")
		streamRelative := bytes.Index(pdf[dictAt:], streamMarker)
		if streamRelative < 0 {
			t.Fatalf("%s image object has no stream", colorSpace)
		}
		streamAt := dictAt + streamRelative + len(streamMarker)
		dictionary := string(pdf[dictAt:streamAt])
		lengthAt := strings.Index(dictionary, "/Length ")
		if lengthAt < 0 {
			t.Fatalf("%s image object has no /Length", colorSpace)
		}
		var compressedLength int
		if _, err := fmt.Sscanf(dictionary[lengthAt:], "/Length %d", &compressedLength); err != nil {
			t.Fatalf("parse %s image stream length: %v", colorSpace, err)
		}
		if compressedLength < 0 || streamAt+compressedLength > len(pdf) {
			t.Fatalf("%s image stream length %d exceeds PDF bounds", colorSpace, compressedLength)
		}
		reader, err := zlib.NewReader(bytes.NewReader(pdf[streamAt : streamAt+compressedLength]))
		if err != nil {
			t.Fatalf("open %s image FlateDecode stream: %v", colorSpace, err)
		}
		data, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("decode %s image stream: %v", colorSpace, readErr)
		}
		if closeErr != nil {
			t.Fatalf("close %s image stream: %v", colorSpace, closeErr)
		}
		decoded = append(decoded, data)
		searchFrom = streamAt + compressedLength
	}
	return decoded
}

func TestBuildRasterPagesPDFContentStreamLengthMatchesPayload(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	surface.Fill(color.RGBA{R: 255, A: 255})

	pdf, err := buildRasterPagesPDF([]*raster.Surface{surface}, 2, 1)
	if err != nil {
		t.Fatalf("build raster PDF: %v", err)
	}
	header := []byte("4 0 obj\n")
	objectStart := bytes.Index(pdf, header)
	if objectStart < 0 {
		t.Fatal("content stream object 4 is missing")
	}
	objectStart += len(header)
	streamMarker := []byte("\nstream\n")
	streamStart := bytes.Index(pdf[objectStart:], streamMarker)
	if streamStart < 0 {
		t.Fatal("content stream has no stream marker")
	}
	dictionary := string(pdf[objectStart : objectStart+streamStart])
	var declaredLength int
	if _, err := fmt.Sscanf(dictionary, "<< /Length %d >>", &declaredLength); err != nil {
		t.Fatalf("parse content stream length from %q: %v", dictionary, err)
	}
	payloadStart := objectStart + streamStart + len(streamMarker)
	endMarker := []byte("endstream\nendobj\n")
	endOffset := payloadStart + declaredLength
	if endOffset > len(pdf) || !bytes.HasPrefix(pdf[endOffset:], endMarker) {
		t.Fatal("content stream /Length does not lead to its endstream/object markers")
	}
	want := "q\n2.000000 0 0 1.000000 0 0 cm\n/Im1 Do\nQ\n"
	if got := string(pdf[payloadStart:endOffset]); got != want {
		t.Fatalf("content stream payload = %q; want %q", got, want)
	}
}

func TestBuildRasterPagesPDFPreservesAlphaWithSoftMasks(t *testing.T) {
	first, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	// image.RGBA stores premultiplied channels. Set the canonical 50%-alpha
	// red sample directly so the fixture is independent of color-model rounding.
	copy(first.RGBA().Pix[:4], []byte{128, 0, 0, 128})
	if got := color.NRGBAModel.Convert(first.RGBA().At(0, 0)).(color.NRGBA); got != (color.NRGBA{R: 255, A: 128}) {
		t.Fatalf("source alpha pixel = %+v; want full red at alpha 128", got)
	}
	second, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	second.Fill(color.RGBA{B: 255, A: 255})
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := color.NRGBAModel.Convert(second.RGBA().At(x, y)).(color.NRGBA).A; got != 255 {
				t.Fatalf("opaque fixture pixel (%d,%d) alpha = %d; want 255", x, y, got)
			}
		}
	}
	pdf, err := buildRasterPagesPDF([]*raster.Surface{first, second}, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(pdf), "/SMask "); got != 1 {
		t.Fatalf("soft masks = %d; want 1", got)
	}
	if got := strings.Count(string(pdf), "/ColorSpace /DeviceRGB"); got != 2 {
		t.Fatalf("color image objects = %d; want 2", got)
	}
	if got := strings.Count(string(pdf), "/ColorSpace /DeviceGray"); got != 1 {
		t.Fatalf("soft-mask image objects = %d; want 1", got)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("decoded RGB image streams = %d; want 2", len(rgbStreams))
	}
	if got, want := rgbStreams[0], []byte{255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}; !bytes.Equal(got, want) {
		t.Fatalf("first RGB image pixels = %v; want %v", got, want)
	}
	if got, want := rgbStreams[1], []byte{0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0, 255}; !bytes.Equal(got, want) {
		t.Fatalf("second RGB image pixels = %v; want %v", got, want)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 {
		t.Fatalf("decoded soft-mask streams = %d; want 1", len(maskStreams))
	}
	if got, want := maskStreams[0], []byte{128, 0, 0, 0}; !bytes.Equal(got, want) {
		t.Fatalf("decoded alpha mask = %v; want %v", got, want)
	}
}


func TestBuildRasterPagesPDFSharesIdenticalImageAndSoftMaskAcrossPages(t *testing.T) {
	first, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	copy(first.RGBA().Pix, []byte{128, 0, 0, 128, 0, 64, 0, 128})
	copy(second.RGBA().Pix, []byte{128, 0, 0, 128, 0, 64, 0, 128})

	pdf, err := buildRasterPagesPDF([]*raster.Surface{first, second}, 2, 1)
	if err != nil {
		t.Fatalf("build raster PDF with repeated pages: %v", err)
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 2 {
		t.Fatalf("image and soft-mask XObjects = %d; want 2 shared objects", got)
	}
	if got := strings.Count(string(pdf), "/SMask "); got != 1 {
		t.Fatalf("soft-mask references = %d; want one shared mask reference", got)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj", number)
		}
		return string(pdf[start : start+end])
	}
	imageReference := func(pageObject int, imageName string) int {
		t.Helper()
		body := objectBody(pageObject)
		prefix := "/" + imageName + " "
		at := strings.Index(body, prefix)
		if at < 0 {
			t.Fatalf("page object %d has no %s image resource: %s", pageObject, imageName, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[at:], "/"+imageName+" %d 0 R", &object); err != nil {
			t.Fatalf("parse page %d image reference %s: %v", pageObject, imageName, err)
		}
		return object
	}
	firstImage, secondImage := imageReference(3, "Im1"), imageReference(5, "Im2")
	if firstImage != secondImage {
		t.Fatalf("identical raster pages reference image objects %d and %d; want shared object", firstImage, secondImage)
	}
	imageBody := objectBody(firstImage)
	maskAt := strings.Index(imageBody, "/SMask ")
	if maskAt < 0 {
		t.Fatalf("shared image object has no soft mask: %s", imageBody)
	}
	var maskObject int
	if _, err := fmt.Sscanf(imageBody[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
		t.Fatalf("parse shared soft-mask reference: %v", err)
	}
	if !strings.Contains(objectBody(4), "/Im1 Do") || !strings.Contains(objectBody(6), "/Im2 Do") {
		t.Fatal("each page must retain its own content stream and local image resource name")
	}
	if got := len(decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")); got != 1 {
		t.Fatalf("decoded RGB image streams = %d; want one", got)
	}
	if got := len(decodePDFFlateImageStreams(t, pdf, "/DeviceGray")); got != 1 {
		t.Fatalf("decoded soft-mask streams = %d; want one", got)
	}
	if !strings.Contains(objectBody(maskObject), "/ColorSpace /DeviceGray") {
		t.Fatalf("shared soft-mask object %d is not DeviceGray", maskObject)
	}
}

func TestBuildRasterPagesPDFPreservesPageLocalImageReferences(t *testing.T) {
	transparent, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	copy(transparent.RGBA().Pix[:4], []byte{128, 0, 0, 128})

	opaque, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	opaque.Fill(color.RGBA{G: 255, A: 255})

	pdf, err := buildRasterPagesPDF([]*raster.Surface{transparent, opaque}, 1, 1)
	if err != nil {
		t.Fatalf("build raster PDF: %v", err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+end])
	}
	pageResources := func(pageObject int, imageName string) (imageObject, contentObject int) {
		t.Helper()
		page := objectBody(pageObject)
		resourcePattern := fmt.Sprintf("/XObject << /%s ", imageName)
		resourceAt := strings.Index(page, resourcePattern)
		if resourceAt < 0 {
			t.Fatalf("page %d has no %s resource: %s", pageObject, imageName, page)
		}
		if _, err := fmt.Sscanf(page[resourceAt:], "/XObject << /%s %d 0 R", &imageName, &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		contentAt := strings.Index(page, "/Contents ")
		if contentAt < 0 {
			t.Fatalf("page %d has no content reference: %s", pageObject, page)
		}
		if _, err := fmt.Sscanf(page[contentAt:], "/Contents %d 0 R", &contentObject); err != nil {
			t.Fatalf("parse page %d content reference: %v", pageObject, err)
		}
		return imageObject, contentObject
	}

	firstImage, firstContent := pageResources(3, "Im1")
	secondImage, secondContent := pageResources(5, "Im2")
	if firstImage < 3 || secondImage < 3 || firstContent < 3 || secondContent < 3 {
		t.Fatalf("page references contain invalid object numbers: image/content %d/%d and %d/%d", firstImage, firstContent, secondImage, secondContent)
	}
	if firstImage == secondImage {
		t.Fatalf("distinct raster pages unexpectedly share image object %d", firstImage)
	}
	if firstContent == secondContent || firstContent == firstImage || firstContent == secondImage ||
		secondContent == firstImage || secondContent == secondImage {
		t.Fatalf("page content and image objects are not independent: image/content %d/%d and %d/%d", firstImage, firstContent, secondImage, secondContent)
	}
	firstImageBody := objectBody(firstImage)
	maskAt := strings.Index(firstImageBody, "/SMask ")
	if !strings.Contains(firstImageBody, "/ColorSpace /DeviceRGB") || maskAt < 0 {
		t.Fatalf("first page image does not reference a soft mask: %s", firstImageBody)
	}
	var firstMask int
	if _, err := fmt.Sscanf(firstImageBody[maskAt:], "/SMask %d 0 R", &firstMask); err != nil {
		t.Fatalf("parse first page soft-mask reference: %v", err)
	}
	if !strings.Contains(objectBody(firstMask), "/ColorSpace /DeviceGray") {
		t.Fatalf("first page soft mask object %d is not DeviceGray: %s", firstMask, objectBody(firstMask))
	}
	if !strings.Contains(objectBody(secondImage), "/ColorSpace /DeviceRGB") ||
		strings.Contains(objectBody(secondImage), "/SMask ") {
		t.Fatalf("opaque second-page image has unexpected soft mask: %s", objectBody(secondImage))
	}
	if !strings.Contains(objectBody(firstContent), "/Im1 Do") ||
		!strings.Contains(objectBody(secondContent), "/Im2 Do") {
		t.Fatal("each page content stream must paint its own image resource")
	}

	startxrefAt := strings.LastIndex(string(pdf), "startxref\n")
	if startxrefAt < 0 {
		t.Fatal("PDF has no startxref marker")
	}
	var xrefOffset int
	if _, err := fmt.Sscanf(string(pdf[startxrefAt:]), "startxref\n%d", &xrefOffset); err != nil {
		t.Fatalf("parse startxref offset: %v", err)
	}
	if xrefOffset < 0 || xrefOffset >= len(pdf) || !bytes.HasPrefix(pdf[xrefOffset:], []byte("xref\n")) {
		t.Fatalf("startxref offset %d does not point to xref table", xrefOffset)
	}
	xrefLines := strings.Split(string(pdf[xrefOffset:]), "\n")
	if len(xrefLines) < 12 || xrefLines[0] != "xref" || xrefLines[1] != "0 10" {
		t.Fatalf("unexpected raster PDF xref header: first=%q second=%q", xrefLines[0], xrefLines[1])
	}
	for number := 1; number <= 9; number++ {
		var offset, generation int
		if _, err := fmt.Sscanf(xrefLines[number+2], "%d %d n", &offset, &generation); err != nil {
			t.Fatalf("parse xref entry for object %d: %v", number, err)
		}
		if generation != 0 || offset < 0 || offset > len(pdf)-len(fmt.Sprintf("%d 0 obj\n", number)) {
			t.Fatalf("invalid xref entry for object %d: offset=%d generation=%d", number, offset, generation)
		}
		wantHeader := []byte(fmt.Sprintf("%d 0 obj\n", number))
		if !bytes.Equal(pdf[offset:offset+len(wantHeader)], wantHeader) {
			t.Fatalf("xref entry for object %d points to %q, want %q", number, pdf[offset:offset+len(wantHeader)], wantHeader)
		}
	}
}

func TestBuildVectorPagesPDFPreservesImageRGBAndSoftMaskPerPage(t *testing.T) {
	makePage := func(samples []byte) pdfVectorPage {
		t.Helper()
		pixels := image.NewRGBA(image.Rect(0, 0, 2, 1))
		// These are premultiplied RGBA bytes: a half-alpha primary color
		// followed by an opaque secondary color.
		copy(pixels.Pix, samples)
		operation := graphics.ImageOperation{
			Pixels: pixels,
			Matrix: graphics.Matrix{A: 1, D: 1},
		}
		content, fonts, images, err := pdfContentOrderedWithImages(
			[]paintEvent{{sequence: 1, image: &operation}},
			2, 1, 2, 1,
		)
		if err != nil {
			t.Fatalf("encode vector image samples: %v", err)
		}
		return pdfVectorPage{content: content, fonts: fonts, images: images}
	}

	pages := []pdfVectorPage{
		makePage([]byte{128, 0, 0, 128, 0, 255, 0, 255}),
		makePage([]byte{0, 0, 64, 64, 255, 255, 0, 255}),
	}
	pdf, err := buildVectorPagesPDF(pages, 2, 1)
	if err != nil {
		t.Fatalf("build vector PDF with transparent images: %v", err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+end])
	}
	pageImageAndMask := func(pageObject int) (int, int) {
		t.Helper()
		page := objectBody(pageObject)
		resourceAt := strings.Index(page, "/XObject << /Im1 ")
		if resourceAt < 0 {
			t.Fatalf("page %d has no Im1 XObject resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[resourceAt:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image object: %v", pageObject, err)
		}
		image := objectBody(imageObject)
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no soft mask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d soft mask: %v", imageObject, err)
		}
		if !strings.Contains(image, "/Subtype /Image /Width 2 /Height 1 /ColorSpace /DeviceRGB") {
			t.Fatalf("image object %d has invalid RGB image dictionary: %s", imageObject, image)
		}
		mask := objectBody(maskObject)
		if !strings.Contains(mask, "/Subtype /Image /Width 2 /Height 1 /ColorSpace /DeviceGray") {
			t.Fatalf("soft-mask object %d has invalid grayscale dictionary: %s", maskObject, mask)
		}
		return imageObject, maskObject
	}

	firstImage, firstMask := pageImageAndMask(3)
	secondImage, secondMask := pageImageAndMask(5)
	if firstImage == secondImage || firstMask == secondMask {
		t.Fatalf("page image resources are shared: images %d/%d, masks %d/%d", firstImage, secondImage, firstMask, secondMask)
	}
	if !strings.Contains(objectBody(4), "/Im1 Do") || !strings.Contains(objectBody(6), "/Im1 Do") {
		t.Fatal("both page content streams must paint their own image XObject")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("decoded RGB image streams = %d; want 2", len(rgbStreams))
	}
	if got, want := rgbStreams[0], []byte{255, 0, 0, 0, 255, 0}; !bytes.Equal(got, want) {
		t.Fatalf("first page RGB samples = %v; want %v", got, want)
	}
	if got, want := rgbStreams[1], []byte{0, 0, 255, 255, 255, 0}; !bytes.Equal(got, want) {
		t.Fatalf("second page RGB samples = %v; want %v", got, want)
	}
	alphaStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(alphaStreams) != 2 {
		t.Fatalf("decoded soft-mask streams = %d; want 2", len(alphaStreams))
	}
	wantAlphaStreams := [][]byte{
		{128, 255},
		{64, 255},
	}
	for page, got := range alphaStreams {
		if want := wantAlphaStreams[page]; !bytes.Equal(got, want) {
			t.Fatalf("page %d alpha samples = %v; want %v", page+1, got, want)
		}
	}
}

func TestRenderPDFPreservesNativeCubicCommands(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 20\nnewpath 1 1 moveto 2 8 8 8 9 1 curveto stroke\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil { t.Fatal(err) }
	if !strings.Contains(output.String(), " c\n") { t.Fatalf("PDF did not preserve cubic command: %s", output.String()) }
	if strings.Contains(output.String(), " l\n") { t.Fatalf("PDF flattened native cubic into lines: %s", output.String()) }
}

func TestRenderPDFRejectsNilWriter(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	if _, err := RenderPDF(source, nil, Options{}); err == nil { t.Fatal("nil PDF writer accepted") }
}
func TestBuildPDFXrefOffsetsPointToObjects(t *testing.T) {
	pdf := buildPDF([]byte("0 0 m\nf\n"), 10, 20)
	for objectNumber := 1; objectNumber <= 4; objectNumber++ {
		marker := []byte(fmt.Sprintf("%d 0 obj", objectNumber))
		if !bytes.Contains(pdf, marker) { t.Fatalf("missing object %d", objectNumber) }
	}
	start := bytes.LastIndex(pdf, []byte("startxref\n"))
	if start < 0 { t.Fatal("missing startxref") }
	var offset int
	if _, err := fmt.Sscanf(string(pdf[start:]), "startxref\n%d", &offset); err != nil { t.Fatal(err) }
	if offset < 0 || offset >= len(pdf) || !bytes.HasPrefix(pdf[offset:], []byte("xref\n")) { t.Fatalf("startxref offset %d does not point to xref", offset) }
}

func TestPDFFormatMatrixNumberCanonicalizesZero(t *testing.T) {
	for _, value := range []float64{0, math.Copysign(0, -1)} {
		if got := pdfFormatMatrixNumber(value); got != "0" {
			t.Errorf("pdfFormatMatrixNumber(%v) = %q; want canonical zero", value, got)
		}
	}
	if got := pdfFormatMatrixNumber(0.5); got != "0.500000" {
		t.Errorf("pdfFormatMatrixNumber(0.5) = %q; want 0.500000", got)
	}
}

func TestRenderPDFTransformsStrokeWidthWithNonUniformPageScale(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 10 20 30 40
2 setlinewidth 0 0 1 setrgbcolor newpath 12 30 moveto 28 30 lineto stroke
`)
	var output bytes.Buffer
	_, err := RenderPDF(source, &output, Options{Width: 40, Height: 10})
	if err != nil { t.Fatal(err) }
	pdf := output.String()
	for _, fragment := range []string{
		"0.500000 0 0 -2.000000 0 20.000000 cm",
		"2.000000 0 0 -0.500000 -20.000000 20.000000 cm",
		"2.000000 w",
		"12.000000 30.000000 m",
		"28.000000 30.000000 l",
	} {
		if !strings.Contains(pdf, fragment) { t.Errorf("PDF missing %q", fragment) }
	}
}

type shortWriteWriter struct{}

func (shortWriteWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	return len(data) / 2, nil
}

type failingWriter struct {
	err error
}

func (writer failingWriter) Write([]byte) (int, error) {
	return 0, writer.err
}

func TestRenderBackendsPropagateWriterErrors(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	writeErr := errors.New("destination unavailable")
	tests := []struct {
		name string
		run  func(io.Writer) error
	}{
		{name: "PNG", run: func(writer io.Writer) error {
			_, err := RenderPNG(source, writer, Options{})
			return err
		}},
		{name: "JPEG", run: func(writer io.Writer) error {
			_, err := RenderJPEG(source, writer, 80, color.White, Options{})
			return err
		}},
		{name: "SVG", run: func(writer io.Writer) error {
			_, err := RenderSVG(source, writer, Options{})
			return err
		}},
		{name: "PDF", run: func(writer io.Writer) error {
			_, err := RenderPDF(source, writer, Options{})
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(failingWriter{err: writeErr}); !errors.Is(err, writeErr) {
				t.Fatalf("render error = %v; want wrapped writer error %v", err, writeErr)
			}
		})
	}
}

func TestRenderRasterBackendsReportShortWrites(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	if _, err := RenderPNG(source, shortWriteWriter{}, Options{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("RenderPNG short-write error = %v; want io.ErrShortWrite", err)
	}
	if _, err := RenderJPEG(source, shortWriteWriter{}, 80, color.White, Options{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("RenderJPEG short-write error = %v; want io.ErrShortWrite", err)
	}
}

func TestRenderSVGReportsShortWrites(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	_, err := RenderSVG(source, shortWriteWriter{}, Options{})
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short-write error = %v; want io.ErrShortWrite", err)
	}
}

func TestRenderPDFReportsShortWrites(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	_, err := RenderPDF(source, shortWriteWriter{}, Options{})
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short-write error = %v; want io.ErrShortWrite", err)
	}
}

func TestRenderVectorBackendsAcceptBezierCurves(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 32 32\nnewpath 2 20 moveto 2 2 20 2 20 20 curveto stroke\n")
	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil { t.Fatalf("RenderSVG(curveto): %v", err) }
	if !strings.Contains(svg.String(), " C ") { t.Fatalf("SVG curve was not preserved as a native cubic path command: %s", svg.String()) }
	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil { t.Fatalf("RenderPDF(curveto): %v", err) }
	if !strings.Contains(pdf.String(), " c\n") { t.Fatalf("PDF curve was not preserved as a native cubic path command: %s", pdf.String()) }
}

func TestRenderEvenOddFillAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
newpath
1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath
3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath
1 0 0 setrgbcolor eofill
`)
	surface, _, err := Render(source, Options{})
	if err != nil { t.Fatalf("Render(eofill): %v", err) }
	if got := surface.RGBA().RGBAAt(2, 9); got != (color.RGBA{R: 255, A: 255}) { t.Fatalf("raster ring pixel = %+v; want opaque red", got) }
	if got := surface.RGBA().RGBAAt(6, 6); got.A != 0 { t.Fatalf("raster hole pixel = %+v; want transparent", got) }

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil { t.Fatalf("RenderSVG(eofill): %v", err) }
	if !strings.Contains(svg.String(), `fill-rule="evenodd"`) { t.Fatalf("SVG did not preserve even-odd fill rule: %s", svg.String()) }

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil { t.Fatalf("RenderPDF(eofill): %v", err) }
	operators, err := pdfContentOperators(pdf.String())
	if err != nil { t.Fatalf("read PDF content operators: %v", err) }
	if !containsString(operators, "f*") { t.Fatalf("PDF did not emit even-odd fill operator: %s", pdf.String()) }
	if containsString(operators, "f") { t.Fatalf("PDF unexpectedly emitted nonzero fill operator: %v", operators) }
}

func TestVectorBackendsPreserveStrokeLineCap(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 12 10\n4 setlinewidth 2 setlinecap newpath 3 5 moveto 8 5 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{}); err!=nil { t.Fatal(err) }
	if !strings.Contains(svg.String(),`stroke-linecap="square"`) { t.Fatalf("SVG omitted square line cap: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{}); err!=nil { t.Fatal(err) }
	operators,err:=pdfContentOperators(pdf.String()); if err!=nil { t.Fatal(err) }
	if !containsOperatorSequence(operators,"2","J") { t.Fatalf("PDF omitted square line cap operator: %v",operators) }
}


func TestVectorBackendsPreserveStrokeLineJoin(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 16 12\n4 setlinewidth 2 setlinejoin newpath 3 8 moveto 8 3 lineto 13 8 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(svg.String(),`stroke-linejoin="bevel"`){t.Fatalf("SVG omitted bevel line join: %s",svg.String())}
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	operators,err:=pdfContentOperators(pdf.String());if err!=nil{t.Fatal(err)}
	if !containsOperatorSequence(operators,"2","j"){t.Fatalf("PDF omitted bevel line join operator: %v",operators)}
}

func TestVectorBackendsPreserveMiterLimitUnderAffineCTMs(t *testing.T) {
	transforms := []struct {
		name   string
		matrix string
	}{
		{name: "identity", matrix: ""},
		{name: "reflected", matrix: "[-1 0 0 1 20 0] concat"},
		{name: "sheared", matrix: "[1 0.5 0.25 1 1 0] concat"},
	}
	limits := []struct {
		name    string
		command string
		want    string
	}{
		{name: "default", want: "10.000000"},
		// The fixture's symmetric V has a miter ratio below 2 but above 1.2.
		// Exercise both sides of the bevel fallback threshold, not only metadata
		// values larger than the default.
		{name: "bevel_fallback", command: "1.2 setmiterlimit", want: "1.200000"},
		{name: "permitted_miter", command: "2 setmiterlimit", want: "2.000000"},
	}

	for _, transform := range transforms {
		for _, limit := range limits {
			t.Run(transform.name+"/"+limit.name, func(t *testing.T) {
				source := []byte(fmt.Sprintf(
					"%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 20 20\n%s\n4 setlinewidth 0 setlinejoin %s\nnewpath 3 3 moveto 8 11 lineto 13 3 lineto stroke\n",
					transform.matrix, limit.command,
				))

				var svg bytes.Buffer
				if _, err := RenderSVG(source, &svg, Options{}); err != nil {
					t.Fatalf("RenderSVG: %v", err)
				}
				expectedSVG := fmt.Sprintf("stroke-miterlimit=\"%s\"", limit.want)
				if !strings.Contains(svg.String(), expectedSVG) {
					t.Fatalf("SVG omitted miter limit %s under %s CTM: %s", limit.want, transform.name, svg.String())
				}

				var pdf bytes.Buffer
				if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
					t.Fatalf("RenderPDF: %v", err)
				}
				operators, err := pdfContentOperators(pdf.String())
				if err != nil {
					t.Fatalf("PDF content operators: %v", err)
				}
				if !containsOperatorSequence(operators, limit.want, "M") {
					t.Fatalf("PDF omitted miter limit %s under %s CTM: %v", limit.want, transform.name, operators)
				}
			})
		}
	}
}

func TestVectorBackendsPreserveStrokeDash(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 12\n4 setlinewidth [3 2] 1 setdash newpath 2 6 moveto 18 6 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(svg.String(),`stroke-dasharray=`) || !strings.Contains(svg.String(),`M 2.000000000 6.000000000 L 4.000000000 6.000000000 M 6.000000000 6.000000000 L 9.000000000 6.000000000`) { t.Fatalf("SVG did not preserve explicit dash runs: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(pdf.String(),`[3.000000 2.000000] 1.000000 d`) || !strings.Contains(pdf.String(),"2.000000 6.000000 m\n4.000000 6.000000 l\n6.000000 6.000000 m\n9.000000 6.000000 l") { t.Fatalf("PDF did not preserve explicit dash runs: %s",pdf.String()) }
}

func TestVectorDashRunsRespectNonUniformCTM(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 24 10\n2 1 scale [2 2] 0 setdash newpath 1 4 moveto 11 4 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(svg.String(),`d="M 1.000000000 4.000000000 L 3.000000000 4.000000000 M 5.000000000 4.000000000 L 7.000000000 4.000000000 M 9.000000000 4.000000000 L 11.000000000 4.000000000"`) || !strings.Contains(svg.String(),`transform="matrix(2.000000000 0.000000000 0.000000000 -1.000000000 0.000000000 10.000000000)"`) { t.Fatalf("SVG dash runs did not preserve nonuniform CTM geometry: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(pdf.String(),"2.000000 0 0 -1.000000 0 10.000000 cm") ||
		!strings.Contains(pdf.String(),"1.000000 4.000000 m\n3.000000 4.000000 l\n5.000000 4.000000 m\n7.000000 4.000000 l\n9.000000 4.000000 m\n11.000000 4.000000 l") {
		t.Fatalf("PDF dash runs did not preserve local geometry and affine CTM: %s",pdf.String())
	}
}

func TestVectorDashRunsPreserveBezierCommands(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 32 24\n2 setlinewidth [5 3] 0 setdash newpath 2 18 moveto 2 0 28 0 28 18 curveto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(svg.String()," C "){t.Fatalf("SVG dashed curve was flattened to line segments: %s",svg.String())}
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(pdf.String()," c\n"){t.Fatalf("PDF dashed curve was flattened to line segments: %s",pdf.String())}
}

func TestVectorDashRunsPreserveOddPatternAndNegativePhaseAcrossCurves(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 32 24\n2 setlinewidth [5 3 2] -1.5 setdash newpath 2 18 moveto 2 0 28 0 28 18 curveto 2 12 moveto 2 6 28 6 28 12 curveto stroke\n")

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG with odd dash pattern and negative phase: %v", err)
	}
	svgSource := svg.String()
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG emitted a native dash array instead of explicit user-space runs: %s", svgSource)
	}
	svgCurves := strings.Count(svgSource, " C ")
	if svgCurves < 2 {
		t.Fatalf("SVG retained only %d cubic dash runs; want multiple runs across both subpaths: %s", svgCurves, svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF with odd dash pattern and negative phase: %v", err)
	}
	pdfSource := pdf.String()
	pdfCurves := strings.Count(pdfSource, " c\n")
	if pdfCurves < 2 {
		t.Fatalf("PDF retained only %d cubic dash runs; want multiple runs across both subpaths: %s", pdfCurves, pdfSource)
	}
	if pdfCurves != svgCurves {
		t.Fatalf("SVG/PDF cubic dash-run counts differ: SVG=%d PDF=%d", svgCurves, pdfCurves)
	}
	if strings.Contains(pdfSource, "[5.000000 3.000000 2.000000] -1.500000 d") {
		t.Fatalf("PDF emitted an unexpanded native dash operator: %s", pdfSource)
	}
}


func TestRenderSVGSerializesTextInPaintOrder(t *testing.T) {
    source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\nnewpath 0 0 moveto 5 0 lineto stroke\n/Helvetica findfont 12 scalefont setfont 10 20 moveto (A&<) show\nnewpath 0 10 moveto 5 10 lineto stroke\n%%EOF\n")
    var output bytes.Buffer
    if _, err := RenderSVG(source, &output, Options{}); err != nil { t.Fatal(err) }
    svg := output.String()
    firstPath := strings.Index(svg, "<path")
    textA := strings.Index(svg, ">A</text>")
    textAmp := strings.Index(svg, ">&amp;</text>")
    textLess := strings.Index(svg, ">&lt;</text>")
    secondPath := strings.LastIndex(svg, "<path")
    if firstPath < 0 || textA <= firstPath || textAmp <= textA || textLess <= textAmp || secondPath <= textLess {
        t.Fatalf("SVG paint order or per-glyph XML escaping is incorrect: %s", svg)
    }
    for _, expected := range []string{`font-family="Helvetica"`, `font-size="1000"`, `fill="#000000"`, `matrix(0.012000000 0.000000000 -0.000000000 0.012000000 10.000000000 80.000000000)`} {
        if !strings.Contains(svg, expected) { t.Errorf("SVG text output missing %q: %s", expected, svg) }
    }
}


func TestRenderPDFSerializesNativeTextWithBaseFontAndPaintOrder(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\nnewpath 0 0 moveto 5 0 lineto stroke\n/Helvetica findfont 12 scalefont setfont 10 20 moveto (A<&) show\nnewpath 0 10 moveto 5 10 lineto stroke\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil { t.Fatal(err) }
	pdf := output.String()
	firstPath := strings.Index(pdf, " m\n")
	textIndex := strings.Index(pdf, "BT\n/F1 1000 Tf")
	secondPath := strings.LastIndex(pdf, " m\n")
	if firstPath < 0 || textIndex <= firstPath || secondPath <= textIndex { t.Fatalf("PDF path/text paint order is incorrect: %s", pdf) }
	for _, fragment := range []string{"/Font << /F1 5 0 R >>", "/Subtype /Type1 /BaseFont /Helvetica /Encoding /StandardEncoding", "BT\n/F1 1000 Tf", "<413c26> Tj", "10.000000 80.000000 Tm"} {
		if !strings.Contains(strings.ToLower(pdf), strings.ToLower(fragment)) { t.Errorf("PDF missing %q (hex text comparison is case-insensitive): %s", fragment, pdf) }
	}
}

func TestPDFBaseFontMappingAndInvalidText(t *testing.T) {
	for _, name := range []string{"Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique", "Helvetica", "Helvetica-Bold", "Helvetica-Oblique", "Helvetica-BoldOblique", "Times-Roman", "Times-Bold", "Times-Italic", "Times-BoldItalic"} {
		if got, ok := pdfBaseFont(name); !ok || got != name { t.Errorf("pdfBaseFont(%q) = %q, %v", name, got, ok) }
	}
	if _, ok := pdfBaseFont("UnknownFont"); ok { t.Fatal("unknown font unexpectedly mapped to a PDF base font") }
	if _, _, err := pdfContentOrdered([]paintEvent{{text: &graphics.TextOperation{FontName: "UnknownFont"}}}, 10, 10, 10, 10); err == nil { t.Fatal("unsupported PDF font was accepted") }
	if _, _, err := pdfContentOrdered([]paintEvent{{text: &graphics.TextOperation{FontName: "Helvetica", Origin: graphics.Point{X: math.NaN()}}}}, 10, 10, 10, 10); err == nil { t.Fatal("non-finite text origin was accepted") }
}


func TestRenderPNGAndJPEGIncludeShownTextPixels(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 40 30\n/Helvetica findfont 12 scalefont setfont\n1 0 0 setrgbcolor 4 18 moveto (A) show\n%%EOF\n")
	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG: %v", err) }
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	pngPixels := 0
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			_, _, _, alpha := pngImage.At(x,y).RGBA()
			if alpha != 0 { pngPixels++ }
		}
	}
	if pngPixels == 0 { t.Fatal("PNG contains no rendered text pixels") }

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG: %v", err) }
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil { t.Fatalf("decode JPEG: %v", err) }
	jpegPixels := 0
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			r, g, b, _ := jpegImage.At(x,y).RGBA()
			if r < 0xf000 || g < 0xf000 || b < 0xf000 { jpegPixels++ }
		}
	}
	if jpegPixels == 0 { t.Fatal("JPEG contains no rendered text pixels") }
}


func TestRenderEPSGrayscaleImageToPNGAndSVG(t *testing.T){
 source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 2 2\nnewpath 3 3 moveto 4 3 lineto stroke\n2 2 8 [1 0 0 -1 0 2] <ff000080> image\nnewpath 3 4 moveto 4 4 lineto stroke\n%%EOF\n")
 var pngOutput bytes.Buffer;if _,err:=RenderPNG(source,&pngOutput,Options{});err!=nil{t.Fatalf("RenderPNG: %v",err)}
 decoded,err:=png.Decode(bytes.NewReader(pngOutput.Bytes()));if err!=nil{t.Fatal(err)}
 if got:=color.RGBAModel.Convert(decoded.At(0,0)).(color.RGBA);got.R!=255||got.A!=255{t.Fatalf("top-left=%+v",got)}
 if got:=color.RGBAModel.Convert(decoded.At(1,0)).(color.RGBA);got.R!=0||got.A!=255{t.Fatalf("top-right=%+v",got)}
 if got:=color.RGBAModel.Convert(decoded.At(0,1)).(color.RGBA);got.R!=0||got.A!=255{t.Fatalf("bottom-left=%+v",got)}
 if got:=color.RGBAModel.Convert(decoded.At(1,1)).(color.RGBA);got.R!=128||got.A!=255{t.Fatalf("bottom-right=%+v",got)}
 var jpegOutput bytes.Buffer
 if _,err:=RenderJPEG(source,&jpegOutput,90,color.White,Options{});err!=nil{t.Fatalf("RenderJPEG: %v",err)}
 if decodedJPEG,err:=jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()));err!=nil||decodedJPEG.Bounds().Dx()!=2||decodedJPEG.Bounds().Dy()!=2{t.Fatalf("JPEG image decode: bounds=%v err=%v",func() image.Rectangle {if decodedJPEG==nil{return image.Rectangle{}};return decodedJPEG.Bounds()}(),err)}
 var svgOutput,pdfOutput bytes.Buffer
 if _,err:=RenderSVG(source,&svgOutput,Options{});err!=nil{t.Fatalf("RenderSVG: %v",err)}
 var svgDocument svgTestImageDocument
 if err:=xml.Unmarshal(svgOutput.Bytes(),&svgDocument);err!=nil{t.Fatalf("SVG XML is invalid: %v",err)}
 if len(svgDocument.Images)!=1{t.Fatalf("SVG image count=%d; want 1: %s",len(svgDocument.Images),svgOutput.String())}
 imageElement:=svgDocument.Images[0]
 if imageElement.Width!=2||imageElement.Height!=2||imageElement.Transform==""{t.Fatalf("SVG image geometry=%+v",imageElement)}
 const dataPrefix="data:image/png;base64,"
 if !strings.HasPrefix(imageElement.Href,dataPrefix){t.Fatalf("SVG image href=%q; want embedded PNG data URI",imageElement.Href)}
 imageBytes,err:=base64.StdEncoding.DecodeString(strings.TrimPrefix(imageElement.Href,dataPrefix));if err!=nil{t.Fatalf("decode SVG image data: %v",err)}
 embedded,err:=png.Decode(bytes.NewReader(imageBytes));if err!=nil{t.Fatalf("decode embedded SVG PNG: %v",err)}
 // The embedded PNG retains decoded image samples. Its affine matrix
 // controls placement and does not rewrite the resource's pixel rows.
 if got:=color.RGBAModel.Convert(embedded.At(0,0)).(color.RGBA);got.R!=255||got.A!=255{t.Fatalf("embedded SVG top-left source pixel=%+v; want white",got)}
 if got:=color.RGBAModel.Convert(embedded.At(0,1)).(color.RGBA);got.R!=0||got.A!=255{t.Fatalf("embedded SVG bottom-left source pixel=%+v; want black",got)}
 if got:=color.RGBAModel.Convert(embedded.At(1,1)).(color.RGBA);got.R!=128||got.A!=255{t.Fatalf("embedded SVG bottom-right source pixel=%+v; want gray 128",got)}
 if _,err:=RenderPDF(source,&pdfOutput,Options{});err!=nil{t.Fatalf("RenderPDF: %v",err)}
 pdfBytes:=pdfOutput.Bytes()
 for _,fragment:=range []string{"/XObject << /Im1 ","/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode"} {
  if !bytes.Contains(pdfBytes,[]byte(fragment)){t.Fatalf("PDF missing %q: %s",fragment,pdfBytes)}
 }
 imageMarker:=bytes.Index(pdfBytes,[]byte("/Subtype /Image"))
 if imageMarker<0{t.Fatalf("PDF image object missing: %s",pdfBytes)}
 // Resolve the /Im1 resource reference instead of assuming an indirect
 // object number. ExtGState, font, and image resources share the same
 // document-wide object-number allocator.
 const imageReference="/XObject << /Im1 "
 referenceStart:=bytes.Index(pdfBytes,[]byte(imageReference))
 if referenceStart<0{t.Fatalf("PDF image resource reference missing: %s",pdfBytes)}
 var referencedImageObject int
 if _,err:=fmt.Sscanf(string(pdfBytes[referenceStart+len(imageReference):]),"%d 0 R",&referencedImageObject);err!=nil||referencedImageObject<=0{t.Fatalf("invalid PDF image resource reference: %v",err)}
 objectHeader:=[]byte(fmt.Sprintf("\n%d 0 obj\n",referencedImageObject))
 if !bytes.Contains(pdfBytes,objectHeader){t.Fatalf("PDF /Im1 references missing object %d",referencedImageObject)}
 imageObjectHeader:=bytes.LastIndex(pdfBytes[:imageMarker],objectHeader)
 if imageObjectHeader<0{t.Fatalf("PDF /Im1 object %d is not the image object",referencedImageObject)}

 streamMarker:=bytes.Index(pdfBytes[imageMarker:],[]byte("stream\n"))
 if streamMarker<0{t.Fatalf("PDF image stream missing: %s",pdfBytes)}
 streamStart:=imageMarker+streamMarker+len("stream\n")
 streamEndRelative:=bytes.Index(pdfBytes[streamStart:],[]byte("\nendstream"))
 if streamEndRelative<0{t.Fatalf("PDF image stream terminator missing")}
 reader,err:=zlib.NewReader(bytes.NewReader(pdfBytes[streamStart:streamStart+streamEndRelative]));if err!=nil{t.Fatalf("open PDF image zlib stream: %v",err)}
 decodedGray,err:=io.ReadAll(reader);closeErr:=reader.Close();if err!=nil{t.Fatalf("decode PDF image stream: %v",err)};if closeErr!=nil{t.Fatalf("close PDF image stream: %v",closeErr)}
 wantGray:=[]byte{255,0,0,128}
 if !bytes.Equal(decodedGray,wantGray){t.Fatalf("PDF grayscale image samples=%v; want %v",decodedGray,wantGray)}
 firstPath:=bytes.Index(pdfBytes,[]byte(" m\n"))
 imagePaint:=bytes.Index(pdfBytes,[]byte("/Im1 Do"))
 lastPath:=bytes.LastIndex(pdfBytes,[]byte(" m\n"))
 if firstPath<0||imagePaint<=firstPath||lastPath<=imagePaint{t.Fatalf("PDF image/vector paint order is wrong: %s",pdfBytes)}
}


func TestRenderEPSDifferentImageResourcesAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 1 1
%%Page: 1 1
1 1 8 [1 0 0 -1 0 1] <80> image
showpage
%%Page: 2 2
1 1 8 [1 0 0 -1 0 1] <40> image
showpage
%%EOF
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	const prefix = "data:image/png;base64,"
	wantSamples := []uint8{128, 64}
	for pageIndex, page := range svgPages {
		var document svgTestImageDocument
		if err := xml.Unmarshal(page, &document); err != nil {
			t.Fatalf("parse SVG page %d: %v", pageIndex+1, err)
		}
		if len(document.Images) != 1 || !strings.HasPrefix(document.Images[0].Href, prefix) {
			t.Fatalf("SVG page %d image resources = %+v; want one embedded PNG: %s",
				pageIndex+1, document.Images, page)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
		if err != nil {
			t.Fatalf("decode SVG page %d image: %v", pageIndex+1, err)
		}
		embedded, err := png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG page %d PNG: %v", pageIndex+1, err)
		}
		if got := color.GrayModel.Convert(embedded.At(0, 0)).(color.Gray).Y; got != wantSamples[pageIndex] {
			t.Errorf("SVG page %d image sample = %d; want %d", pageIndex+1, got, wantSamples[pageIndex])
		}
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	if got := strings.Count(pdf, "/Subtype /Image"); got != 2 {
		t.Fatalf("PDF image XObject count = %d; want separate resources for different samples", got)
	}
	// XObject resource names are page-local. Both pages legitimately call
	// their sole image /Im1 even though the referenced image objects differ.
	if got := strings.Count(pdf, "/Im1 Do"); got != 2 {
		t.Fatalf("PDF /Im1 paint command count = %d; want one placement on each page", got)
	}
	if strings.Contains(pdf, "/Im2 Do") {
		t.Fatalf("PDF unexpectedly uses a document-global /Im2 resource name: %s", pdf)
	}
	readObjectBody := func(objectNumber int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		start := bytes.Index(pdfOutput.Bytes(), header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", objectNumber)
		}
		start += len(header)
		end := bytes.Index(pdfOutput.Bytes()[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj", objectNumber)
		}
		return pdf[start : start+end]
	}
	readImageReference := func(pageObject int) int {
		t.Helper()
		body := readObjectBody(pageObject)
		reference := strings.Index(body, "/Im1 ")
		if reference < 0 {
			t.Fatalf("PDF page object %d has no page-local /Im1 resource: %s", pageObject, body)
		}
		var imageObject int
		if _, err := fmt.Sscanf(body[reference:], "/Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse PDF page %d /Im1 reference: %v", pageObject, err)
		}
		return imageObject
	}
	firstImageObject := readImageReference(3)
	secondImageObject := readImageReference(5)
	if firstImageObject == secondImageObject {
		t.Fatalf("different image samples on separate pages share image object %d", firstImageObject)
	}
	for _, contentObject := range []int{4, 6} {
		if got := strings.Count(readObjectBody(contentObject), "/Im1 Do"); got != 1 {
			t.Fatalf("PDF content object %d /Im1 paint count = %d; want 1", contentObject, got)
		}
	}
	grayStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(grayStreams) != 2 || !bytes.Equal(grayStreams[0], []byte{128}) || !bytes.Equal(grayStreams[1], []byte{64}) {
		t.Fatalf("PDF grayscale image samples = %v; want separate [128] and [64] streams", grayStreams)
	}
}

func TestRenderEPSIdenticalImageResourcesAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 1 1
%%Page: 1 1
1 1 8 [1 0 0 -1 0 1] <80> image
showpage
%%Page: 2 2
1 1 8 [1 0 0 -1 0 1] <80> image
showpage
%%EOF
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	const prefix = "data:image/png;base64,"
	for pageIndex, page := range svgPages {
		var document svgTestImageDocument
		if err := xml.Unmarshal(page, &document); err != nil {
			t.Fatalf("parse SVG page %d: %v", pageIndex+1, err)
		}
		if len(document.Images) != 1 || !strings.HasPrefix(document.Images[0].Href, prefix) {
			t.Fatalf("SVG page %d image resources = %+v; want one embedded PNG: %s",
				pageIndex+1, document.Images, page)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
		if err != nil {
			t.Fatalf("decode SVG page %d image: %v", pageIndex+1, err)
		}
		embedded, err := png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG page %d PNG: %v", pageIndex+1, err)
		}
		if got := color.GrayModel.Convert(embedded.At(0, 0)).(color.Gray).Y; got != 128 {
			t.Errorf("SVG page %d image sample = %d; want 128", pageIndex+1, got)
		}
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	if got := strings.Count(pdf, "/Subtype /Image"); got != 1 {
		t.Fatalf("PDF image XObject count = %d; want one shared resource for identical page samples", got)
	}
	if got := strings.Count(pdf, "/Im1 Do"); got != 2 {
		t.Fatalf("PDF image paint count = %d; want one placement on each page", got)
	}
	readImageReference := func(objectNumber int) int {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		start := bytes.Index(pdfOutput.Bytes(), header)
		if start < 0 {
			t.Fatalf("PDF page object %d is missing", objectNumber)
		}
		start += len(header)
		end := bytes.Index(pdfOutput.Bytes()[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF page object %d has no endobj", objectNumber)
		}
		body := pdf[start : start+end]
		reference := strings.Index(body, "/Im1 ")
		if reference < 0 {
			t.Fatalf("PDF page object %d has no /Im1 resource: %s", objectNumber, body)
		}
		var imageObject int
		if _, err := fmt.Sscanf(string(body[reference:]), "/Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse PDF page %d image reference: %v", objectNumber, err)
		}
		return imageObject
	}
	firstImageObject := readImageReference(3)
	secondImageObject := readImageReference(5)
	if firstImageObject != secondImageObject {
		t.Fatalf("identical image on separate pages references objects %d and %d; want shared object",
			firstImageObject, secondImageObject)
	}
}

func TestRenderEPSInterleavedVectorAndImagePaintOrderAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
0 0 1 setrgbcolor 0 0 4 4 rectfill
1 1 8 [1 0 0 1 1 1] <ff0000> false 3 colorimage
0 1 0 setrgbcolor 1 1 1 1 rectfill
%%EOF
`)

	var rasterOutput bytes.Buffer
	if _, err := RenderPNG(source, &rasterOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(rasterOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	greenPixels, redPixels := 0, 0
	for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
		for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
			got := color.RGBAModel.Convert(raster.At(x, y)).(color.RGBA)
			if got == (color.RGBA{G: 255, A: 255}) {
				greenPixels++
			}
			if got == (color.RGBA{R: 255, A: 255}) {
				redPixels++
			}
		}
	}
	if greenPixels == 0 || redPixels != 0 {
		t.Fatalf("raster compositing found %d final green pixels and %d exposed red image pixels; want green vector to cover the red image", greenPixels, redPixels)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var paintOrder []string
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG paint order: %v", tokenErr)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "path", "image":
			paintOrder = append(paintOrder, start.Name.Local)
		}
	}
	if len(paintOrder) != 3 || paintOrder[0] != "path" || paintOrder[1] != "image" || paintOrder[2] != "path" {
		t.Fatalf("SVG vector/image paint order = %v; want [path image path]: %s", paintOrder, svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	blueFill := strings.Index(pdf, "0.000000 0.000000 1.000000 rg")
	imagePaint := strings.Index(pdf, "/Im1 Do")
	greenFill := strings.Index(pdf, "0.000000 1.000000 0.000000 rg")
	if blueFill < 0 || imagePaint <= blueFill || greenFill <= imagePaint {
		t.Fatalf("PDF vector/image/vector paint order is wrong: blue=%d image=%d green=%d; %s",
			blueFill, imagePaint, greenFill, pdf)
	}
}

func TestRenderSVGPagesPreserveInterleavedPathTextImageOrderAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 4 4
0 0 1 setrgbcolor 0 0 4 4 rectfill
/Helvetica findfont 1 scalefont setfont
0 0 moveto (A) show
1 1 8 [1 0 0 1 1 1] <ff0000> false 3 colorimage
0 1 0 setrgbcolor 0 0 1 1 rectfill
showpage
0 0 1 setrgbcolor 0 0 4 4 rectfill
/Courier findfont 1 scalefont setfont
0 0 moveto (B) show
1 1 8 [1 0 0 1 1 1] <0000ff> false 3 colorimage
1 0 0 setrgbcolor 0 0 1 1 rectfill
showpage
%%EOF
`)

	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	for pageIndex, wantText := range []string{"A", "B"} {
		decoder := xml.NewDecoder(bytes.NewReader(pages[pageIndex]))
		var paintOrder []string
		var pageText strings.Builder
		var imagePixels []color.RGBA
		for {
			token, tokenErr := decoder.Token()
			if tokenErr == io.EOF {
				break
			}
			if tokenErr != nil {
				t.Fatalf("decode SVG page %d: %v", pageIndex+1, tokenErr)
			}
			switch element := token.(type) {
			case xml.StartElement:
				switch element.Name.Local {
				case "path", "text":
					paintOrder = append(paintOrder, element.Name.Local)
				case "image":
					paintOrder = append(paintOrder, element.Name.Local)
					var href string
					for _, attribute := range element.Attr {
						if attribute.Name.Local == "href" {
							href = attribute.Value
							break
						}
					}
					const dataPrefix = "data:image/png;base64,"
					if !strings.HasPrefix(href, dataPrefix) {
						t.Errorf("SVG page %d image href = %q; want embedded PNG", pageIndex+1, href)
						continue
					}
					payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, dataPrefix))
					if decodeErr != nil {
						t.Errorf("decode SVG page %d image data: %v", pageIndex+1, decodeErr)
						continue
					}
					embedded, decodeErr := png.Decode(bytes.NewReader(payload))
					if decodeErr != nil {
						t.Errorf("decode SVG page %d embedded PNG: %v", pageIndex+1, decodeErr)
						continue
					}
					imagePixels = append(imagePixels, color.RGBAModel.Convert(embedded.At(0, 0)).(color.RGBA))
				}
			case xml.CharData:
				pageText.Write([]byte(element))
			}
		}
		if got, want := strings.Join(paintOrder, ","), "path,text,image,path"; got != want {
			t.Errorf("SVG page %d paint order = %q; want %q: %s", pageIndex+1, got, want, pages[pageIndex])
		}
		if !strings.Contains(pageText.String(), wantText) {
			t.Errorf("SVG page %d text = %q; want glyph %q", pageIndex+1, pageText.String(), wantText)
		}
		if len(imagePixels) != 1 {
			t.Errorf("SVG page %d embedded image count = %d; want 1", pageIndex+1, len(imagePixels))
		} else {
			wantPixel := color.RGBA{R: 255, A: 255}
			if pageIndex == 1 {
				wantPixel = color.RGBA{B: 255, A: 255}
			}
			if got := imagePixels[0]; got != wantPixel {
				t.Errorf("SVG page %d embedded image pixel = %+v; want %+v", pageIndex+1, got, wantPixel)
			}
		}
	}
}

func TestRenderEPSImagePaintOrderAgreesAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 1
1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <00> } true 3 colorimage
1 1 8 [1 0 0 1 0 0] { <00> } { <00> } { <ff> } true 3 colorimage
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	rasterImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(rasterImage.At(0, 0)).(color.RGBA); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("raster final pixel = %+v; want blue from the second image paint", got)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDocument.Images) != 2 {
		t.Fatalf("SVG image count = %d; want 2: %s", len(svgDocument.Images), svgOutput.String())
	}
	const prefix = "data:image/png;base64,"
	wantSVG := []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}}
	for index, element := range svgDocument.Images {
		if !strings.HasPrefix(element.Href, prefix) {
			t.Fatalf("SVG image %d href = %q; want embedded PNG", index, element.Href)
		}
		payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(element.Href, prefix))
		if decodeErr != nil {
			t.Fatalf("decode SVG image %d: %v", index, decodeErr)
		}
		embedded, decodeErr := png.Decode(bytes.NewReader(payload))
		if decodeErr != nil {
			t.Fatalf("decode SVG image %d PNG: %v", index, decodeErr)
		}
		if got := color.RGBAModel.Convert(embedded.At(0, 0)).(color.RGBA); got != wantSVG[index] {
			t.Errorf("SVG image %d pixel = %+v; want %+v in paint order", index, got, wantSVG[index])
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	firstPaint := strings.Index(pdf, "/Im1 Do")
	secondPaint := strings.Index(pdf, "/Im2 Do")
	if firstPaint < 0 || secondPaint <= firstPaint {
		t.Fatalf("PDF image paint order is not red then blue: Im1 at %d, Im2 at %d", firstPaint, secondPaint)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 2 {
		t.Fatalf("PDF RGB image resource count = %d; want 2", len(pdfSamples))
	}
	wantPDF := [][]byte{{255, 0, 0}, {0, 0, 255}}
	for index, want := range wantPDF {
		if !bytes.Equal(pdfSamples[index], want) {
			t.Errorf("PDF image resource %d RGB = %v; want %v", index, pdfSamples[index], want)
		}
	}
}

func TestRenderEPSPlanarColorImageAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 3 1\n" +
		"3 1 8 [1 0 0 1 0 0] { <ff0000> } { <00ff00> } { <0000ff> } true 3 colorimage\n%%EOF\n")

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG(planar colorimage): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	wantPixels := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}}
	for x, want := range wantPixels {
		if got := color.RGBAModel.Convert(decodedPNG.At(x, 0)).(color.RGBA); got != want {
			t.Fatalf("PNG pixel %d = %+v; want %+v", x, got, want)
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.Black, Options{}); err != nil {
		t.Fatalf("RenderJPEG(planar colorimage): %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if decodedJPEG.Bounds().Dx() != 3 || decodedJPEG.Bounds().Dy() != 1 {
		t.Fatalf("JPEG bounds = %v; want 3x1", decodedJPEG.Bounds())
	}
	var channelTotals [3]int
	for x := 0; x < 3; x++ {
		r, g, b, _ := decodedJPEG.At(x, 0).RGBA()
		channelTotals[0] += int(r >> 8)
		channelTotals[1] += int(g >> 8)
		channelTotals[2] += int(b >> 8)
	}
	for channel, total := range channelTotals {
		if total < 150 || total > 360 {
			t.Fatalf("JPEG channel %d total = %d; want preserved RGB color content", channel, total)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(planar colorimage): %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	const dataPrefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode embedded SVG PNG: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("parse embedded SVG PNG: %v", err)
	}
	for x, want := range wantPixels {
		if got := color.RGBAModel.Convert(embeddedPNG.At(x, 0)).(color.RGBA); got != want {
			t.Fatalf("embedded SVG PNG pixel %d = %+v; want %+v", x, got, want)
		}
		// Compare the actual SVG resource with the raster backend, including
		// alpha, rather than relying only on two copies of expected literals.
		rasterPixel := color.NRGBAModel.Convert(decodedPNG.At(x, 0)).(color.NRGBA)
		svgPixel := color.NRGBAModel.Convert(embeddedPNG.At(x, 0)).(color.NRGBA)
		if svgPixel != rasterPixel {
			t.Errorf("SVG embedded RGB pixel %d = %+v; PNG raster pixel = %+v", x, svgPixel, rasterPixel)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(planar colorimage): %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	pdfText := pdfOutput.String()
	if !strings.Contains(pdfText, "/Subtype /Image /Width 3 /Height 1 /ColorSpace /DeviceRGB") ||
		!strings.Contains(pdfText, "/Im1 Do") {
		t.Fatalf("PDF planar RGB image resource is missing: %s", pdfText)
	}
	imageMarker := bytes.Index(pdfBytes, []byte("/Subtype /Image"))
	if imageMarker < 0 {
		t.Fatal("PDF image object is missing")
	}
	streamMarker := bytes.Index(pdfBytes[imageMarker:], []byte("stream\n"))
	if streamMarker < 0 {
		t.Fatalf("PDF image stream is missing: %s", pdfText)
	}
	streamStart := imageMarker + streamMarker + len("stream\n")
	streamEnd := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
	if streamEnd < 0 {
		t.Fatalf("PDF image stream terminator is missing: %s", pdfText)
	}
	reader, err := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart : streamStart+streamEnd]))
	if err != nil {
		t.Fatalf("open PDF RGB image stream: %v", err)
	}
	pdfRGB, err := io.ReadAll(reader)
	closeErr := reader.Close()
	if err != nil {
		t.Fatalf("decode PDF RGB image stream: %v", err)
	}
	if closeErr != nil {
		t.Fatalf("close PDF RGB image stream: %v", closeErr)
	}
	wantRGB := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255}
	if !bytes.Equal(pdfRGB, wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", pdfRGB, wantRGB)
	}
}

func TestRenderEPSChunkyColorImageRowsAcrossBackends(t *testing.T) {
	// The source samples are stored in PostScript image-space row order.
	// Raster delivery flips the image-space Y axis; SVG/PDF retain the source
	// sample order and express that orientation in their image transforms.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 3 2\n" +
		"3 2 8 [1 0 0 1 0 0] <ff000000ff000000ffffff0000ffffff00ff> false 3 colorimage\n" +
		"%%EOF\n")

	sourceRows := [][]color.RGBA{
		{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}},
		{{R: 255, G: 255, A: 255}, {G: 255, B: 255, A: 255}, {R: 255, B: 255, A: 255}},
	}
	rasterRows := [][]color.RGBA{sourceRows[1], sourceRows[0]}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG(chunky colorimage): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := decodedPNG.Bounds().Size(); got != image.Pt(3, 2) {
		t.Fatalf("PNG bounds = %v; want 3x2", got)
	}
	for y, row := range rasterRows {
		for x, want := range row {
			if got := color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA); got != want {
				t.Errorf("PNG pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(chunky colorimage): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgImage.Bounds().Size(); got != image.Pt(3, 2) {
		t.Fatalf("SVG embedded PNG bounds = %v; want 3x2", got)
	}
	for y, row := range sourceRows {
		for x, want := range row {
			if got := color.RGBAModel.Convert(svgImage.At(x, y)).(color.RGBA); got != want {
				t.Errorf("SVG embedded source pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
			// SVG keeps PostScript image-space row order, while the raster
			// canvas flips Y. Compare corresponding source/device pixels
			// explicitly and retain alpha in the cross-backend assertion.
			rasterY := len(rasterRows) - 1 - y
			rasterPixel := color.NRGBAModel.Convert(decodedPNG.At(x, rasterY)).(color.NRGBA)
			svgPixel := color.NRGBAModel.Convert(svgImage.At(x, y)).(color.NRGBA)
			if svgPixel != rasterPixel {
				t.Errorf("SVG embedded RGB pixel (%d,%d) = %+v; corresponding PNG raster pixel (%d,%d) = %+v",
					x, y, svgPixel, x, rasterY, rasterPixel)
			}
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(chunky colorimage): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples))
	}
	var wantPDF []byte
	for _, row := range sourceRows {
		for _, pixel := range row {
			wantPDF = append(wantPDF, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(pdfSamples[0], wantPDF) {
		t.Fatalf("PDF RGB samples = %v; want source image-space samples %v", pdfSamples[0], wantPDF)
	}
}

func TestRenderEPSChunkyColorImageRowPaddingAcrossBackends(t *testing.T) {
	// Three RGB pixels at one bit per component occupy nine bits per row.
	// Each PostScript image row is padded independently to two bytes.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 3 2\n" +
		"3 2 1 [1 0 0 1 0 0] <88807700> false 3 colorimage\n" +
		"%%EOF\n")
	sourceRows := [][]color.RGBA{
		{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}},
		{{G: 255, B: 255, A: 255}, {R: 255, B: 255, A: 255}, {R: 255, G: 255, A: 255}},
	}
	rasterRows := [][]color.RGBA{sourceRows[1], sourceRows[0]}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG(padded chunky colorimage): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := decodedPNG.Bounds().Size(); got != image.Pt(3, 2) {
		t.Fatalf("PNG bounds = %v; want 3x2", got)
	}
	for y, row := range rasterRows {
		for x, want := range row {
			if got := color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA); got != want {
				t.Errorf("PNG pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(padded chunky colorimage): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgImage.Bounds().Size(); got != image.Pt(3, 2) {
		t.Fatalf("SVG embedded PNG bounds = %v; want 3x2", got)
	}
	for y, row := range sourceRows {
		for x, want := range row {
			if got := color.RGBAModel.Convert(svgImage.At(x, y)).(color.RGBA); got != want {
				t.Errorf("SVG embedded source pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(padded chunky colorimage): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples))
	}
	var wantPDF []byte
	for _, row := range sourceRows {
		for _, pixel := range row {
			wantPDF = append(wantPDF, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(pdfSamples[0], wantPDF) {
		t.Fatalf("PDF RGB samples = %v; want decoded source samples %v", pdfSamples[0], wantPDF)
	}
}

func TestRenderEPSPlanarColorImageProcedureChunksAcrossBackends(t *testing.T) {
	tests := []struct {
		name string
		blueSource string
	}{
		{name: "three procedure sources", blueSource: "{ <0000> }"},
		{name: "mixed procedure and string sources", blueSource: "<00000000>"},
	}
	wantPixels := []color.RGBA{
		{R:255,A:255}, {G:255,A:255},
		{R:255,A:255}, {G:255,A:255},
	}
	wantRGB := []byte{255,0,0, 0,255,0, 255,0,0, 0,255,0}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 2 2\n2 2 8 [1 0 0 1 0 0] { <ff00> } { <00ff> } %s true 3 colorimage\n%%%%EOF\n", test.blueSource))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if decodedPNG.Bounds().Dx() != 2 || decodedPNG.Bounds().Dy() != 2 {
				t.Fatalf("PNG bounds = %v; want 2x2", decodedPNG.Bounds())
			}
			for i, want := range wantPixels {
				got := color.RGBAModel.Convert(decodedPNG.At(i%2, i/2)).(color.RGBA)
				if got != want {
					t.Fatalf("PNG pixel (%d,%d) = %+v; want %+v", i%2, i/2, got, want)
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.Black, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if decodedJPEG.Bounds().Dx() != 2 || decodedJPEG.Bounds().Dy() != 2 {
				t.Fatalf("JPEG bounds = %v; want 2x2", decodedJPEG.Bounds())
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 {
				t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
			}
			const dataPrefix = "data:image/png;base64,"
			if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
				t.Fatalf("SVG href = %q; want embedded PNG", svgDocument.Images[0].Href)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
			if err != nil {
				t.Fatalf("decode SVG PNG: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode embedded PNG: %v", err)
			}
			for i, want := range wantPixels {
				got := color.RGBAModel.Convert(embeddedPNG.At(i%2, i/2)).(color.RGBA)
				if got != want {
					t.Fatalf("SVG pixel (%d,%d) = %+v; want %+v", i%2, i/2, got, want)
				}
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			if !strings.Contains(pdfOutput.String(), "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB") {
				t.Fatalf("PDF image dictionary does not describe a 2x2 DeviceRGB image: %s", pdfOutput.String())
			}
			imageMarker := bytes.Index(pdfBytes, []byte("/Subtype /Image"))
			if imageMarker < 0 {
				t.Fatalf("PDF image object missing: %s", pdfOutput.String())
			}
			streamMarker := bytes.Index(pdfBytes[imageMarker:], []byte("stream\n"))
			if streamMarker < 0 {
				t.Fatalf("PDF image stream missing: %s", pdfOutput.String())
			}
			streamStart := imageMarker + streamMarker + len("stream\n")
			streamEnd := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
			if streamEnd < 0 {
				t.Fatalf("PDF image stream terminator missing: %s", pdfOutput.String())
			}
			reader, err := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart : streamStart+streamEnd]))
			if err != nil {
				t.Fatalf("open PDF RGB stream: %v", err)
			}
			pdfRGB, err := io.ReadAll(reader)
			closeErr := reader.Close()
			if err != nil {
				t.Fatalf("decode PDF RGB stream: %v", err)
			}
			if closeErr != nil {
				t.Fatalf("close PDF RGB stream: %v", closeErr)
			}
			if !bytes.Equal(pdfRGB, wantRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", pdfRGB, wantRGB)
			}
		})
	}
}

func TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends(t *testing.T) {
	tests := []struct {
		name string
		bits int
		red, green, blue string
		want [][]color.RGBA
	}{
		{
			name: "one-bit two-row component alignment", bits: 1,
			red: "a040", green: "40a0", blue: "c020",
			// PostScript image sample rows advance in image-space Y (upward),
			// so the second source row appears first in the top-down raster.
			want: [][]color.RGBA{
				{{G:255,A:255},{R:255,A:255},{G:255,B:255,A:255}},
				{{R:255,B:255,A:255},{G:255,B:255,A:255},{R:255,A:255}},
			},
		},
		{
			name: "two-bit two-row component alignment", bits: 2,
			red: "18e4", green: "e418", blue: "708c",
			want: [][]color.RGBA{
				{{R:255,B:170,A:255},{R:170,G:85,A:255},{R:85,G:170,B:255,A:255}},
				{{G:255,B:85,A:255},{R:85,G:170,B:255,A:255},{R:170,G:85,A:255}},
			},
		},
		{
			name: "four-bit two-row component alignment", bits: 4,
			red: "f0801230", green: "0480cde0", blue: "1230f800",
			want: [][]color.RGBA{
				{{R:17,G:204,B:255,A:255},{R:34,G:221,B:136,A:255},{R:51,G:238,A:255}},
				{{R:255,B:17,A:255},{G:68,B:34,A:255},{R:136,G:136,B:51,A:255}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 3 2\n3 2 %d [1 0 0 1 0 0] <%s> <%s> <%s> true 3 colorimage\n%%%%EOF\n",
				test.bits, test.red, test.green, test.blue))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if decodedPNG.Bounds().Dx() != 3 || decodedPNG.Bounds().Dy() != 2 {
				t.Fatalf("PNG bounds = %v; want 3x2", decodedPNG.Bounds())
			}
			for y, row := range test.want {
				for x, want := range row {
					got := color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA)
					if got != want {
						t.Fatalf("PNG pixel (%d,%d) = %+v; want %+v", x, y, got, want)
					}
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.Black, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if decodedJPEG.Bounds().Dx() != 3 || decodedJPEG.Bounds().Dy() != 2 {
				t.Fatalf("JPEG bounds = %v; want 3x2", decodedJPEG.Bounds())
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			svgText := svgOutput.String()
			hrefMarker := "href=\"data:image/png;base64,"
			hrefStart := strings.Index(svgText, hrefMarker)
			if hrefStart < 0 {
				t.Fatalf("SVG has no embedded PNG data URI: %s", svgText)
			}
			hrefStart += len(hrefMarker)
			hrefEnd := strings.IndexByte(svgText[hrefStart:], '"')
			if hrefEnd < 0 {
				t.Fatalf("SVG embedded PNG data URI is unterminated: %s", svgText)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(svgText[hrefStart : hrefStart+hrefEnd])
			if err != nil {
				t.Fatalf("decode embedded SVG PNG: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG PNG: %v", err)
			}
			if embeddedPNG.Bounds().Dx() != 3 || embeddedPNG.Bounds().Dy() != 2 {
				t.Fatalf("SVG embedded PNG bounds = %v; want 3x2", embeddedPNG.Bounds())
			}
			if !strings.Contains(svgText, "<image ") || !strings.Contains(svgText, " -1.000000000 ") {
				t.Fatalf("SVG image transform does not preserve the PostScript Y-up to device Y-down mapping: %s", svgText)
			}
			// The embedded PNG remains in PostScript image-space row order.
			// The SVG image transform has a negative Y scale, which maps the
			// last source row to the top of the rendered page.
			for y, row := range test.want {
				sourceY := len(test.want) - 1 - y
				for x, want := range row {
					if got := color.RGBAModel.Convert(embeddedPNG.At(x, sourceY)).(color.RGBA); got != want {
						t.Fatalf("SVG embedded source pixel (%d,%d) = %+v; want raster pixel (%d,%d) %+v", x, sourceY, got, x, y, want)
					}
				}
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			if !strings.Contains(pdfOutput.String(), "/Subtype /Image /Width 3 /Height 2 /ColorSpace /DeviceRGB") {
				t.Fatalf("PDF image dictionary does not describe a 3x2 DeviceRGB image: %s", pdfOutput.String())
			}
			imageMarker := bytes.Index(pdfBytes, []byte("/Subtype /Image"))
			if imageMarker < 0 {
				t.Fatalf("PDF image object is missing: %s", pdfOutput.String())
			}
			streamMarker := bytes.Index(pdfBytes[imageMarker:], []byte("stream\n"))
			if streamMarker < 0 {
				t.Fatalf("PDF image stream is missing: %s", pdfOutput.String())
			}
			streamStart := imageMarker + streamMarker + len("stream\n")
			streamEnd := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
			if streamEnd < 0 {
				t.Fatalf("PDF image stream terminator is missing: %s", pdfOutput.String())
			}
			reader, err := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart : streamStart+streamEnd]))
			if err != nil {
				t.Fatalf("open PDF RGB stream: %v", err)
			}
			pdfRGB, err := io.ReadAll(reader)
			closeErr := reader.Close()
			if err != nil {
				t.Fatalf("decode PDF RGB stream: %v", err)
			}
			if closeErr != nil {
				t.Fatalf("close PDF RGB stream: %v", closeErr)
			}
            // PDF image XObject samples retain PostScript image-space row
            // order. The page content matrix performs the Y-axis conversion,
            // so compare the stream against rows in reverse raster order.
            var wantPDFRGB []byte
            for y := len(test.want) - 1; y >= 0; y-- {
                for _, want := range test.want[y] {
                    wantPDFRGB = append(wantPDFRGB, want.R, want.G, want.B)
                }
            }
            if !bytes.Equal(pdfRGB, wantPDFRGB) {
                t.Fatalf("PDF RGB samples = %v; want image-space samples %v", pdfRGB, wantPDFRGB)
            }
		})
	}
}

func TestRenderEPSColorImageToPNGAndJPEG(t *testing.T){
 source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 3 1\n3 1 8 [1 0 0 1 0 0] <ff000000ff000000ff> false 3 colorimage\n%%EOF\n")
 var pngOutput bytes.Buffer
 if _,err:=RenderPNG(source,&pngOutput,Options{});err!=nil{t.Fatalf("RenderPNG: %v",err)}
 decoded,err:=png.Decode(bytes.NewReader(pngOutput.Bytes()));if err!=nil{t.Fatal(err)}
 for x,want:=range []color.RGBA{{R:255,A:255},{G:255,A:255},{B:255,A:255}}{if got:=color.RGBAModel.Convert(decoded.At(x,0)).(color.RGBA);got!=want{t.Fatalf("PNG pixel %d=%+v want %+v",x,got,want)}}
 var jpegOutput bytes.Buffer
 if _,err:=RenderJPEG(source,&jpegOutput,100,color.Black,Options{});err!=nil{t.Fatalf("RenderJPEG: %v",err)}
 decodedJPEG,err:=jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()));if err!=nil{t.Fatal(err)}
 if decodedJPEG.Bounds().Dx()!=3||decodedJPEG.Bounds().Dy()!=1{t.Fatalf("JPEG bounds=%v",decodedJPEG.Bounds())}
 var svgOutput bytes.Buffer
 if _,err:=RenderSVG(source,&svgOutput,Options{});err!=nil{t.Fatalf("RenderSVG(colorimage): %v",err)}
 if !strings.Contains(svgOutput.String(), "<image ") || !strings.Contains(svgOutput.String(), "data:image/png;base64,") {
  t.Fatalf("RGB colorimage was not embedded in SVG: %s",svgOutput.String())
 }
 var pdfOutput bytes.Buffer
 if _,err:=RenderPDF(source,&pdfOutput,Options{});err!=nil{t.Fatalf("RenderPDF(colorimage): %v",err)}
 pdfText:=pdfOutput.String()
 if !strings.Contains(pdfText,"/XObject << /Im1 5 0 R >>")||!strings.Contains(pdfText,"/Subtype /Image /Width 3 /Height 1 /ColorSpace /DeviceRGB")||!strings.Contains(pdfText,"/Im1 Do") {
  t.Fatalf("RGB colorimage PDF XObject missing: %s",pdfText)
 }
 pdfBytes:=pdfOutput.Bytes()
 imageMarker:=bytes.Index(pdfBytes,[]byte("/Subtype /Image"))
 if imageMarker<0{t.Fatalf("RGB PDF image object missing")}
 streamMarker:=bytes.Index(pdfBytes[imageMarker:],[]byte("stream"))
 if streamMarker<0{t.Fatalf("RGB PDF image stream missing: %s",pdfText)}
 streamStart:=imageMarker+streamMarker+len("stream")
 if streamStart<len(pdfBytes)&&pdfBytes[streamStart]=='\r'{streamStart++}
 if streamStart>=len(pdfBytes)||pdfBytes[streamStart]!='\n'{t.Fatalf("RGB PDF image stream has no line ending: %s",pdfText)}
 streamStart++
 streamEnd:=bytes.Index(pdfBytes[streamStart:],[]byte("\nendstream"))
 if streamEnd<0{t.Fatalf("RGB PDF image stream terminator missing")}
 reader,err:=zlib.NewReader(bytes.NewReader(pdfBytes[streamStart:streamStart+streamEnd]));if err!=nil{t.Fatalf("open RGB PDF image stream: %v",err)}
 rgb,err:=io.ReadAll(reader);closeErr:=reader.Close();if err!=nil{t.Fatalf("decode RGB PDF image stream: %v",err)};if closeErr!=nil{t.Fatal(closeErr)}
 want:=[]byte{255,0,0,0,255,0,0,0,255}
 if !bytes.Equal(rgb,want){t.Fatalf("RGB PDF image samples=%v; want %v",rgb,want)}
}


func TestBuildPDFImageAndFontResourcesHaveValidObjectReferences(t *testing.T) {
	images := []pdfImageResource{{
		Name: "Im1", Width: 1, Height: 1,
		RGB: []byte{0x12, 0x34, 0x56}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}
	pdf := buildPDFWithResources([]byte("/F1 1000 Tf\n/Im1 Do\n"), 10, 20,
		map[string]string{"F1": "Helvetica"}, images)

	for _, fragment := range []string{
		"/Font << /F1 5 0 R >>",
		"/XObject << /Im1 6 0 R >>",
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica",
		"6 0 obj\n<< /Type /XObject /Subtype /Image /Width 1 /Height 1",
	} {
		if !bytes.Contains(pdf, []byte(fragment)) {
			t.Fatalf("PDF missing %q: %s", fragment, pdf)
		}
	}

	start := bytes.LastIndex(pdf, []byte("startxref\n"))
	if start < 0 {
		t.Fatal("PDF missing startxref")
	}
	var xrefOffset int
	if _, err := fmt.Sscanf(string(pdf[start:]), "startxref\n%d", &xrefOffset); err != nil {
		t.Fatalf("parse startxref: %v", err)
	}
	if xrefOffset < 0 || xrefOffset >= len(pdf) || !bytes.HasPrefix(pdf[xrefOffset:], []byte("xref\n")) {
		t.Fatalf("startxref %d does not point to xref", xrefOffset)
	}

	xref := pdf[xrefOffset:]
	var firstObject, objectCount int
	if _, err := fmt.Sscanf(string(xref), "xref\n%d %d", &firstObject, &objectCount); err != nil {
		t.Fatalf("parse xref subsection: %v", err)
	}
	if firstObject != 0 || objectCount != 7 {
		t.Fatalf("xref subsection = (%d, %d); want (0, 7)", firstObject, objectCount)
	}
	lines := strings.Split(string(xref), "\n")
	if len(lines) < objectCount+2 {
		t.Fatalf("xref has %d lines; need at least %d", len(lines), objectCount+2)
	}
	for objectNumber := 1; objectNumber < objectCount; objectNumber++ {
		var offset int
		if _, err := fmt.Sscanf(lines[objectNumber+2], "%d", &offset); err != nil {
			t.Fatalf("parse object %d xref offset: %v", objectNumber, err)
		}
		marker := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		if offset < 0 || offset >= len(pdf) || !bytes.HasPrefix(pdf[offset:], marker) {
			t.Fatalf("object %d xref offset %d does not point to its object", objectNumber, offset)
		}
	}
}


func TestBuildPDFWithFontResourcesDoesNotMutateCallerResources(t *testing.T) {
	toUnicode := []byte("begincmap\nendcmap")
	fonts := map[string]pdfFontResource{
		"F1": {
			BaseFont: "Helvetica", ToUnicode: toUnicode,
			ToUnicodeObjectNumber: 77,
		},
	}
	images := []pdfImageResource{{
		Name: "Im1", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{10, 20, 30}, Alpha: []byte{40},
		ObjectNumber: 91, SoftMaskObjectNumber: 92,
	}}
	content := []byte("/Im1 Do\n")

	first := buildPDFWithFontResources(content, 10, 10, fonts, images)
	second := buildPDFWithFontResources(content, 10, 10, fonts, images)
	if len(first) == 0 || len(second) == 0 {
		t.Fatal("legacy PDF builder returned no output")
	}
	if !bytes.Equal(first, second) {
		t.Fatal("reusing identical caller resources produced different PDF output")
	}
	if got := fonts["F1"].ToUnicodeObjectNumber; got != 77 {
		t.Fatalf("caller font ToUnicode object number = %d; want unchanged value 77", got)
	}
	if !bytes.Equal(fonts["F1"].ToUnicode, toUnicode) {
		t.Fatal("caller font ToUnicode bytes were modified")
	}
	if got := images[0].ObjectNumber; got != 91 {
		t.Fatalf("caller image object number = %d; want unchanged value 91", got)
	}
	if got := images[0].SoftMaskObjectNumber; got != 92 {
		t.Fatalf("caller image soft-mask object number = %d; want unchanged value 92", got)
	}
}

func TestBuildPDFWithFontResourcesSupportsConcurrentCallerResourceReuse(t *testing.T) {
	toUnicode := []byte("begincmap\nendcmap")
	fonts := map[string]pdfFontResource{
		"F1": {
			BaseFont: "Helvetica", ToUnicode: toUnicode,
			ToUnicodeObjectNumber: 77,
		},
	}
	images := []pdfImageResource{{
		Name: "Im1", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{10, 20, 30}, Alpha: []byte{40},
		ObjectNumber: 91, SoftMaskObjectNumber: 92,
	}}
	content := []byte("/Im1 Do\n")
	const workers = 16
	outputs := make([][]byte, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for index := range outputs {
		go func(index int) {
			defer wait.Done()
			outputs[index] = buildPDFWithFontResources(content, 10, 10, fonts, images)
		}(index)
	}
	wait.Wait()

	if len(outputs[0]) == 0 {
		t.Fatal("legacy PDF builder returned no output")
	}
	for index, output := range outputs {
		if len(output) == 0 {
			t.Fatalf("worker %d returned no PDF output", index)
		}
		if !bytes.Equal(output, outputs[0]) {
			t.Fatalf("worker %d produced non-deterministic PDF output", index)
		}
	}
	if got := fonts["F1"].ToUnicodeObjectNumber; got != 77 {
		t.Fatalf("caller font ToUnicode object number = %d; want unchanged value 77", got)
	}
	if !bytes.Equal(fonts["F1"].ToUnicode, toUnicode) {
		t.Fatal("caller font ToUnicode bytes were modified")
	}
	if got := images[0].ObjectNumber; got != 91 {
		t.Fatalf("caller image object number = %d; want unchanged value 91", got)
	}
	if got := images[0].SoftMaskObjectNumber; got != 92 {
		t.Fatalf("caller image soft-mask object number = %d; want unchanged value 92", got)
	}
}

func TestBuildPDFWithFontResourcesErrPreservesValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		fonts   map[string]pdfFontResource
		images  []pdfImageResource
	}{
		{
			name:  "unsafe font resource",
			fonts: map[string]pdfFontResource{"F/1": {BaseFont: "Helvetica"}},
		},
		{
			name: "invalid image sample lengths",
			images: []pdfImageResource{{
				Name: "Im1", Width: 1, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2},
			}},
		},
		{
			name:    "unresolved image reference",
			content: []byte("/Missing Do\n"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pdf, err := buildPDFWithFontResourcesErr(test.content, 10, 10, test.fonts, test.images)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("error = %v; want ErrInvalidOptions", err)
			}
			if len(pdf) != 0 {
				t.Fatalf("invalid input produced %d PDF bytes", len(pdf))
			}
			if got := buildPDFWithFontResources(test.content, 10, 10, test.fonts, test.images); len(got) != 0 {
				t.Fatalf("compatibility wrapper produced %d PDF bytes for invalid input", len(got))
			}
		})
	}
}

func TestBuildPDFWithFontResourcesRejectsUnsafeFontNames(t *testing.T) {
	tests := []struct {
		name  string
		fonts map[string]pdfFontResource
	}{
		{name: "font resource name contains delimiter", fonts: map[string]pdfFontResource{"F/1": {BaseFont: "Helvetica"}}},
		{name: "font resource name contains whitespace", fonts: map[string]pdfFontResource{"F 1": {BaseFont: "Helvetica"}}},
		{name: "font resource name is empty", fonts: map[string]pdfFontResource{"": {BaseFont: "Helvetica"}}},
		{name: "base font name contains delimiter", fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica/Bad"}}},
		{name: "base font name contains whitespace", fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica Bad"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if pdf := buildPDFWithFontResources(nil, 10, 10, test.fonts, nil); len(pdf) != 0 {
				t.Fatal("unsafe font resource name produced a PDF")
			}
		})
	}
}

func TestBuildPDFWithFontResourcesWritesStreamsDirectly(t *testing.T) {
	content := []byte("/Im1 Do\n")
	cmap := []byte("/CIDInit /ProcSet findresource begin\n% legacy serializer CMap\nend\n")
	fonts := map[string]pdfFontResource{
		"F1": {BaseFont: "Helvetica", ToUnicode: cmap},
	}
	images := []pdfImageResource{{
		Name: "Im1", Width: 2, Height: 1,
		RGB: []byte{255, 0, 0, 0, 255, 0},
		Alpha: []byte{128, 255},
		ColorSpace: graphics.ImageColorSpaceRGB,
	}}
	pdf := buildPDFWithFontResources(content, 20, 30, fonts, images)
	if len(pdf) == 0 {
		t.Fatal("legacy PDF builder returned no output")
	}
	assertStream := func(objectNumber int, payload []byte) {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n", objectNumber, len(payload)))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing exact stream length", objectNumber)
		}
		start += len(header)
		end := start + len(payload)
		if end > len(pdf) || !bytes.Equal(pdf[start:end], payload) || !bytes.HasPrefix(pdf[end:], []byte("\nendstream\nendobj\n")) {
			t.Fatalf("PDF object %d does not preserve its exact stream payload and terminator", objectNumber)
		}
	}
	assertStream(4, content)
	assertStream(6, cmap)
	if got := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB"); len(got) != 1 || !bytes.Equal(got[0], images[0].RGB) {
		t.Fatalf("legacy RGB image streams = %v; want %v", got, images[0].RGB)
	}
	if got := decodePDFFlateImageStreams(t, pdf, "/DeviceGray"); len(got) != 1 || !bytes.Equal(got[0], images[0].Alpha) {
		t.Fatalf("legacy soft-mask streams = %v; want %v", got, images[0].Alpha)
	}
	if !bytes.Contains(pdf, []byte("/SMask 8 0 R")) || !bytes.Contains(pdf, []byte("startxref\n")) {
		t.Fatal("legacy PDF lost its soft-mask reference or xref trailer")
	}
}

func TestBuildVectorPagesPDFWritesContentAndToUnicodeStreamsDirectly(t *testing.T) {
	content := []byte("q\n0.25 0 0 0.25 3 4 cm\nQ\n")
	cmap := []byte("/CIDInit /ProcSet findresource begin\n% test CMap payload\nend\n")
	page := pdfVectorPage{
		content: content,
		fonts: map[string]pdfFontResource{
			"F1": {BaseFont: "Helvetica", ToUnicode: cmap},
		},
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{page}, 20, 30)
	if err != nil {
		t.Fatalf("build vector PDF: %v", err)
	}
	assertStream := func(objectNumber int, payload []byte) {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n", objectNumber, len(payload)))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing its exact stream dictionary", objectNumber)
		}
		start += len(header)
		end := start + len(payload)
		if end > len(pdf) || !bytes.Equal(pdf[start:end], payload) {
			t.Fatalf("PDF object %d stream payload = %q; want %q", objectNumber, pdf[start:end], payload)
		}
		if !bytes.HasPrefix(pdf[end:], []byte("\nendstream\nendobj\n")) {
			t.Fatalf("PDF object %d stream terminator is malformed", objectNumber)
		}
	}
	assertStream(4, content)
	assertStream(6, cmap)
	if !bytes.Contains(pdf, []byte("startxref\n")) || !bytes.Contains(pdf, []byte("xref\n")) {
		t.Fatal("vector PDF is missing its cross-reference table")
	}
}

func TestBuildVectorPagesPDFStreamsImageAndSoftMaskPayloads(t *testing.T) {
	pages := []pdfVectorPage{{
		content: []byte("/ImRGB Do\n/ImGray Do\n"),
		images: []pdfImageResource{
			{
				Name: "ImRGB", Width: 2, Height: 1,
				RGB: []byte{255, 0, 0, 0, 255, 0},
				Alpha: []byte{128, 255},
				ColorSpace: graphics.ImageColorSpaceRGB,
			},
			{
				Name: "ImGray", Width: 2, Height: 1,
				Gray: []byte{32, 224},
				ColorSpace: graphics.ImageColorSpaceGray,
			},
		},
	}}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("build vector PDF: %v", err)
	}
	rgb := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgb) != 1 || !bytes.Equal(rgb[0], []byte{255, 0, 0, 0, 255, 0}) {
		t.Fatalf("vector PDF RGB streams = %v; want original RGB samples", rgb)
	}
	gray := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(gray) != 2 {
		t.Fatalf("vector PDF DeviceGray streams = %d; want image and soft-mask streams", len(gray))
	}
	wantGray := [][]byte{{128, 255}, {32, 224}}
	for index := range wantGray {
		if !bytes.Equal(gray[index], wantGray[index]) {
			t.Fatalf("vector PDF DeviceGray stream %d = %v; want %v", index, gray[index], wantGray[index])
		}
	}
	if !bytes.Contains(pdf, []byte("/SMask ")) {
		t.Fatal("vector PDF RGB image is missing its soft-mask reference")
	}
	if !bytes.Contains(pdf, []byte("xref\n")) || !bytes.Contains(pdf, []byte("startxref\n")) {
		t.Fatal("vector PDF is missing its cross-reference structure")
	}
}

func TestReflectedShearedPartialAlphaImageSamplesMatchAcrossVectorBackends(t *testing.T) {
	samples := []color.NRGBA{
		{R: 230, G: 70, B: 15, A: 128},
		{R: 25, G: 160, B: 215, A: 64},
		{R: 45, G: 190, B: 85, A: 192},
		{R: 210, G: 35, B: 170, A: 32},
	}
	var pixels *image.RGBA = image.NewRGBA(image.Rect(0, 0, 2, 2))
	for index, sample := range samples {
		pixels.Set(index%2, index/2, sample)
	}
	want := make([]color.NRGBA, len(samples))
	for index := range samples {
		want[index] = color.NRGBAModel.Convert(pixels.At(index%2, index/2)).(color.NRGBA)
	}
	operation := graphics.ImageOperation{
		Pixels: pixels,
		Matrix: graphics.Matrix{A: 0.5, B: 0.125, C: -0.25, D: -0.75, TX: 1, TY: 5},
	}
	events := []paintEvent{{sequence: 1, image: &operation}}

	svg, err := renderSVGDocumentWithViewport(events, 8, 8, "", 1)
	if err != nil {
		t.Fatalf("render reflected/sheared SVG: %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svg))
	var svgSamples []color.NRGBA
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		var href string
		for _, attribute := range element.Attr {
			if attribute.Name.Local == "href" {
				href = attribute.Value
				break
			}
		}
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(href, prefix) {
			t.Fatalf("SVG image href = %q; want embedded PNG", href)
		}
		payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
		if decodeErr != nil {
			t.Fatalf("decode SVG image data: %v", decodeErr)
		}
		embedded, decodeErr := png.Decode(bytes.NewReader(payload))
		if decodeErr != nil {
			t.Fatalf("decode SVG embedded PNG: %v", decodeErr)
		}
		if got := embedded.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Fatalf("embedded image size = %v; want 2x2", got)
		}
		for y := 0; y < 2; y++ {
			for x := 0; x < 2; x++ {
				svgSamples = append(svgSamples, color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA))
			}
		}
	}
	if len(svgSamples) != len(want) {
		t.Fatalf("SVG decoded samples = %d; want %d", len(svgSamples), len(want))
	}
	for index := range want {
		if svgSamples[index] != want[index] {
			t.Errorf("SVG sample %d = %+v; want unassociated RGBA %+v", index, svgSamples[index], want[index])
		}
	}

	_, _, resources, err := pdfContentOrderedWithImages(events, 8, 8, 8, 8)
	if err != nil {
		t.Fatalf("build reflected/sheared PDF image resources: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("PDF image resources = %d; want 1", len(resources))
	}
	resource := resources[0]
	if len(resource.RGB) != len(want)*3 || len(resource.Alpha) != len(want) {
		t.Fatalf("PDF RGB/alpha sample lengths = %d/%d; want %d/%d", len(resource.RGB), len(resource.Alpha), len(want)*3, len(want))
	}
	for index, expected := range want {
		gotRGB := resource.RGB[index*3 : index*3+3]
		wantRGB := []byte{expected.R, expected.G, expected.B}
		if !bytes.Equal(gotRGB, wantRGB) {
			t.Errorf("PDF RGB sample %d = %v; want unassociated %v", index, gotRGB, wantRGB)
		}
		if got := resource.Alpha[index]; got != expected.A {
			t.Errorf("PDF soft-mask alpha sample %d = %d; want %d", index, got, expected.A)
		}
	}

	pdf := buildPDFWithResources([]byte("q /Im1 Do Q"), 8, 8, nil, resources)
	pdfRGB := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(pdfRGB) != 1 || !bytes.Equal(pdfRGB[0], resource.RGB) {
		t.Fatalf("serialized PDF RGB streams = %v; want one stream matching image resource %v", pdfRGB, resource.RGB)
	}
	pdfAlpha := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(pdfAlpha) != 1 || !bytes.Equal(pdfAlpha[0], resource.Alpha) {
		t.Fatalf("serialized PDF soft-mask streams = %v; want one stream matching alpha resource %v", pdfAlpha, resource.Alpha)
	}
	for index, expected := range want {
		if got := pdfRGB[0][index*3 : index*3+3]; !bytes.Equal(got, []byte{expected.R, expected.G, expected.B}) {
			t.Errorf("serialized PDF RGB sample %d = %v; want [%d %d %d]", index, got, expected.R, expected.G, expected.B)
		}
		if got := pdfAlpha[0][index]; got != expected.A {
			t.Errorf("serialized PDF soft-mask sample %d = %d; want %d", index, got, expected.A)
		}
	}}
func TestPDFImageSoftMaskPreservesPartialAlphaAndUnassociatedRGB(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixels.SetRGBA(0, 0, color.RGBA{R: 100, G: 50, B: 25, A: 128})
	operation := graphics.ImageOperation{
		Pixels: pixels,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	_, _, resources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &operation}}, 1, 1, 1, 1,
	)
	if err != nil {
		t.Fatalf("build PDF image resources: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("image resource count = %d; want 1", len(resources))
	}
	resource := resources[0]
	wantPixel := color.NRGBAModel.Convert(color.RGBA{R: 100, G: 50, B: 25, A: 128}).(color.NRGBA)
	if !bytes.Equal(resource.RGB, []byte{wantPixel.R, wantPixel.G, wantPixel.B}) {
		t.Fatalf("unassociated RGB samples = %v; want %v", resource.RGB, []byte{wantPixel.R, wantPixel.G, wantPixel.B})
	}
	if !bytes.Equal(resource.Alpha, []byte{128}) {
		t.Fatalf("soft-mask alpha samples = %v; want [128]", resource.Alpha)
	}

	pdf := buildPDFWithResources([]byte("q Q"), 1, 1, nil, resources)
	var softMaskObject int
	smaskIndex := strings.Index(string(pdf), "/SMask ")
	if smaskIndex < 0 {
		t.Fatalf("PDF image does not reference its partial-alpha soft mask: %s", pdf)
	}
	if _, err := fmt.Sscanf(string(pdf)[smaskIndex:], "/SMask %d 0 R", &softMaskObject); err != nil || softMaskObject <= 0 {
		t.Fatalf("PDF image has an invalid partial-alpha soft-mask reference: %v\n%s", err, pdf)
	}
}

func TestBuildPDFMixedImageResourcesAllocateSoftMaskObjects(t *testing.T) {
	images := []pdfImageResource{
		{Name: "Im1", Width: 1, Height: 1, RGB: []byte{255, 0, 0}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB},
		{Name: "Im2", Width: 1, Height: 1, RGB: []byte{0, 255, 0}, ColorSpace: graphics.ImageColorSpaceRGB},
	}
	pdf := buildPDFWithResources([]byte("/Im1 Do\n/Im2 Do\n"), 10, 10, nil, images)
	for _, fragment := range []string{
		"/XObject << /Im1 5 0 R /Im2 7 0 R >>",
		"/SMask 6 0 R",
		"5 0 obj\n<< /Type /XObject /Subtype /Image",
		"6 0 obj\n<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray",
		"7 0 obj\n<< /Type /XObject /Subtype /Image",
		"xref\n0 8\n",
	} {
		if !bytes.Contains(pdf, []byte(fragment)) {
			t.Fatalf("PDF missing %q: %s", fragment, pdf)
		}
	}
	start := bytes.LastIndex(pdf, []byte("startxref\n"))
	if start < 0 {
		t.Fatal("PDF missing startxref")
	}
	var xrefOffset int
	if _, err := fmt.Sscanf(string(pdf[start:]), "startxref\n%d", &xrefOffset); err != nil {
		t.Fatalf("parse startxref: %v", err)
	}
	xref := pdf[xrefOffset:]
	lines := strings.Split(string(xref), "\n")
	if len(lines) < 10 {
		t.Fatalf("PDF xref has too few entries: %s", xref)
	}
	for objectNumber := 1; objectNumber <= 7; objectNumber++ {
		var offset int
		if _, err := fmt.Sscanf(lines[objectNumber+2], "%d", &offset); err != nil {
			t.Fatalf("parse object %d xref offset: %v", objectNumber, err)
		}
		marker := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
		if offset < 0 || offset >= len(pdf) || !bytes.HasPrefix(pdf[offset:], marker) {
			t.Fatalf("object %d xref offset %d does not point to its object", objectNumber, offset)
		}
	}
}

func TestRenderPDFKeepsImageClippingPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 4 4
gsave
newpath 0 0 moveto 1 0 lineto 1 2 lineto 0 2 lineto closepath clip
2 2 8 [1 0 0 -1 0 2] <ff000080> image
grestore
showpage
gsave
newpath 0 0 moveto 2 0 lineto 2 2 lineto 0 2 lineto closepath clip
2 2 8 [2 0 0 -1 1 3] <008080ff> image
grestore
showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local image clipping: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj", number) + string(byte(10)))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte(string(byte(10))+"endobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	// PDF streams may use CRLF line endings. Normalize them before making
	// token-boundary assertions so the test checks PDF semantics rather than
	// the serializer's platform-specific newline convention.
	firstPage := strings.ReplaceAll(objectBody(4), "\r\n", "\n")
	secondPage := strings.ReplaceAll(objectBody(6), "\r\n", "\n")
	for index, content := range []string{firstPage, secondPage} {
		if !strings.Contains(content, "W\nn\n") || !strings.Contains(content, "/Im1 Do") {
			t.Errorf("PDF page %d content is missing its image clip or paint: %s", index, content)
		}
	}
	// The page CTM flips the PostScript Y axis and translates the page
	// origin, so clip coordinates in the PDF stream are expressed in page
	// coordinates rather than the original PostScript coordinates.
	if !strings.Contains(firstPage, "1.000000 4.000000 l\n") ||
		strings.Contains(firstPage, "2.000000 4.000000 l\n") {
		t.Errorf("first PDF page does not retain only its narrow image clip: %s", firstPage)
	}
	if !strings.Contains(secondPage, "2.000000 4.000000 l\n") ||
		strings.Contains(secondPage, "1.000000 4.000000 l\n") {
		t.Errorf("second PDF page does not retain only its wide image clip: %s", secondPage)
	}
	firstImageMatrix := "2.000000 -0.000000 -0.000000 2.000000 -0.000000 2.000000 cm"
	secondImageMatrix := "1.000000 -0.000000 -0.000000 2.000000 -0.500000 1.000000 cm"
	if !strings.Contains(firstPage, firstImageMatrix) || strings.Contains(firstPage, secondImageMatrix) {
		t.Errorf("first PDF page has an incorrect or leaked image transform: %s", firstPage)
	}
	if !strings.Contains(secondPage, secondImageMatrix) || strings.Contains(secondPage, firstImageMatrix) {
		t.Errorf("second PDF page has an incorrect or leaked image transform: %s", secondPage)
	}
}
 
func TestRenderPDFImageRetainsClipAndImageTransform(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n" +
		"newpath 1 1 moveto 5 1 lineto 5 5 lineto 1 5 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 3 7] <ff000080> image\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatal(err)
	}
	pdf := output.String()
	clip := strings.Index(pdf, "W\nn\n")
	paint := strings.Index(pdf, "/Im1 Do")
	if clip < 0 || paint <= clip {
		t.Fatalf("PDF image clip must be emitted before its paint: %s", pdf)
	}
	var matrices [][6]float64
	for _, line := range strings.Split(pdf, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if _, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm", &matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil {
			matrices = append(matrices, matrix)
		}
	}
	if len(matrices) < 2 {
		t.Fatalf("PDF contains %d transformation matrices; want page and image matrices: %s", len(matrices), pdf)
	}
	assertMatrix := func(got [6]float64, want [6]float64, description string) {
		t.Helper()
		for i := range want {
			if math.Abs(got[i]-want[i]) > 1e-6 {
				t.Fatalf("%s matrix = %v; want %v: %s", description, got, want, pdf)
			}
		}
	}
	assertMatrix(matrices[0], [6]float64{1, 0, 0, -1, 0, 10}, "page")
	assertMatrix(matrices[1], [6]float64{2, 0, 0, 2, -3, 3}, "image")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG image clip and transform: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("parse SVG image geometry: %v; SVG: %s", err, svgOutput.String())
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	var svgMatrix [6]float64
	if count, err := fmt.Sscanf(svgDocument.Images[0].Transform, "matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || count != len(svgMatrix) {
		t.Fatalf("parse SVG image transform %q: read %d values, %v", svgDocument.Images[0].Transform, count, err)
	}
	for index, value := range svgMatrix {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatalf("SVG image transform component %d is not finite: %v", index, svgMatrix)
		}
	}
	if svgMatrix == ([6]float64{}) || svgDocument.Images[0].ClipPath != "url(#image-clip-0-0)" ||
		!strings.Contains(svgOutput.String(), "<clipPath id=\"image-clip-0-0\"") {
		t.Fatalf("SVG image transform or clipping reference/definition is missing: %s", svgOutput.String())
	}
}


// TestRenderEPSAsymmetricImageMatrixAcrossBackends verifies that a rotated
// image matrix is applied to raster pixels and retained by both vector backends.
// Distinct samples make row/column swaps and accidental flips observable.


func TestRenderTransparencyPixelsAgreeAcrossPageBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: 1 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: 2 2
0 0 1 setrgbcolor
2 2 false [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if len(pngPages) != 2 || len(svgPages) != 2 || pngInfo.Pages != 2 || svgInfo.Pages != 2 || pdfInfo.Pages != 2 {
		t.Fatalf("backend page counts: PNG=%d/%d SVG=%d/%d PDF=%d; want two pages each",
			len(pngPages), pngInfo.Pages, len(svgPages), svgInfo.Pages, pdfInfo.Pages)
	}

	decodePNG := func(label string, data []byte) image.Image {
		t.Helper()
		decoded, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode %s PNG: %v", label, err)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Fatalf("%s image size = %v; want 2x2", label, got)
		}
		return decoded
	}
	pngImages := []image.Image{
		decodePNG("raster page 1", pngPages[0]),
		decodePNG("raster page 2", pngPages[1]),
	}
	svgImages := make([]image.Image, 2)
	const dataPrefix = "data:image/png;base64,"
	for pageIndex, page := range svgPages {
		decoder := xml.NewDecoder(bytes.NewReader(page))
		var href string
		for {
			token, tokenErr := decoder.Token()
			if tokenErr == io.EOF {
				break
			}
			if tokenErr != nil {
				t.Fatalf("decode SVG page %d: %v", pageIndex+1, tokenErr)
			}
			element, ok := token.(xml.StartElement)
			if !ok || element.Name.Local != "image" {
				continue
			}
			if href != "" {
				t.Fatalf("SVG page %d contains multiple embedded images", pageIndex+1)
			}
			for _, attribute := range element.Attr {
				if attribute.Name.Local == "href" {
					href = attribute.Value
					break
				}
			}
		}
		if !strings.HasPrefix(href, dataPrefix) {
			t.Fatalf("SVG page %d image href = %q; want embedded PNG", pageIndex+1, href)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, dataPrefix))
		if err != nil {
			t.Fatalf("decode SVG page %d image data: %v", pageIndex+1, err)
		}
		svgImages[pageIndex] = decodePNG(fmt.Sprintf("SVG page %d", pageIndex+1), payload)
	}

	pdf := pdfOutput.Bytes()
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	alphaStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(rgbStreams) != 2 || len(alphaStreams) != 2 {
		t.Fatalf("PDF image streams: RGB=%d alpha=%d; want two of each", len(rgbStreams), len(alphaStreams))
	}
	for pageIndex := 0; pageIndex < 2; pageIndex++ {
		if len(rgbStreams[pageIndex]) != 12 || len(alphaStreams[pageIndex]) != 4 {
			t.Fatalf("PDF page %d decoded stream sizes: RGB=%d alpha=%d; want 12 and 4",
				pageIndex+1, len(rgbStreams[pageIndex]), len(alphaStreams[pageIndex]))
		}
		for pixelIndex := 0; pixelIndex < 4; pixelIndex++ {
			x, y := pixelIndex%2, pixelIndex/2
			want := color.RGBAModel.Convert(pngImages[pageIndex].At(x, y)).(color.RGBA)
			gotSVG := color.RGBAModel.Convert(svgImages[pageIndex].At(x, y)).(color.RGBA)
			if gotSVG != want {
				t.Errorf("SVG page %d pixel (%d,%d) = %+v; PNG = %+v", pageIndex+1, x, y, gotSVG, want)
			}
			offset := pixelIndex * 3
			gotPDF := color.RGBA{
				R: rgbStreams[pageIndex][offset],
				G: rgbStreams[pageIndex][offset+1],
				B: rgbStreams[pageIndex][offset+2],
				A: alphaStreams[pageIndex][pixelIndex],
			}
			if gotPDF != want {
				t.Errorf("PDF page %d pixel (%d,%d) = %+v; PNG = %+v", pageIndex+1, x, y, gotPDF, want)
			}
		}
	}
}

func TestRenderPDFKeepsImageSoftMasksPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 4 4
%%Page: 1 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: 2 2
0 0 1 setrgbcolor
2 2 false [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local imagemask transparency: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+end])
	}
	pageImage := func(pageObject int) (imageObject, maskObject int) {
		t.Helper()
		page := objectBody(pageObject)
		const resourceMarker = "/XObject << /Im1 "
		resourceAt := strings.Index(page, resourceMarker)
		if resourceAt < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageObject, page)
		}
		if _, err := fmt.Sscanf(page[resourceAt:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		image := objectBody(imageObject)
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("page %d image object %d has no soft mask: %s", pageObject, imageObject, image)
		}
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse page %d soft-mask reference: %v", pageObject, err)
		}
		if !strings.Contains(objectBody(maskObject), "/ColorSpace /DeviceGray") {
			t.Fatalf("page %d soft-mask object %d is not DeviceGray: %s", pageObject, maskObject, objectBody(maskObject))
		}
		return imageObject, maskObject
	}
	firstImage, firstMask := pageImage(3)
	secondImage, secondMask := pageImage(5)
	if firstImage == secondImage {
		t.Fatalf("both pages share image XObject %d", firstImage)
	}
	if firstMask == secondMask {
		t.Fatalf("both pages share soft-mask XObject %d; want page-local masks", firstMask)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("PDF RGB image streams = %d; want 2", len(rgbStreams))
	}
	if !bytes.Equal(rgbStreams[0], []byte{255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0}) {
		t.Fatalf("first page RGB samples = %v; want red on masked pixels", rgbStreams[0])
	}
	if !bytes.Equal(rgbStreams[1], []byte{0, 0, 0, 0, 0, 255, 0, 0, 255, 0, 0, 0}) {
		t.Fatalf("second page RGB samples = %v; want blue on inverse masked pixels", rgbStreams[1])
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 2 {
		t.Fatalf("PDF soft-mask streams = %d; want 2", len(maskStreams))
	}
	if !bytes.Equal(maskStreams[0], []byte{255, 0, 0, 255}) {
		t.Fatalf("first page alpha samples = %v; want [255 0 0 255]", maskStreams[0])
	}
	if !bytes.Equal(maskStreams[1], []byte{0, 255, 255, 0}) {
		t.Fatalf("second page alpha samples = %v; want [0 255 255 0]", maskStreams[1])
	}
}

// TestRenderPDFReusesIdenticalImageAndSoftMaskResourcesAcrossShowPage
// exercises image-resource deduplication through the PostScript interpreter.
func TestRenderPDFReusesIdenticalImageAndSoftMaskResourcesAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: 1 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: 2 2
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with repeated transparent images: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+end])
	}
	pageImageAndMask := func(pageObject int) (int, int) {
		t.Helper()
		page := objectBody(pageObject)
		const marker = "/XObject << /Im1 "
		start := strings.Index(page, marker)
		if start < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[start:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		image := objectBody(imageObject)
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("page %d image object %d has no soft mask: %s", pageObject, imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse page %d soft-mask reference: %v", pageObject, err)
		}
		if !strings.Contains(objectBody(maskObject), "/ColorSpace /DeviceGray") {
			t.Fatalf("page %d soft-mask object %d is not DeviceGray: %s",
				pageObject, maskObject, objectBody(maskObject))
		}
		return imageObject, maskObject
	}

	firstImage, firstMask := pageImageAndMask(3)
	secondImage, secondMask := pageImageAndMask(5)
	if firstImage != secondImage {
		t.Fatalf("identical images use objects %d and %d; want one shared image XObject", firstImage, secondImage)
	}
	if firstMask != secondMask {
		t.Fatalf("identical images use soft masks %d and %d; want one shared soft-mask XObject", firstMask, secondMask)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 2 {
		t.Fatalf("PDF image and soft-mask XObject definitions = %d; want 2", got)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{
		255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0,
	}) {
		t.Fatalf("shared RGB image streams = %v; want one identical red image", rgbStreams)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 || !bytes.Equal(maskStreams[0], []byte{255, 0, 0, 255}) {
		t.Fatalf("shared soft-mask streams = %v; want one alpha stream [255 0 0 255]", maskStreams)
	}
}

func TestRenderEPSImageMaskPolarityAndTransparency(t *testing.T) {
	for _, polarity := range []bool{true, false} {
		t.Run(fmt.Sprintf("polarity_%t", polarity), func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 2 2\n"+
				"1 0 0 setrgbcolor 2 2 %t [1 0 0 -1 0 2] <8040> imagemask\n%%%%EOF\n", polarity))
			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			rasterImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					painted := (x == y) == polarity
					got := color.RGBAModel.Convert(rasterImage.At(x, y)).(color.RGBA)
					if painted {
						if got != (color.RGBA{R: 255, A: 255}) {
							t.Errorf("PNG pixel (%d,%d) = %+v; want opaque red", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("PNG pixel (%d,%d) = %+v; want transparent", x, y, got)
					}
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 {
				t.Fatalf("SVG image count = %d; want 1", len(svgDocument.Images))
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", svgDocument.Images[0].Href)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode embedded PNG: %v", err)
			}
			embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode embedded SVG PNG: %v", err)
			}
			// This fixture's explicit negative-Y image matrix composes with
			// the page's negative-Y CTM. The resulting orientation matches the
			// decoded embedded resource, so compare identical pixel coordinates.
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					// NRGBAModel preserves alpha; RGBAModel would make transparent
					// and opaque pixels indistinguishable in this cross-backend check.
					pagePixel := color.NRGBAModel.Convert(rasterImage.At(x, y)).(color.NRGBA)
					got := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
					if got != pagePixel {
						t.Errorf("embedded SVG source pixel (%d,%d) = %+v; corresponding PNG raster pixel (%d,%d) = %+v", x, y, got, x, y, pagePixel)
					}
				}
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			pdfText := pdfOutput.String()
			if !strings.Contains(pdfText, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB") ||
				!strings.Contains(pdfText, "/Im1 Do") {
				t.Fatalf("PDF imagemask RGB image is missing or not painted: %s", pdfText)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF imagemask RGB streams = %d; want 1", len(rgbStreams))
			}
			// The image color samples are meaningful only where the soft mask
			// is opaque. Transparent pixels are normalized to black by the
			// RGBA-to-RGB conversion; the soft mask carries their visibility.
			wantRGB := []byte{
				255, 0, 0, 0, 0, 0,
				0, 0, 0, 255, 0, 0,
			}
			if !polarity {
				wantRGB = []byte{
					0, 0, 0, 255, 0, 0,
					255, 0, 0, 0, 0, 0,
				}
			}
			if !bytes.Equal(rgbStreams[0], wantRGB) {
				t.Fatalf("PDF imagemask RGB samples = %v; want %v", rgbStreams[0], wantRGB)
			}
			var softMaskObject int
			smaskIndex := strings.Index(pdfOutput.String(), "/SMask ")
			if smaskIndex < 0 {
				t.Fatalf("PDF image has no SMask reference: %s", pdfOutput.String())
			}
			if _, err := fmt.Sscanf(pdfOutput.String()[smaskIndex:], "/SMask %d 0 R", &softMaskObject); err != nil || softMaskObject <= 0 {
				t.Fatalf("PDF image has no valid SMask reference: %v\n%s", err, pdfOutput.String())
			}
			if !bytes.Contains(pdfBytes, []byte("/ColorSpace /DeviceGray /BitsPerComponent 8")) {
				t.Fatalf("PDF soft mask is not an 8-bit DeviceGray image: %s", pdfOutput.String())
			}
			objectMarker := []byte(fmt.Sprintf("%d 0 obj", softMaskObject))
			objectStart := bytes.Index(pdfBytes, objectMarker)
			if objectStart < 0 {
				t.Fatalf("PDF soft-mask object %d is missing", softMaskObject)
			}
			streamMarker := []byte("stream\n")
			streamStartRelative := bytes.Index(pdfBytes[objectStart:], streamMarker)
			if streamStartRelative < 0 {
				t.Fatalf("PDF soft-mask stream is missing")
			}
			streamStart := objectStart + streamStartRelative + len(streamMarker)
			streamEndRelative := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
			if streamEndRelative < 0 {
				t.Fatalf("PDF soft-mask stream terminator is missing")
			}
			reader, err := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart:streamStart+streamEndRelative]))
			if err != nil {
				t.Fatalf("open PDF soft-mask stream: %v", err)
			}
			alpha, err := io.ReadAll(reader)
			closeErr := reader.Close()
			if err != nil {
				t.Fatalf("decode PDF soft-mask samples: %v", err)
			}
			if closeErr != nil {
				t.Fatalf("close PDF soft-mask stream: %v", closeErr)
			}
			wantAlpha := []byte{255, 0, 0, 255}
			if !polarity {
				wantAlpha = []byte{0, 255, 255, 0}
			}
			if !bytes.Equal(alpha, wantAlpha) {
				t.Fatalf("PDF soft-mask alpha = %v; want %v", alpha, wantAlpha)
			}
		})
	}
}

// TestRenderEPSShearedNonUniformImageMatrixAcrossBackends verifies that a
// non-orthogonal image matrix survives SVG and PDF serialization without
// changing the original grayscale sample order.
func TestRenderEPSShearedNonUniformImageMatrixAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 4 4\n" +
		"2 2 8 [2 0.5 1 3 0 0] <0a50a0f0> image\n%%EOF\n")
	wantSamples := []byte{10, 80, 160, 240}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG with sheared image matrix: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode raster PNG with sheared image matrix: %v", err)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{}); err != nil {
		t.Fatalf("RenderJPEG with sheared image matrix: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode raster JPEG with sheared image matrix: %v", err)
	}
	if jpegImage.Bounds().Size() != pngImage.Bounds().Size() {
		t.Fatalf("JPEG bounds = %v; PNG bounds = %v", jpegImage.Bounds(), pngImage.Bounds())
	}
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			pngPixel := color.RGBAModel.Convert(pngImage.At(x, y)).(color.RGBA)
			if pngPixel.A == 0 {
				continue
			}
			jpegPixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			if absInt(int(jpegPixel.R)-int(pngPixel.R)) > 45 ||
				absInt(int(jpegPixel.G)-int(pngPixel.G)) > 45 ||
				absInt(int(jpegPixel.B)-int(pngPixel.B)) > 45 {
				t.Errorf("JPEG pixel (%d,%d) = %+v; PNG reference = %+v", x, y, jpegPixel, pngPixel)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with sheared image matrix: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode sheared-image SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(svgDocument.Images[0].Transform,
		"matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2],
		&svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("parse SVG image matrix (%d values, %v): %q", n, err, svgDocument.Images[0].Transform)
	}
	// The inverse of [2 .5 1 3 0 0] is [6/11 -1/11 -2/11 4/11 0 0].
	// SVG then converts device Y-up coordinates to its Y-down viewport.
	wantSVG := [6]float64{6.0 / 11, 1.0 / 11, -2.0 / 11, -4.0 / 11, 0, 4}
	for index, want := range wantSVG {
		if math.Abs(svgMatrix[index]-want) > 1e-8 {
			t.Errorf("SVG sheared image matrix = %v; want %v (component %d)", svgMatrix, wantSVG, index)
		}
	}

	const dataPrefix = "data:image/png;base64,"
	href := svgDocument.Images[0].Href
	if !strings.HasPrefix(href, dataPrefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, dataPrefix))
	if err != nil {
		t.Fatalf("decode embedded sheared-image PNG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded sheared-image PNG: %v", err)
	}
	var embeddedSamples []byte
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
			if pixel.R != pixel.G || pixel.G != pixel.B || pixel.A != 255 {
				t.Errorf("embedded SVG pixel (%d,%d) = %+v; want opaque grayscale", x, y, pixel)
			}
			embeddedSamples = append(embeddedSamples, pixel.R)
		}
	}
	if !bytes.Equal(embeddedSamples, wantSamples) {
		t.Errorf("embedded SVG grayscale samples = %v; want original order %v", embeddedSamples, wantSamples)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with sheared image matrix: %v", err)
	}
	pdf := pdfOutput.String()
	if !strings.Contains(pdf, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray") ||
		!strings.Contains(pdf, "/Im1 Do") {
		t.Fatalf("PDF sheared image is missing its DeviceGray XObject or paint operation: %s", pdf)
	}
	pdfMatrices := make([][6]float64, 0, 2)
	for _, line := range strings.Split(pdf, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil && n == len(matrix) {
			pdfMatrices = append(pdfMatrices, matrix)
		}
	}
	if len(pdfMatrices) < 2 {
		t.Fatalf("PDF has %d transformation matrices; want page and image matrices: %s", len(pdfMatrices), pdf)
	}
	wantPDFImage := [6]float64{12.0 / 11, 2.0 / 11, -4.0 / 11, -8.0 / 11, 0, 4}
	for index, want := range wantPDFImage {
		if math.Abs(pdfMatrices[len(pdfMatrices)-1][index]-want) > 1e-6 {
			t.Errorf("PDF sheared image matrix = %v; want %v (component %d)", pdfMatrices[len(pdfMatrices)-1], wantPDFImage, index)
		}
	}
	// PDF's image-space matrix scales the SVG matrix's X and Y basis vectors
	// by the corresponding source image dimensions; translation is unchanged.
	for index, svgValue := range svgMatrix {
		want := svgValue
		if index < 2 {
			want *= 2
		} else if index < 4 {
			want *= 2
		}
		if math.Abs(pdfMatrices[len(pdfMatrices)-1][index]-want) > 1e-6 {
			t.Errorf("PDF/SVG composed image transform differs at component %d: PDF=%v SVG-derived=%v",
				index, pdfMatrices[len(pdfMatrices)-1], want)
			break
		}
	}
	grayStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(grayStreams) != 1 || !bytes.Equal(grayStreams[0], wantSamples) {
		t.Errorf("PDF grayscale samples = %v; want original order %v", grayStreams, wantSamples)
	}
}

func TestRenderMultiPageShearedImageMatricesRemainPageLocal(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n%%Pages: 2\n%%BoundingBox: 0 0 4 4\n" +
		"%%Page: 1 1\n2 2 8 [2 0.5 1 3 0 0] <0a50a0f0> image\nshowpage\n" +
		"%%Page: 2 2\n2 2 8 [2 0.5 1 3 1 0] <14283c50> image\nshowpage\n%%EOF\n")

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if len(pngPages) != 2 || pngInfo.Pages != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if decoded.Bounds().Empty() {
			t.Errorf("PNG page %d has empty bounds", index+1)
		}
	}
	jpegPages, jpegInfo, err := RenderJPEGPages(source, 100, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(jpegPages) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if decoded.Bounds().Empty() {
			t.Errorf("JPEG page %d has empty bounds", index+1)
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	wantSVG := [][6]float64{
		{6.0 / 11, 1.0 / 11, -2.0 / 11, -4.0 / 11, 0, 4},
		{6.0 / 11, 1.0 / 11, -2.0 / 11, -4.0 / 11, -6.0 / 11, 43.0 / 11},
	}
	wantSamples := [][]byte{{10, 80, 160, 240}, {20, 40, 60, 80}}
	const prefix = "data:image/png;base64,"
	for pageIndex, page := range svgPages {
		var document svgTestImageDocument
		if err := xml.Unmarshal(page, &document); err != nil {
			t.Fatalf("parse SVG page %d: %v", pageIndex+1, err)
		}
		if len(document.Images) != 1 {
			t.Fatalf("SVG page %d images = %d; want 1: %s", pageIndex+1, len(document.Images), page)
		}
		var matrix [6]float64
		if n, scanErr := fmt.Sscanf(document.Images[0].Transform,
			"matrix(%f %f %f %f %f %f)",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); scanErr != nil || n != len(matrix) {
			t.Fatalf("parse SVG page %d matrix (%d values, %v): %q",
				pageIndex+1, n, scanErr, document.Images[0].Transform)
		}
		for component, want := range wantSVG[pageIndex] {
			if math.Abs(matrix[component]-want) > 1e-8 {
				t.Errorf("SVG page %d matrix = %v; want %v", pageIndex+1, matrix, wantSVG[pageIndex])
			}
		}
		if !strings.HasPrefix(document.Images[0].Href, prefix) {
			t.Fatalf("SVG page %d image href = %q; want embedded PNG", pageIndex+1, document.Images[0].Href)
		}
		payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
		if decodeErr != nil {
			t.Fatalf("decode SVG page %d image payload: %v", pageIndex+1, decodeErr)
		}
		embedded, decodeErr := png.Decode(bytes.NewReader(payload))
		if decodeErr != nil {
			t.Fatalf("decode SVG page %d embedded PNG: %v", pageIndex+1, decodeErr)
		}
		var samples []byte
		for y := 0; y < embedded.Bounds().Dy(); y++ {
			for x := 0; x < embedded.Bounds().Dx(); x++ {
				pixel := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
				samples = append(samples, pixel.R)
			}
		}
		if !bytes.Equal(samples, wantSamples[pageIndex]) {
			t.Errorf("SVG page %d source samples = %v; want %v",
				pageIndex+1, samples, wantSamples[pageIndex])
		}
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, "/Subtype /Image"); got != 2 {
		t.Fatalf("PDF image XObject count = %d; want 2 page-local resources", got)
	}
	if got := strings.Count(pdf, "/Im1 Do"); got != 2 {
		t.Fatalf("PDF page-local /Im1 paint count = %d; want 2", got)
	}
	var imageMatrices [][6]float64
	for _, line := range strings.Split(pdf, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, scanErr := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); scanErr == nil && n == len(matrix) {
			imageMatrices = append(imageMatrices, matrix)
		}
	}
	wantPDF := [][6]float64{
		{12.0 / 11, 2.0 / 11, -4.0 / 11, -8.0 / 11, 0, 4},
		{12.0 / 11, 2.0 / 11, -4.0 / 11, -8.0 / 11, -6.0 / 11, 43.0 / 11},
	}
	if len(imageMatrices) != 4 {
		t.Fatalf("PDF transformation matrices = %v; want two page and two image matrices", imageMatrices)
	}
	// Each page starts with its page transform; the following matrix places
	// its page-local image XObject. Compare the latter in page order.
	for pageIndex, want := range wantPDF {
		got := imageMatrices[pageIndex*2+1]
		for component := range want {
			if math.Abs(got[component]-want[component]) > 1e-6 {
				t.Errorf("PDF page %d image matrix = %v; want %v", pageIndex+1, got, want)
			}
		}
	}
	grayStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(grayStreams) != 2 ||
		!bytes.Equal(grayStreams[0], wantSamples[0]) ||
		!bytes.Equal(grayStreams[1], wantSamples[1]) {
		t.Errorf("PDF page-local grayscale samples = %v; want %v", grayStreams, wantSamples)
	}
}

func TestRenderMultiPageClippedShearedImagesKeepPageLocalAcrossOffsetBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n%%BoundingBox: -10 -5 40 35\n%%EndComments\n" +
		"%%Page: 1 1\n%%PageBoundingBox: 5 7 25 27\n" +
		"newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"2 2 8 [2 0.5 1 3 0 0] <0a50a0f0> image\nshowpage\n" +
		"%%Page: 2 2\n%%PageBoundingBox: -5 -2 15 18\n" +
		"newpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"2 2 8 [2 0.5 1 3 1 0] <14283c50> image\nshowpage\n%%EOF\n")

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for pageIndex, page := range svgPages {
		var document svgTestImageDocument
		if err := xml.Unmarshal(page, &document); err != nil {
			t.Fatalf("parse SVG page %d: %v", pageIndex+1, err)
		}
		if len(document.Images) != 1 {
			t.Fatalf("SVG page %d image count = %d; want 1", pageIndex+1, len(document.Images))
		}
		if !strings.HasPrefix(document.Images[0].ClipPath, "url(#image-clip-") {
			t.Errorf("SVG page %d image clip reference = %q; want page-local clip path", pageIndex+1, document.Images[0].ClipPath)
		}
		if !strings.HasPrefix(document.Images[0].Href, "data:image/png;base64,") {
			t.Errorf("SVG page %d image href is not an embedded PNG", pageIndex+1)
		}
		var matrix [6]float64
		if n, scanErr := fmt.Sscanf(document.Images[0].Transform,
			"matrix(%f %f %f %f %f %f)",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); scanErr != nil || n != len(matrix) {
			t.Fatalf("parse SVG page %d image matrix: n=%d err=%v value=%q",
				pageIndex+1, n, scanErr, document.Images[0].Transform)
		}
		if math.Abs(matrix[0]*matrix[3]-matrix[1]*matrix[2]) < 1e-8 {
			t.Errorf("SVG page %d image matrix is singular: %v", pageIndex+1, matrix)
		}
	}
	if strings.Contains(string(svgPages[0]), "translate(-5.000000000 -17.000000000)") == strings.Contains(string(svgPages[1]), "translate(-5.000000000 -17.000000000)") {
		t.Errorf("SVG pages do not retain distinct offset page-bound translations")
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, "/Subtype /Image"); got != 2 {
		t.Fatalf("PDF image XObject count = %d; want two page-local images", got)
	}
	if got := strings.Count(pdf, "/Im1 Do"); got != 2 {
		t.Fatalf("PDF page-local image paint count = %d; want 2", got)
	}
	if got := strings.Count(pdf, "W\nn\n"); got+strings.Count(pdf, "W*\nn\n") < 2 {
		t.Errorf("PDF clipping operators = %d; want a clip on each page", got)
	}
}


func TestRenderEPSReflectedShearedImageMaskPreservesClipAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: -10 -5 40 35\n" +
		"newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 true " +
		"[0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 -5.846153846153846 3.6923076923076925] " +
		"<8040> imagemask\n%%EOF\n")

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG reflected/sheared clipped imagemask: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode clipped imagemask PNG: %v", err)
	}
	var pngOpaque, pngTransparent int
	for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
		for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
			pixel := color.NRGBAModel.Convert(raster.At(x, y)).(color.NRGBA)
			if pixel.A == 255 {
				pngOpaque++
				if pixel.R != 255 || pixel.G != 0 || pixel.B != 0 {
					t.Errorf("opaque PNG pixel (%d,%d) = %+v; want red", x, y, pixel)
				}
			} else if pixel.A == 0 {
				pngTransparent++
			}
		}
	}
	if pngOpaque == 0 || pngTransparent == 0 {
		t.Fatalf("clipped imagemask PNG opaque/transparent pixels = %d/%d; want both", pngOpaque, pngTransparent)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected/sheared clipped imagemask: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode clipped imagemask SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("clipped imagemask SVG image count = %d; want 1", len(svgDocument.Images))
	}
	if !strings.HasPrefix(svgDocument.Images[0].ClipPath, "url(#image-clip-") {
		t.Errorf("clipped imagemask SVG clip reference = %q; want image clip path", svgDocument.Images[0].ClipPath)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("clipped imagemask SVG href = %q; want embedded PNG", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode clipped imagemask SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode clipped imagemask SVG PNG: %v", err)
	}
	var svgOpaque, svgTransparent int
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if pixel.A == 255 {
				svgOpaque++
			} else if pixel.A == 0 {
				svgTransparent++
			}
		}
	}
	if svgOpaque == 0 || svgTransparent == 0 {
		t.Errorf("embedded SVG imagemask opaque/transparent pixels = %d/%d; want both", svgOpaque, svgTransparent)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected/sheared clipped imagemask: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("clipped imagemask PDF paint operation is missing: %s", pdf)
	}
	if got := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n"); got == 0 {
		t.Fatalf("clipped imagemask PDF has no clip operation before image paint: %s", pdf[:paint])
	}
	if !strings.Contains(pdf, "/SMask ") || !strings.Contains(pdf, "/ColorSpace /DeviceGray") {
		t.Fatalf("clipped imagemask PDF is missing its grayscale soft mask: %s", pdf)
	}
	alphaSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(alphaSamples) != embedded.Bounds().Dx()*embedded.Bounds().Dy() {
		t.Fatalf("PDF soft-mask sample count = %d; want %d", len(alphaSamples), embedded.Bounds().Dx()*embedded.Bounds().Dy())
	}
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			want := color.NRGBAModel.Convert(embedded.At(embedded.Bounds().Min.X+x, embedded.Bounds().Min.Y+y)).(color.NRGBA).A
			got := alphaSamples[y*embedded.Bounds().Dx()+x]
			if got != want {
				t.Errorf("PDF soft-mask alpha sample (%d,%d) = %d; SVG embedded PNG alpha = %d", x, y, got, want)
			}
		}
	}
	if len(alphaSamples) != 4 || (alphaSamples[0] != 0 && alphaSamples[0] != 255) {
		t.Fatalf("unexpected reflected imagemask alpha samples: %v", alphaSamples)
	}
}

func TestRenderEPSReflectedShearedInverseImageMaskPreservesClipAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: -10 -5 40 35\n" +
		"newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 false " +
		"[0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 -5.846153846153846 3.6923076923076925] " +
		"<8040> imagemask\n%%EOF\n")

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG reflected/sheared clipped inverse imagemask: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode clipped imagemask PNG: %v", err)
	}
	var pngOpaque, pngTransparent int
	for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
		for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
			pixel := color.NRGBAModel.Convert(raster.At(x, y)).(color.NRGBA)
			if pixel.A == 255 {
				pngOpaque++
				if pixel.R != 255 || pixel.G != 0 || pixel.B != 0 {
					t.Errorf("opaque PNG pixel (%d,%d) = %+v; want red", x, y, pixel)
				}
			} else if pixel.A == 0 {
				pngTransparent++
			}
		}
	}
	if pngOpaque == 0 || pngTransparent == 0 {
		t.Fatalf("clipped imagemask PNG opaque/transparent pixels = %d/%d; want both", pngOpaque, pngTransparent)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected/sheared clipped imagemask: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode clipped imagemask SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("clipped imagemask SVG image count = %d; want 1", len(svgDocument.Images))
	}
	if !strings.HasPrefix(svgDocument.Images[0].ClipPath, "url(#image-clip-") {
		t.Errorf("clipped imagemask SVG clip reference = %q; want image clip path", svgDocument.Images[0].ClipPath)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("clipped imagemask SVG href = %q; want embedded PNG", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode clipped imagemask SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode clipped imagemask SVG PNG: %v", err)
	}
	var svgOpaque, svgTransparent int
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if pixel.A == 255 {
				svgOpaque++
			} else if pixel.A == 0 {
				svgTransparent++
			}
		}
	}
	if svgOpaque == 0 || svgTransparent == 0 {
		t.Errorf("embedded SVG imagemask opaque/transparent pixels = %d/%d; want both", svgOpaque, svgTransparent)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected/sheared clipped imagemask: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("clipped imagemask PDF paint operation is missing: %s", pdf)
	}
	if got := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n"); got == 0 {
		t.Fatalf("clipped imagemask PDF has no clip operation before image paint: %s", pdf[:paint])
	}
	if !strings.Contains(pdf, "/SMask ") || !strings.Contains(pdf, "/ColorSpace /DeviceGray") {
		t.Fatalf("clipped imagemask PDF is missing its grayscale soft mask: %s", pdf)
	}
	alphaSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(alphaSamples) != embedded.Bounds().Dx()*embedded.Bounds().Dy() {
		t.Fatalf("PDF soft-mask sample count = %d; want %d", len(alphaSamples), embedded.Bounds().Dx()*embedded.Bounds().Dy())
	}
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			want := color.NRGBAModel.Convert(embedded.At(embedded.Bounds().Min.X+x, embedded.Bounds().Min.Y+y)).(color.NRGBA).A
			got := alphaSamples[y*embedded.Bounds().Dx()+x]
			if got != want {
				t.Errorf("PDF soft-mask alpha sample (%d,%d) = %d; SVG embedded PNG alpha = %d", x, y, got, want)
			}
		}
	}
	if len(alphaSamples) != 4 || (alphaSamples[0] != 0 && alphaSamples[0] != 255) {
		t.Fatalf("unexpected reflected imagemask alpha samples: %v", alphaSamples)
	}
}

func TestRenderMultiPageClippedShearedImageMasksRemainPageLocal(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n%%BoundingBox: -10 -5 40 35\n%%EndComments\n" +
		"%%Page: 1 1\n%%PageBoundingBox: 5 7 25 27\n" +
		"gsave\nnewpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 true [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 -5.846153846153846 3.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n" +
		"%%Page: 2 2\n%%PageBoundingBox: -5 -2 15 18\n" +
		"gsave\nnewpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"0 0 1 setrgbcolor 2 2 false [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 0.15384615384615385 2.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n%%EOF\n")

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if len(pngPages) != 2 || pngInfo.Pages != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if decoded.Bounds().Empty() {
			t.Errorf("PNG page %d has empty bounds", index+1)
		}
		var opaquePixels, transparentPixels int
		for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
			for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
				alpha := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA).A
				if alpha == 255 {
					opaquePixels++
				} else if alpha == 0 {
					transparentPixels++
				}
			}
		}
		if opaquePixels == 0 || transparentPixels == 0 {
			t.Errorf("PNG page %d opaque/transparent pixels = %d/%d; want both", index+1, opaquePixels, transparentPixels)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 100, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(jpegPages) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if decoded.Bounds().Empty() {
			t.Errorf("JPEG page %d has empty bounds", index+1)
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	var svgPayloads [2][]byte
	var svgAlpha [2][]byte
	for pageIndex, page := range svgPages {
		decoder := xml.NewDecoder(bytes.NewReader(page))
		imageCount := 0
		for {
			token, tokenErr := decoder.Token()
			if tokenErr == io.EOF {
				break
			}
			if tokenErr != nil {
				t.Fatalf("decode SVG page %d: %v", pageIndex+1, tokenErr)
			}
			element, ok := token.(xml.StartElement)
			if !ok || element.Name.Local != "image" {
				continue
			}
			imageCount++
			attributes := make(map[string]string)
			for _, attribute := range element.Attr {
				attributes[attribute.Name.Local] = attribute.Value
			}
			if !strings.HasPrefix(attributes["clip-path"], "url(#image-clip-") {
				t.Errorf("SVG page %d image clip-path = %q; want page-local image clip", pageIndex+1, attributes["clip-path"])
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attributes["href"], prefix) {
				t.Fatalf("SVG page %d image href = %q; want embedded PNG", pageIndex+1, attributes["href"])
			}
			payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(attributes["href"], prefix))
			if decodeErr != nil {
				t.Fatalf("decode SVG page %d image data: %v", pageIndex+1, decodeErr)
			}
			embedded, decodeErr := png.Decode(bytes.NewReader(payload))
			if decodeErr != nil {
				t.Fatalf("decode SVG page %d embedded PNG: %v", pageIndex+1, decodeErr)
			}
			svgPayloads[pageIndex] = payload
			for y := 0; y < embedded.Bounds().Dy(); y++ {
				for x := 0; x < embedded.Bounds().Dx(); x++ {
					pixel := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
					svgAlpha[pageIndex] = append(svgAlpha[pageIndex], pixel.A)
				}
			}
		}
		if imageCount != 1 {
			t.Fatalf("SVG page %d image count = %d; want 1", pageIndex+1, imageCount)
		}
	}
	if bytes.Equal(svgPayloads[0], svgPayloads[1]) {
		t.Error("SVG pages have identical embedded mask image payloads; want page-specific polarity/color samples")
	}
	if bytes.Equal(svgAlpha[0], svgAlpha[1]) {
		t.Error("SVG pages have identical embedded alpha masks; want opposite imagemask polarity")
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.Bytes()
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 4 {
		t.Fatalf("PDF image and soft-mask XObject count = %d; want 4", got)
	}
	if got := bytes.Count(pdf, []byte("/SMask ")); got != 2 {
		t.Fatalf("PDF soft-mask references = %d; want 2", got)
	}
	if got := bytes.Count(pdf, []byte("/Im1 Do")); got != 2 {
		t.Fatalf("PDF page-local image paints = %d; want 2", got)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(rgbStreams) != 2 || len(maskStreams) != 2 {
		t.Fatalf("PDF RGB/soft-mask streams = %d/%d; want 2/2", len(rgbStreams), len(maskStreams))
	}
	if bytes.Equal(maskStreams[0], maskStreams[1]) {
		t.Errorf("PDF page-local soft masks are identical: %v", maskStreams[0])
	}
	if !bytes.Equal(maskStreams[0], []byte{255, 0, 0, 255}) {
		t.Errorf("PDF first page alpha samples = %v; want [255 0 0 255]", maskStreams[0])
	}
	if !bytes.Equal(maskStreams[1], []byte{0, 255, 255, 0}) {
		t.Errorf("PDF second page alpha samples = %v; want [0 255 255 0]", maskStreams[1])
	}
	if bytes.Equal(rgbStreams[0], rgbStreams[1]) {
		t.Errorf("PDF page-local RGB image streams are identical: %v", rgbStreams[0])
	}

	// Reordered page selection must keep each page's sheared image, clip,
	// RGB payload, and opposite-polarity soft mask paired with that page.
	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection(2,1): %v", err)
	}
	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 100, color.White, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection(2,1): %v", err)
	}
	selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection(2,1): %v", err)
	}
	if len(selectedPNG) != 2 || selectedPNGInfo.Pages != 2 ||
		len(selectedJPEG) != 2 || selectedJPEGInfo.Pages != 2 ||
		len(selectedSVG) != 2 || selectedSVGInfo.Pages != 2 {
		t.Fatalf("reordered selected page counts PNG=%d/%d JPEG=%d/%d SVG=%d/%d; want 2 each",
			len(selectedPNG), selectedPNGInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages,
			len(selectedSVG), selectedSVGInfo.Pages)
	}
	for outputIndex, sourceIndex := range []int{1, 0} {
		if !bytes.Equal(selectedPNG[outputIndex], pngPages[sourceIndex]) {
			t.Errorf("selected PNG page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
		if !bytes.Equal(selectedJPEG[outputIndex], jpegPages[sourceIndex]) {
			t.Errorf("selected JPEG page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
		if !bytes.Equal(selectedSVG[outputIndex], svgPages[sourceIndex]) {
			t.Errorf("selected SVG page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
	}

	// A single-page selection must retain the same device origin and mask
	// sampling as the corresponding page in a full-document render.
	singlePNG, _, err := RenderPNGPageSelection(source, Options{}, "2")
	if err != nil { t.Fatalf("RenderPNGPageSelection(2): %v", err) }
	singleJPEG, _, err := RenderJPEGPageSelection(source, 100, color.White, Options{}, "2")
	if err != nil { t.Fatalf("RenderJPEGPageSelection(2): %v", err) }
	if len(singlePNG) != 1 || !bytes.Equal(singlePNG[0], pngPages[1]) {
		t.Error("single selected PNG page 2 does not match full-render page 2")
	}
	if len(singleJPEG) != 1 || !bytes.Equal(singleJPEG[0], jpegPages[1]) {
		t.Error("single selected JPEG page 2 does not match full-render page 2")
	}

	var selectedPDF bytes.Buffer
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(2,1): %v", err)
	}
	selectedPDFBytes := selectedPDF.Bytes()
	if selectedPDFInfo.Pages != 2 || bytes.Count(selectedPDFBytes, []byte("/Subtype /Image")) != 4 ||
		bytes.Count(selectedPDFBytes, []byte("/SMask ")) != 2 {
		t.Fatalf("reordered PDF pages/resources = %d/%d images/%d soft masks; want 2/4/2",
			selectedPDFInfo.Pages, bytes.Count(selectedPDFBytes, []byte("/Subtype /Image")),
			bytes.Count(selectedPDFBytes, []byte("/SMask ")))
	}
	selectedRGB := decodePDFFlateImageStreams(t, selectedPDFBytes, "/DeviceRGB")
	selectedMasks := decodePDFFlateImageStreams(t, selectedPDFBytes, "/DeviceGray")
	if len(selectedRGB) != 2 || len(selectedMasks) != 2 {
		t.Fatalf("reordered PDF RGB/soft-mask streams = %d/%d; want 2/2", len(selectedRGB), len(selectedMasks))
	}
	for outputIndex, sourceIndex := range []int{1, 0} {
		if !bytes.Equal(selectedRGB[outputIndex], rgbStreams[sourceIndex]) {
			t.Errorf("selected PDF RGB stream %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
		if !bytes.Equal(selectedMasks[outputIndex], maskStreams[sourceIndex]) {
			t.Errorf("selected PDF soft-mask stream %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
		selectedContent := pdfPageContentForSelectionTest(t, selectedPDFBytes, 3+2*outputIndex)
		fullContent := pdfPageContentForSelectionTest(t, pdf, 3+2*sourceIndex)
		if !bytes.Equal(selectedContent, fullContent) {
			t.Errorf("selected PDF page content %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
		}
	}
}

func TestRenderEPSRotatedChunkyColorImageSamplesAcrossBackends(t *testing.T) {
	// A quarter-turn makes the raster's device-space pixel order differ
	// from the source-order image resource embedded by SVG and PDF.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 2 2\n" +
		"2 2 8 [0 -1 1 0 0 2] <ff000000ff000000ffffff00> false 3 colorimage\n%%EOF\n")
	sourceRows := [][]color.NRGBA{
		{{R: 255, A: 255}, {G: 255, A: 255}},
		{{B: 255, A: 255}, {R: 255, G: 255, A: 255}},
	}
	// For this 90-degree image matrix, source (x,y) maps to raster
	// (1-y, 1-x) after the renderer's page-coordinate normalization.
	rasterPositions := [][2]int{{1, 1}, {1, 0}, {0, 1}, {0, 0}}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG(rotated chunky colorimage): %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode rotated PNG: %v", err)
	}
	if got := raster.Bounds().Size(); got != image.Pt(2, 2) {
		t.Fatalf("rotated PNG bounds = %v; want 2x2", got)
	}
	index := 0
	for y, row := range sourceRows {
		for x, want := range row {
			position := rasterPositions[index]
			got := color.NRGBAModel.Convert(raster.At(position[0], position[1])).(color.NRGBA)
			if got != want {
				t.Errorf("PNG rotated source pixel (%d,%d) at device (%d,%d) = %+v; want %+v",
					x, y, position[0], position[1], got, want)
			}
			index++
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(rotated chunky colorimage): %v", err)
	}
	var document svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &document); err != nil {
		t.Fatalf("decode rotated SVG: %v", err)
	}
	if len(document.Images) != 1 {
		t.Fatalf("rotated SVG image count = %d; want 1: %s", len(document.Images), svgOutput.String())
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(document.Images[0].Href, prefix) {
		t.Fatalf("rotated SVG image href = %q; want embedded PNG", document.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode rotated SVG image data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode rotated SVG image: %v", err)
	}
	if got := embedded.Bounds().Size(); got != image.Pt(2, 2) {
		t.Fatalf("SVG embedded bounds = %v; want 2x2", got)
	}
	for y, row := range sourceRows {
		for x, want := range row {
			got := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if got != want {
				t.Errorf("SVG source-order pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(rotated chunky colorimage): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB stream count = %d; want 1", len(pdfSamples))
	}
	var wantSamples []byte
	for _, row := range sourceRows {
		for _, pixel := range row {
			wantSamples = append(wantSamples, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Errorf("PDF rotated RGB samples = %v; want source order %v", pdfSamples[0], wantSamples)
	}
}

func TestRenderEPSReflectedChunkyRGBImageSamplesAcrossBackends(t *testing.T) {
	// A negative X scale reflects the image while preserving distinct source
	// colors, making source-order and affine-orientation errors observable.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 2 2\n" +
		"2 2 8 [-1 0 0 1 2 0] <ff000000ff000000ffffff00> false 3 colorimage\n%%EOF\n")
	wantSamples := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 255, 255, 0,
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG with reflected RGB image matrix: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode reflected RGB PNG: %v", err)
	}
	if got := raster.Bounds().Size(); got != image.Pt(2, 2) {
		t.Fatalf("reflected RGB PNG bounds = %v; want 2x2", got)
	}
	rasterColors := make(map[[3]uint8]struct{})
	for y := 0; y < raster.Bounds().Dy(); y++ {
		for x := 0; x < raster.Bounds().Dx(); x++ {
			pixel := color.RGBAModel.Convert(raster.At(x, y)).(color.RGBA)
			rasterColors[[3]uint8{pixel.R, pixel.G, pixel.B}] = struct{}{}
		}
	}
	if len(rasterColors) != 4 {
		t.Errorf("reflected RGB PNG contains %d distinct colors; want 4", len(rasterColors))
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with reflected RGB image matrix: %v", err)
	}
	var document svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &document); err != nil {
		t.Fatalf("decode reflected RGB SVG: %v", err)
	}
	if len(document.Images) != 1 {
		t.Fatalf("reflected RGB SVG image count = %d; want 1: %s", len(document.Images), svgOutput.String())
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(document.Images[0].Transform, "matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("parse reflected RGB SVG matrix (%d values, %v): %q", n, err, document.Images[0].Transform)
	}
	// ImageOperation.Matrix is already expressed in device coordinates.
	// The device's Y-axis inversion contributes one negative determinant, so
	// a reflected PostScript image matrix produces a positive SVG determinant.
	if determinant := svgMatrix[0]*svgMatrix[3] - svgMatrix[1]*svgMatrix[2]; determinant <= 0 {
		t.Errorf("reflected RGB SVG matrix determinant = %g; want positive device-space orientation", determinant)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(document.Images[0].Href, prefix) {
		t.Fatalf("reflected RGB SVG href = %q; want embedded PNG", document.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode reflected RGB SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode reflected RGB SVG image: %v", err)
	}
	var embeddedSamples []byte
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if pixel.A != 255 {
				t.Errorf("reflected SVG source pixel (%d,%d) alpha = %d; want opaque", x, y, pixel.A)
			}
			embeddedSamples = append(embeddedSamples, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(embeddedSamples, wantSamples) {
		t.Errorf("reflected SVG RGB source samples = %v; want %v", embeddedSamples, wantSamples)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with reflected RGB image matrix: %v", err)
	}
	pdfText := pdfOutput.String()
	if !strings.Contains(pdfText, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB") ||
		!strings.Contains(pdfText, "/Im1 Do") {
		t.Fatalf("reflected RGB PDF is missing its DeviceRGB image XObject or paint operation: %s", pdfText)
	}
	var pdfMatrices [][6]float64
	for _, line := range strings.Split(pdfText, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil && n == len(matrix) {
			pdfMatrices = append(pdfMatrices, matrix)
		}
	}
	if len(pdfMatrices) < 2 {
		t.Fatalf("reflected RGB PDF has %d matrices; want page and image matrices: %s", len(pdfMatrices), pdfText)
	}
	pdfImageMatrix := pdfMatrices[len(pdfMatrices)-1]
	// PDF receives the same device-space matrix, with image dimensions
	// applied to its basis vectors; the determinant therefore stays positive.
	if determinant := pdfImageMatrix[0]*pdfImageMatrix[3] - pdfImageMatrix[1]*pdfImageMatrix[2]; determinant <= 0 {
		t.Errorf("reflected RGB PDF image matrix determinant = %g; want positive device-space orientation", determinant)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 || !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Errorf("reflected PDF DeviceRGB samples = %v; want source order %v", pdfSamples, wantSamples)
	}
}


func TestRenderEPSReflectedShearedChunkyRGBImagePreservesClipAcrossBackends(t *testing.T) {
	// Keep the affine RGB image from the reflected/sheared sampling regression,
	// but clip it before painting. This verifies that source sample order and
	// the active user-space clip survive the same transform in every backend.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n" +
		"newpath 0 0 moveto 4 0 lineto 4 8 lineto 0 8 lineto closepath clip\n" +
		"2 2 8 [0.5 0.125 -0.25 -0.75 1 5] <ff000000ff000000ffffff00> false 3 colorimage\n%%EOF\n")
	wantSamples := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 255, 255, 0}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG reflected/sheared clipped RGB image: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode clipped RGB PNG: %v", err)
	}
	colors := make(map[[3]uint8]struct{})
	for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
		for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(raster.At(x, y)).(color.RGBA)
			colors[[3]uint8{pixel.R, pixel.G, pixel.B}] = struct{}{}
		}
	}
	if len(colors) < 2 {
		t.Errorf("clipped reflected/sheared PNG contains %d colors; want visible image detail", len(colors))
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected/sheared clipped RGB image: %v", err)
	}
	var document svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &document); err != nil {
		t.Fatalf("decode clipped RGB SVG: %v", err)
	}
	if len(document.Images) != 1 {
		t.Fatalf("clipped RGB SVG image count = %d; want 1", len(document.Images))
	}
	if !strings.Contains(document.Images[0].ClipPath, "image-clip-") {
		t.Errorf("clipped RGB SVG image clip reference = %q; want image clip path", document.Images[0].ClipPath)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(document.Images[0].Href, prefix) {
		t.Fatalf("clipped RGB SVG href = %q; want embedded PNG", document.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode clipped RGB SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode clipped RGB SVG image: %v", err)
	}
	var gotSamples []byte
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			gotSamples = append(gotSamples, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(gotSamples, wantSamples) {
		t.Errorf("clipped SVG RGB source samples = %v; want %v", gotSamples, wantSamples)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected/sheared clipped RGB image: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("clipped RGB PDF image paint operation is missing: %s", pdf)
	}
	if got := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n"); got == 0 {
		t.Fatalf("clipped RGB PDF has no clipping operation before image paint: %s", pdf[:paint])
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 || !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Errorf("clipped PDF DeviceRGB samples = %v; want source order %v", pdfSamples, wantSamples)
	}
}

func TestRenderEPSReflectedShearedNonUniformChunkyRGBImageSamplesAcrossBackends(t *testing.T) {
	// Combine reflection, shear, and non-uniform scale in one affine matrix.
	// Its negative determinant distinguishes the reflected orientation.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n" +
		"2 2 8 [0.5 0.125 -0.25 -0.75 1 5] <ff000000ff000000ffffff00> false 3 colorimage\n%%EOF\n")
	wantSamples := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 255, 255, 0,
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG with reflected sheared non-uniform RGB image matrix: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode reflected sheared RGB PNG: %v", err)
	}
	if raster.Bounds().Empty() {
		t.Fatal("reflected sheared RGB PNG has empty bounds")
	}
	rasterColors := make(map[[3]uint8]struct{})
	for y := raster.Bounds().Min.Y; y < raster.Bounds().Max.Y; y++ {
		for x := raster.Bounds().Min.X; x < raster.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(raster.At(x, y)).(color.RGBA)
			rasterColors[[3]uint8{pixel.R, pixel.G, pixel.B}] = struct{}{}
		}
	}
	if len(rasterColors) < 2 {
		t.Errorf("reflected sheared RGB PNG contains %d distinct colors; want image detail", len(rasterColors))
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with reflected sheared non-uniform RGB image matrix: %v", err)
	}
	var document svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &document); err != nil {
		t.Fatalf("decode reflected sheared RGB SVG: %v", err)
	}
	if len(document.Images) != 1 {
		t.Fatalf("reflected sheared RGB SVG image count = %d; want 1: %s", len(document.Images), svgOutput.String())
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(document.Images[0].Transform, "matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("parse reflected sheared RGB SVG matrix (%d values, %v): %q", n, err, document.Images[0].Transform)
	}
	// The PostScript-to-device Y-axis inversion contributes one negative
	// determinant. Combined with the source reflection, device-space output
	// has a positive determinant.
	if determinant := svgMatrix[0]*svgMatrix[3] - svgMatrix[1]*svgMatrix[2]; determinant <= 0 {
		t.Errorf("reflected sheared RGB SVG matrix determinant = %g; want positive device-space orientation", determinant)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(document.Images[0].Href, prefix) {
		t.Fatalf("reflected sheared RGB SVG href = %q; want embedded PNG", document.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode reflected sheared RGB SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode reflected sheared RGB SVG image: %v", err)
	}
	var embeddedSamples []byte
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if pixel.A != 255 {
				t.Errorf("reflected sheared SVG source pixel (%d,%d) alpha = %d; want opaque", x, y, pixel.A)
			}
			embeddedSamples = append(embeddedSamples, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(embeddedSamples, wantSamples) {
		t.Errorf("reflected sheared SVG RGB source samples = %v; want %v", embeddedSamples, wantSamples)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with reflected sheared non-uniform RGB image matrix: %v", err)
	}
	pdfText := pdfOutput.String()
	if !strings.Contains(pdfText, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB") ||
		!strings.Contains(pdfText, "/Im1 Do") {
		t.Fatalf("reflected sheared RGB PDF is missing its DeviceRGB image XObject or paint operation: %s", pdfText)
	}
	var pdfMatrices [][6]float64
	for _, line := range strings.Split(pdfText, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil && n == len(matrix) {
			pdfMatrices = append(pdfMatrices, matrix)
		}
	}
	if len(pdfMatrices) < 2 {
		t.Fatalf("reflected sheared RGB PDF has %d matrices; want page and image matrices: %s", len(pdfMatrices), pdfText)
	}
	pdfImageMatrix := pdfMatrices[len(pdfMatrices)-1]
	if determinant := pdfImageMatrix[0]*pdfImageMatrix[3] - pdfImageMatrix[1]*pdfImageMatrix[2]; determinant <= 0 {
		t.Errorf("reflected sheared RGB PDF image matrix determinant = %g; want positive device-space orientation", determinant)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 || !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Errorf("reflected sheared PDF DeviceRGB samples = %v; want source order %v", pdfSamples, wantSamples)
	}
}

func TestRenderEPSShearedNonUniformChunkyRGBImageSamplesAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 4 4\n" +
		"2 2 8 [2 0.5 1 3 0 0] <ff000000ff000000ffffff00> false 3 colorimage\n%%EOF\n")
	wantSamples := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 255, 255, 0,
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG with sheared non-uniform RGB image matrix: %v", err)
	}
	raster, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode sheared RGB PNG: %v", err)
	}
	if raster.Bounds().Empty() {
		t.Fatal("sheared RGB PNG has empty bounds")
	}
	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{}); err != nil {
		t.Fatalf("RenderJPEG with sheared non-uniform RGB image matrix: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode sheared RGB JPEG: %v", err)
	}
	if jpegImage.Bounds().Size() != raster.Bounds().Size() {
		t.Errorf("sheared RGB JPEG bounds = %v; PNG bounds = %v", jpegImage.Bounds(), raster.Bounds())
	}
	// This EPS deliberately renders into a 4x4 device grid. JPEG's
	// 8x8 DCT and 4:2:0 chroma subsampling make per-pixel comparison with
	// lossless PNG invalid at this scale; exact source-order samples are
	// asserted below for the lossless SVG and PDF image resources.
	jpegColors := make(map[[3]uint8]struct{})
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			jpegColors[[3]uint8{pixel.R, pixel.G, pixel.B}] = struct{}{}
		}
	}
	if len(jpegColors) < 2 {
		t.Errorf("sheared RGB JPEG contains %d distinct decoded colors; want image detail", len(jpegColors))
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with sheared non-uniform RGB image matrix: %v", err)
	}
	var document svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &document); err != nil {
		t.Fatalf("decode sheared RGB SVG: %v", err)
	}
	if len(document.Images) != 1 {
		t.Fatalf("sheared RGB SVG image count = %d; want 1: %s", len(document.Images), svgOutput.String())
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(document.Images[0].Transform, "matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("parse sheared RGB SVG matrix (%d values, %v): %q", n, err, document.Images[0].Transform)
	}
	wantSVG := [6]float64{6.0 / 11, 1.0 / 11, -2.0 / 11, -4.0 / 11, 0, 4}
	for i, want := range wantSVG {
		if math.Abs(svgMatrix[i]-want) > 1e-8 {
			t.Errorf("sheared RGB SVG matrix = %v; want %v (component %d)", svgMatrix, wantSVG, i)
		}
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(document.Images[0].Href, prefix) {
		t.Fatalf("sheared RGB SVG href = %q; want embedded PNG", document.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(document.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode sheared RGB SVG data: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode sheared RGB SVG image: %v", err)
	}
	var embeddedSamples []byte
	for y := 0; y < embedded.Bounds().Dy(); y++ {
		for x := 0; x < embedded.Bounds().Dx(); x++ {
			pixel := color.NRGBAModel.Convert(embedded.At(x, y)).(color.NRGBA)
			if pixel.A != 255 {
				t.Errorf("sheared SVG source pixel (%d,%d) alpha = %d; want opaque", x, y, pixel.A)
			}
			embeddedSamples = append(embeddedSamples, pixel.R, pixel.G, pixel.B)
		}
	}
	if !bytes.Equal(embeddedSamples, wantSamples) {
		t.Errorf("sheared SVG RGB source samples = %v; want %v", embeddedSamples, wantSamples)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with sheared non-uniform RGB image matrix: %v", err)
	}
	pdfText := pdfOutput.String()
	if !strings.Contains(pdfText, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB") ||
		!strings.Contains(pdfText, "/Im1 Do") {
		t.Fatalf("sheared RGB PDF is missing its DeviceRGB image XObject or paint operation: %s", pdfText)
	}
	var pdfMatrices [][6]float64
	for _, line := range strings.Split(pdfText, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil && n == len(matrix) {
			pdfMatrices = append(pdfMatrices, matrix)
		}
	}
	if len(pdfMatrices) < 2 {
		t.Fatalf("sheared RGB PDF has %d matrices; want page and image matrices: %s", len(pdfMatrices), pdfText)
	}
	wantPDF := [6]float64{12.0 / 11, 2.0 / 11, -4.0 / 11, -8.0 / 11, 0, 4}
	for i, want := range wantPDF {
		if math.Abs(pdfMatrices[len(pdfMatrices)-1][i]-want) > 1e-6 {
			t.Errorf("sheared RGB PDF image matrix = %v; want %v (component %d)", pdfMatrices[len(pdfMatrices)-1], wantPDF, i)
		}
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 || !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Errorf("sheared PDF DeviceRGB samples = %v; want source order %v", pdfSamples, wantSamples)
	}
}

func TestRenderEPSAsymmetricImageMatrixAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 2 2\n" +
		"2 2 8 [0 -1 1 0 0 2] <0a50a0f0> image\n%%EOF\n")

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	rasterImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	want := [][]uint8{{240, 80}, {160, 10}}
	for y := range want {
		for x, sample := range want[y] {
			got := color.RGBAModel.Convert(rasterImage.At(x, y)).(color.RGBA)
			if got.R != sample || got.G != sample || got.B != sample || got.A != 255 {
				t.Errorf("PNG pixel (%d,%d) = %+v; want opaque gray %d", x, y, got, sample)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	// Compare affine components numerically: IEEE-754 positive and negative zero are equivalent.
	var svgMatrix [6]float64
	if _, err := fmt.Sscanf(svgDocument.Images[0].Transform,
		"matrix(%f %f %f %f %f %f)",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2],
		&svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil {
		t.Fatalf("parse SVG image transform %q: %v", svgDocument.Images[0].Transform, err)
	}
	wantSVGMatrix := [6]float64{0, -1, -1, 0, 2, 2}
	for i, want := range wantSVGMatrix {
		if math.Abs(svgMatrix[i]-want) > 1e-9 {
			t.Fatalf("SVG image transform = %v; want %v (component %d)", svgMatrix, wantSVGMatrix, i)
		}
	}
	const dataPrefix = "data:image/png;base64,"
	href := svgDocument.Images[0].Href
	if !strings.HasPrefix(href, dataPrefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, dataPrefix))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	embedded, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded PNG image: %v", err)
	}
	// The embedded PNG is the untransformed image resource. The affine
	// matrix above rotates it on the SVG page, so its samples retain source order.
	for y, row := range [][]uint8{{10, 80}, {160, 240}} {
		for x, sample := range row {
			got := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
			if got.R != sample || got.A != 255 {
				t.Errorf("embedded SVG source pixel (%d,%d) = %+v; want %d", x, y, got, sample)
			}
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdfText := pdfOutput.String()
	if !strings.Contains(pdfText, "/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray") ||
		!strings.Contains(pdfText, "/Im1 Do") {
		t.Fatalf("PDF grayscale image is missing its painted DeviceGray XObject: %s", pdfText)
	}
	grayStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(grayStreams) != 1 {
		t.Fatalf("PDF DeviceGray image streams = %d; want 1", len(grayStreams))
	}
	wantGray := []byte{10, 80, 160, 240}
	if !bytes.Equal(grayStreams[0], wantGray) {
		t.Fatalf("PDF DeviceGray samples = %v; want %v", grayStreams[0], wantGray)
	}
	if strings.Contains(pdfText, "/SMask ") {
		t.Fatalf("opaque PostScript image unexpectedly emitted a soft-mask resource: %s", pdfText)
	}
	var matrices [][6]float64
	for _, line := range strings.Split(pdfOutput.String(), "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if _, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err == nil {
			matrices = append(matrices, matrix)
		}
	}
	if len(matrices) < 2 {
		t.Fatalf("PDF has %d transformation matrices; want page and image matrices: %s", len(matrices), pdfOutput.String())
	}
	assertMatrix := func(got, expected [6]float64, label string) {
		t.Helper()
		for i := range expected {
			if math.Abs(got[i]-expected[i]) > 1e-6 {
				t.Errorf("PDF %s matrix = %v; want %v", label, got, expected)
				return
			}
		}
	}
	assertMatrix(matrices[0], [6]float64{1, 0, 0, -1, 0, 2}, "page")
	assertMatrix(matrices[1], [6]float64{0, -2, -2, 0, 2, 2}, "image")
}

// Spaced text is recorded per glyph by the graphics state. Both vector
// backends must serialize those origins rather than collapsing the run and
// losing the PostScript character displacement.
// FontMatrix translation is part of the glyph origin, not the text advance.
// Verify that the VM font dictionary carries it through both vector backends.
func TestRenderVectorBackendsPreserveFontMatrixTranslation(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0 0 0.001 0.002 0.003] put 10 scalefont setfont 10 20 moveto (A) show\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with translated FontMatrix: %v", err)
	}
	svg := svgOutput.String()
	transformStart := strings.Index(svg, `transform="matrix(`)
	if transformStart < 0 {
		t.Fatalf("SVG text transform missing: %s", svg)
	}
	matrixText := svg[transformStart+len(`transform="matrix(`):]
	matrixEnd := strings.Index(matrixText, `)"`)
	if matrixEnd < 0 {
		t.Fatalf("SVG text transform is unterminated: %s", svg)
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(matrixText[:matrixEnd], "%f %f %f %f %f %f",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("could not parse SVG text transform (%d values, %v): %s", n, err, svg)
	}
	wantSVGMatrix := [6]float64{0.01, 0, 0, 0.01, 10.02, 79.97}
	for i := range wantSVGMatrix {
		if math.Abs(svgMatrix[i]-wantSVGMatrix[i]) > 1e-6 {
			t.Fatalf("SVG text transform = %v; want %v: %s", svgMatrix, wantSVGMatrix, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with translated FontMatrix: %v", err)
	}
	pdf := pdfOutput.String()
	if !strings.Contains(pdf, "10.020000 79.970000 Tm") {
		t.Fatalf("PDF did not preserve FontMatrix translation in text matrix: %s", pdf)
	}
	if !strings.Contains(pdf, "<41> Tj") {
		t.Fatalf("PDF text bytes missing after translated FontMatrix: %s", pdf)
	}
}

// A non-uniform, sheared CTM must compose with the font matrix in both
// vector backends without dropping either off-diagonal component.
// FontMatrix shear, non-uniform scale, translation, and the user CTM must
// compose into one consistent text basis and glyph origin in both backends.
func TestRenderVectorBackendsComposeTranslatedNonOrthogonalFontMatrixWithCTM(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont [2 0.5 0.25 3 4 6] concat 10 20 moveto (A) show\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with composed FontMatrix and CTM: %v", err)
	}
	svg := svgOutput.String()
	svgStart := strings.Index(svg, `transform="matrix(`)
	if svgStart < 0 {
		t.Fatalf("SVG text transform missing: %s", svg)
	}
	svgValues := svg[svgStart+len(`transform="matrix(`):]
	svgEnd := strings.Index(svgValues, `)"`)
	if svgEnd < 0 {
		t.Fatalf("SVG text transform is unterminated: %s", svg)
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(svgValues[:svgEnd], "%f %f %f %f %f %f",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("could not parse SVG text matrix (%d values, %v): %s", n, err, svg)
	}
	wantSVG := [6]float64{0.0205, -0.011, -0.0085, 0.0315, 29.0475, 28.9}
	for i := range wantSVG {
		if math.Abs(svgMatrix[i]-wantSVG[i]) > 1e-6 {
			t.Errorf("SVG composed text matrix component %d = %.9f; want %.9f (full matrix %v)", i, svgMatrix[i], wantSVG[i], svgMatrix)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with composed FontMatrix and CTM: %v", err)
	}
	pdf := pdfOutput.String()
	marker := strings.Index(pdf, " Tm\n")
	if marker < 0 {
		t.Fatalf("PDF text matrix missing: %s", pdf)
	}
	lineStart := strings.LastIndex(pdf[:marker], "\n")
	if lineStart < 0 {
		lineStart = 0
	}
	line := strings.TrimSpace(pdf[lineStart:marker])
	var pdfMatrix [6]float64
	if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f",
		&pdfMatrix[0], &pdfMatrix[1], &pdfMatrix[2], &pdfMatrix[3], &pdfMatrix[4], &pdfMatrix[5]); err != nil || n != len(pdfMatrix) {
		t.Fatalf("could not parse PDF text matrix (%d values, %v): %s", n, err, pdf)
	}
	wantPDF := [6]float64{0.0205, -0.011, 0.0085, -0.0315, 29.0475, 28.9}
	for i := range wantPDF {
		if math.Abs(pdfMatrix[i]-wantPDF[i]) > 1e-6 {
			t.Errorf("PDF composed text matrix component %d = %.9f; want %.9f (full matrix %v)", i, pdfMatrix[i], wantPDF[i], pdfMatrix)
		}
	}
}

// Reflections in the user CTM must preserve the sign of each glyph-basis
// axis and apply the page Y inversion only in the backend coordinate mapping.
func TestRenderVectorBackendsPreserveReflectedTextMatrixAxes(t *testing.T) {
	tests := []struct {
		name      string
		ctm       string
		svg, pdf  [6]float64
	}{
		{
			name: "reflect_x",
			ctm:  "[-2 0 0 3 40 5] concat",
			svg:  [6]float64{-0.02, 0, 0, 0.03, 20, 35},
			pdf:  [6]float64{-0.02, 0, 0, -0.03, 20, 35},
		},
		{
			name: "reflect_y",
			ctm:  "[2 0 0 -3 0 95] concat",
			svg:  [6]float64{0.02, 0, 0, -0.03, 20, 65},
			pdf:  [6]float64{0.02, 0, 0, 0.03, 20, 65},
		},
	}
	assertMatrix := func(t *testing.T, backend, output string, want [6]float64) {
		t.Helper()
		var marker, values string
		if backend == "SVG" {
			marker = "transform=\"matrix("
			index := strings.Index(output, marker)
			if index < 0 {
				t.Fatalf("SVG text transform missing: %s", output)
			}
			values = output[index+len(marker):]
		} else {
			index := strings.LastIndex(output, " Tm")
			if index < 0 {
				t.Fatalf("PDF text matrix missing: %s", output)
			}
			lineStart := strings.LastIndex(output[:index], "\n") + 1
			values = output[lineStart:index]
		}
		var got [6]float64
		if n, err := fmt.Sscanf(values, "%f %f %f %f %f %f", &got[0], &got[1], &got[2], &got[3], &got[4], &got[5]); err != nil || n != len(got) {
			t.Fatalf("%s text matrix parse failed (%d values, %v): %q", backend, n, err, values)
		}
		for i := range want {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Errorf("%s text matrix component %d = %.9f, want %.9f", backend, i, got[i], want[i])
			}
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 100 100\n/Helvetica findfont 10 scalefont setfont %s 10 20 moveto (A) show\n%%%%EOF\n", tt.ctm))

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			assertMatrix(t, "SVG", svgOutput.String(), tt.svg)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			assertMatrix(t, "PDF", pdfOutput.String(), tt.pdf)
			if !strings.Contains(pdfOutput.String(), "<41> Tj") {
				t.Errorf("PDF reflected text glyph missing: %s", pdfOutput.String())
			}
		})
	}
}

// A reflected, sheared user CTM must compose with a translated,
// non-orthogonal FontMatrix identically in the SVG and PDF backends.
func TestRenderVectorBackendsComposeReflectedShearedFontMatrix(t *testing.T) {
	fontSetup := "/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont "
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
		fontSetup + "[-2 0.5 0.25 3 40 5] concat 10 20 moveto (A) show\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with reflected sheared FontMatrix: %v", err)
	}
	svg := svgOutput.String()
	svgMarker := strings.Index(svg, "transform=\"matrix(")
	if svgMarker < 0 {
		t.Fatalf("SVG text transform missing: %s", svg)
	}
	svgValues := svg[svgMarker+len("transform=\"matrix("):]
	svgEnd := strings.Index(svgValues, ")")
	if svgEnd < 0 {
		t.Fatalf("SVG text transform is unterminated: %s", svg)
	}
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(svgValues[:svgEnd], "%f %f %f %f %f %f",
		&svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("could not parse SVG reflected text matrix (%d values, %v): %s", n, err, svg)
	}
	wantSVG := [6]float64{-0.0195, -0.011, 0.0035, 0.0315, 24.9675, 29.9}
	for i := range wantSVG {
		if math.Abs(svgMatrix[i]-wantSVG[i]) > 1e-6 {
			t.Errorf("SVG reflected FontMatrix component %d = %.9f; want %.9f (full matrix %v)", i, svgMatrix[i], wantSVG[i], svgMatrix)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with reflected sheared FontMatrix: %v", err)
	}
	pdf := pdfOutput.String()
	pdfMarker := strings.Index(pdf, " Tm\n")
	if pdfMarker < 0 {
		t.Fatalf("PDF text matrix missing: %s", pdf)
	}
	lineStart := strings.LastIndex(pdf[:pdfMarker], "\n")
	if lineStart < 0 {
		lineStart = 0
	}
	line := strings.TrimSpace(pdf[lineStart:pdfMarker])
	var pdfMatrix [6]float64
	if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f",
		&pdfMatrix[0], &pdfMatrix[1], &pdfMatrix[2], &pdfMatrix[3], &pdfMatrix[4], &pdfMatrix[5]); err != nil || n != len(pdfMatrix) {
		t.Fatalf("could not parse PDF reflected text matrix (%d values, %v): %s", n, err, pdf)
	}
	wantPDF := [6]float64{-0.0195, -0.011, -0.0035, -0.0315, 24.9675, 29.9}
	for i := range wantPDF {
		if math.Abs(pdfMatrix[i]-wantPDF[i]) > 1e-6 {
			t.Errorf("PDF reflected FontMatrix component %d = %.9f; want %.9f (full matrix %v)", i, pdfMatrix[i], wantPDF[i], pdfMatrix)
		}
	}
	if !strings.Contains(pdf, "<41> Tj") {
		t.Errorf("PDF reflected FontMatrix glyph missing: %s", pdf)
	}
}

// ashow must retain each glyph's independent origin when a translated,
// reflected and sheared FontMatrix is composed with the user CTM.
func TestRenderVectorBackendsPreserveAShowOriginsWithReflectedFontMatrix(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
		"/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont " +
		"[-2 0.5 0.25 3 40 5] concat 10 20 moveto 1 2 (AB) ashow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected FontMatrix ashow: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 2 || !strings.Contains(svg, ">A</text>") || !strings.Contains(svg, ">B</text>") {
		t.Fatalf("SVG did not preserve both ashow glyphs: %s", svg)
	}
	if !strings.Contains(svg, "matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 24.967500000 29.900000000)") {
		t.Errorf("SVG ashow first glyph origin or basis is incorrect: %s", svg)
	}

	// The second origin includes the transformed Helvetica A advance and the
	// ashow displacement (1,2) under the reflected/sheared user CTM.
	if !strings.Contains(svg, "matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 10.461000000 16.063000000)") {
		t.Errorf("SVG ashow second glyph origin is incorrect: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected FontMatrix ashow: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, " Tm\n") != 2 || !strings.Contains(pdf, "<41> Tj") || !strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("PDF did not preserve both ashow glyphs and origins: %s", pdf)
	}
	if !strings.Contains(pdf, "-0.019500 -0.011000 -0.003500 -0.031500 24.967500 29.900000 Tm") {
		t.Errorf("PDF ashow first glyph origin or basis is incorrect: %s", pdf)
	}

	if !strings.Contains(pdf, "-0.019500 -0.011000 -0.003500 -0.031500 10.461000 16.063000 Tm") {
		t.Errorf("PDF ashow second glyph origin is incorrect: %s", pdf)
	}
}

func TestRenderVectorBackendsComposeShearedNonUniformTextMatrix(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont 10 scalefont setfont [2 0.5 0.25 3 4 6] concat 10 20 moveto (A) show\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with sheared non-uniform CTM: %v", err)
	}
	svg := svgOutput.String()
	transformStart := strings.Index(svg, `transform="matrix(`)
	if transformStart < 0 { t.Fatalf("SVG text transform missing: %s", svg) }
	matrixText := svg[transformStart+len(`transform="matrix(`):]
	matrixEnd := strings.Index(matrixText, `)"`)
	if matrixEnd < 0 { t.Fatalf("SVG text transform is unterminated: %s", svg) }
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(matrixText[:matrixEnd], "%f %f %f %f %f %f", &svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("could not parse SVG text transform (%d values, %v): %s", n, err, svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with sheared non-uniform CTM: %v", err)
	}
	pdf := pdfOutput.String()
	marker := strings.Index(pdf, " Tm\n")
	if marker < 0 { t.Fatalf("PDF text matrix missing: %s", pdf) }
	lineStart := strings.LastIndex(pdf[:marker], "\n")
	if lineStart < 0 { lineStart = 0 }
	line := strings.TrimSpace(pdf[lineStart:marker])
	var pdfMatrix [6]float64
	if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f", &pdfMatrix[0], &pdfMatrix[1], &pdfMatrix[2], &pdfMatrix[3], &pdfMatrix[4], &pdfMatrix[5]); err != nil || n != len(pdfMatrix) {
		t.Fatalf("could not parse PDF text matrix (%d values, %v): %s", n, err, pdf)
	}

	// The parser stores the CTM in device coordinates, so its second
	// matrix row (B and D) is negated. SVG additionally negates C and D
	// when mapping the glyph basis to SVG's Y-down text coordinate system.
	wantPDF := [4]float64{0.02, -0.005, 0.0025, -0.03}
	wantSVG := [4]float64{0.02, -0.005, -0.0025, 0.03}
	for i := range wantPDF {
		if math.Abs(svgMatrix[i]-wantSVG[i]) > 1e-6 { t.Errorf("SVG text matrix component %d = %.9f; want %.9f", i, svgMatrix[i], wantSVG[i]) }
		if math.Abs(pdfMatrix[i]-wantPDF[i]) > 1e-6 { t.Errorf("PDF text matrix component %d = %.9f; want %.9f", i, pdfMatrix[i], wantPDF[i]) }
	}
}
// Nested gsave/grestore must preserve the matrix and device-space origin of
// each text run when serialized by both vector backends.
func TestRenderVectorBackendsPreserveTextAcrossNestedGraphicsStateRestore(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 100
/Helvetica findfont 10 scalefont setfont
5 20 moveto
gsave
2 2 scale
gsave
[1 0.5 0.25 3 10 -4] setmatrix
(A) show
grestore
/Helvetica findfont 10 scalefont setfont
(B) show
grestore
/Helvetica findfont 10 scalefont setfont
(C) show
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with nested graphics-state restores: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<text "); got != 3 {
		t.Fatalf("SVG text element count = %d; want 3: %s", got, svg)
	}
	for _, glyph := range []string{">A</text>", ">B</text>", ">C</text>"} {
		if !strings.Contains(svg, glyph) {
			t.Errorf("SVG output is missing text run %q: %s", glyph, svg)
		}
	}
	if got := strings.Count(svg, `transform="matrix(`); got != 3 {
		t.Fatalf("SVG text matrix count = %d; want 3: %s", got, svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with nested graphics-state restores: %v", err)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, " Tm\n"); got != 3 {
		t.Fatalf("PDF text matrix count = %d; want 3: %s", got, pdf)
	}
	for _, glyph := range []string{"<41> Tj", "<42> Tj", "<43> Tj"} {
		if !strings.Contains(pdf, glyph) {
			t.Errorf("PDF output is missing text run %q: %s", glyph, pdf)
		}
	}
}

// A quarter-turn CTM must rotate the text basis in both vector backends.
func TestRenderVectorBackendsPreserveRotatedTextBasis(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont 10 scalefont setfont [0 1 -1 0 40 0] concat 10 20 moveto (A) show\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG with rotated CTM: %v", err) }
	svg := svgOutput.String()
	start := strings.Index(svg, `transform="matrix(`)
	if start < 0 { t.Fatalf("SVG text transform missing: %s", svg) }
	values := svg[start+len(`transform="matrix(`):]
	end := strings.Index(values, `)"`)
	if end < 0 { t.Fatalf("SVG text transform is unterminated: %s", svg) }
	var svgMatrix [6]float64
	if n, err := fmt.Sscanf(values[:end], "%f %f %f %f %f %f", &svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) { t.Fatalf("could not parse SVG text matrix (%d values, %v): %s", n, err, svg) }

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF with rotated CTM: %v", err) }
	pdf := pdfOutput.String()
	marker := strings.Index(pdf, " Tm\n")
	if marker < 0 { t.Fatalf("PDF text matrix missing: %s", pdf) }
	lineStart := strings.LastIndex(pdf[:marker], "\n")
	if lineStart < 0 { lineStart = 0 }
	line := strings.TrimSpace(pdf[lineStart:marker])
	var pdfMatrix [6]float64
	if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f", &pdfMatrix[0], &pdfMatrix[1], &pdfMatrix[2], &pdfMatrix[3], &pdfMatrix[4], &pdfMatrix[5]); err != nil || n != len(pdfMatrix) { t.Fatalf("could not parse PDF text matrix (%d values, %v): %s", n, err, pdf) }

	wantPDF := [4]float64{0, -0.01, -0.01, 0}
	wantSVG := [4]float64{0, -0.01, 0.01, 0}
	for i := range wantPDF {
		if math.Abs(svgMatrix[i]-wantSVG[i]) > 1e-6 { t.Errorf("SVG rotated matrix component %d = %.9f; want %.9f", i, svgMatrix[i], wantSVG[i]) }
		if math.Abs(pdfMatrix[i]-wantPDF[i]) > 1e-6 { t.Errorf("PDF rotated matrix component %d = %.9f; want %.9f", i, pdfMatrix[i], wantPDF[i]) }
	}
	if math.Abs(svgMatrix[4]-pdfMatrix[4]) > 1e-6 || math.Abs(svgMatrix[5]-pdfMatrix[5]) > 1e-6 {
		t.Errorf("SVG/PDF rotated text origins differ: SVG (%f, %f), PDF (%f, %f)", svgMatrix[4], svgMatrix[5], pdfMatrix[4], pdfMatrix[5])
	}
}
func TestRenderVectorBackendsPreserveAShowGlyphOrigins(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont 10 scalefont setfont 10 20 moveto 2 2 (AB) ashow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 2 {
		t.Fatalf("SVG text element count = %d; want one per glyph: %s", strings.Count(svg, "<text "), svg)
	}
	for _, fragment := range []string{
		">A</text>",
		">B</text>",
		"matrix(0.010000000 0.000000000 -0.000000000 0.010000000 10.000000000 80.000000000)",
		"matrix(0.010000000 0.000000000 -0.000000000 0.010000000 18.670000000 78.000000000)",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG spaced text missing %q: %s", fragment, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, "BT\n/F1 1000 Tf") != 2 {
		t.Fatalf("PDF text object count = %d; want one per glyph: %s", strings.Count(pdf, "BT\n/F1 1000 Tf"), pdf)
	}
	for _, fragment := range []string{
		"<41> Tj",
		"<42> Tj",
		"10.000000 80.000000 Tm",
		"18.670000 78.000000 Tm",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF spaced text missing %q: %s", fragment, pdf)
		}
	}
}

// Widthshow applies its extra displacement only after matching character
// codes. The vector backends must retain the resulting per-glyph origins.
func TestRenderVectorBackendsPreserveAShowOriginsUnderShearedCTM(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n[2 3 4 5 10 20] concat\n/Helvetica findfont 10 scalefont setfont\n1 2 moveto 1 2 (AB) ashow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with sheared CTM: %v", err)
	}
	svg := svgOutput.String()
	for _, fragment := range []string{
		"matrix(0.020000000 -0.030000000 -0.040000000 0.050000000 20.000000000 67.000000000)",
		"matrix(0.020000000 -0.030000000 -0.040000000 0.050000000 43.340000000 33.990000000)",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG sheared ashow output missing %q: %s", fragment, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with sheared CTM: %v", err)
	}
	pdf := pdfOutput.String()
	for _, fragment := range []string{
		"0.020000 -0.030000 0.040000 -0.050000 20.000000 67.000000 Tm",
		"0.020000 -0.030000 0.040000 -0.050000 43.340000 33.990000 Tm",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF sheared ashow output missing %q: %s", fragment, pdf)
		}
	}
}


func TestRenderVectorBackendsPreserveWidthShowOriginsWithReflectedShearedCTM(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
		"/Helvetica findfont 10 scalefont setfont [-2 0.5 0.25 3 40 5] concat " +
		"10 20 moveto 3 2 65 (ABA) widthshow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	svg := svgOutput.String()
	svgTransforms := make([][6]float64, 0, 3)
	for remaining := svg; ; {
		const marker = "transform=\"matrix("
		index := strings.Index(remaining, marker)
		if index < 0 {
			break
		}
		values := remaining[index+len(marker):]
		end := strings.IndexByte(values, ')')
		if end < 0 {
			t.Fatalf("unterminated SVG text matrix: %s", remaining)
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(values[:end], "%f %f %f %f %f %f",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err != nil || n != len(matrix) {
			t.Fatalf("parse SVG text matrix (%d values, %v): %q", n, err, values[:end])
		}
		svgTransforms = append(svgTransforms, matrix)
		remaining = values[end+1:]
	}
	wantSVG := [][6]float64{
		{-0.02, -0.005, -0.0025, 0.03, 25, 30},
		{-0.02, -0.005, -0.0025, 0.03, 6.16, 19.165},
		{-0.02, -0.005, -0.0025, 0.03, -7.18, 15.83},
	}
	if len(svgTransforms) != len(wantSVG) {
		t.Fatalf("SVG text matrix count = %d, want %d: %s", len(svgTransforms), len(wantSVG), svg)
	}
	for i := range wantSVG {
		for j := range wantSVG[i] {
			if math.Abs(svgTransforms[i][j]-wantSVG[i][j]) > 1e-6 {
				t.Errorf("SVG glyph %d matrix component %d = %.9f, want %.9f",
					i, j, svgTransforms[i][j], wantSVG[i][j])
			}
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	pdfMatrices := make([][6]float64, 0, 3)
	for remaining := pdf; ; {
		index := strings.Index(remaining, " Tm")
		if index < 0 {
			break
		}
		lineStart := strings.LastIndex(remaining[:index], "\n") + 1
		values := remaining[lineStart:index]
		var matrix [6]float64
		if n, err := fmt.Sscanf(values, "%f %f %f %f %f %f",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err != nil || n != len(matrix) {
			t.Fatalf("parse PDF text matrix (%d values, %v): %q", n, err, values)
		}
		pdfMatrices = append(pdfMatrices, matrix)
		remaining = remaining[index+len(" Tm"):]
	}
	wantPDF := [][6]float64{
		{-0.02, -0.005, 0.0025, -0.03, 25, 30},
		{-0.02, -0.005, 0.0025, -0.03, 6.16, 19.165},
		{-0.02, -0.005, 0.0025, -0.03, -7.18, 15.83},
	}
	if len(pdfMatrices) != len(wantPDF) {
		t.Fatalf("PDF text matrix count = %d, want %d: %s", len(pdfMatrices), len(wantPDF), pdf)
	}
	for i := range wantPDF {
		for j := range wantPDF[i] {
			if math.Abs(pdfMatrices[i][j]-wantPDF[i][j]) > 1e-6 {
				t.Errorf("PDF glyph %d matrix component %d = %.9f, want %.9f",
					i, j, pdfMatrices[i][j], wantPDF[i][j])
			}
		}
	}
	if strings.Count(svg, "<text ") != 3 || strings.Count(pdf, " Tj") != 3 {
		t.Errorf("widthshow should emit three glyphs (SVG=%d, PDF=%d)", strings.Count(svg, "<text "), strings.Count(pdf, " Tj"))
	}
	if !strings.Contains(pdf, "<41> Tj") || !strings.Contains(pdf, "<42> Tj") {
		t.Errorf("PDF widthshow glyphs missing: %s", pdf)
	}
}

// widthshow's matching-character displacement must be composed through
// a translated, non-orthogonal FontMatrix and a reflected/sheared user CTM.
// Only matching glyphs receive widthshow's extra displacement. In ABA,
// the first A advances with the displacement, B advances normally, and the
// final A begins at the accumulated position.
func TestRenderVectorBackendsPreserveMixedWidthShowOriginsWithReflectedFontMatrix(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 100
/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont [-2 0.5 0.25 3 40 5] concat 10 20 moveto 1 2 65 (ABA) widthshow
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG mixed reflected FontMatrix widthshow: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 3 || strings.Count(svg, ">A</text>") != 2 || !strings.Contains(svg, ">B</text>") {
		t.Fatalf("SVG did not preserve mixed widthshow glyph sequence: %s", svg)
	}
	for _, matrix := range []string{
		"matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 24.967500000 29.900000000)",
		"matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 10.461000000 16.063000000)",
		"matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 -2.545500000 8.726000000)",
	} {
		if !strings.Contains(svg, matrix) {
			t.Errorf("SVG mixed widthshow missing glyph matrix %q: %s", matrix, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF mixed reflected FontMatrix widthshow: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, " Tm\n") != 3 || strings.Count(pdf, "<41> Tj") != 2 || !strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("PDF did not preserve mixed widthshow glyph sequence: %s", pdf)
	}
	for _, matrix := range []string{
		"-0.019500 -0.011000 -0.003500 -0.031500 24.967500 29.900000 Tm",
		"-0.019500 -0.011000 -0.003500 -0.031500 10.461000 16.063000 Tm",
		"-0.019500 -0.011000 -0.003500 -0.031500 -2.545500 8.726000 Tm",
	} {
		if !strings.Contains(pdf, matrix) {
			t.Errorf("PDF mixed widthshow missing glyph matrix %q: %s", matrix, pdf)
		}
	}
}

func TestRenderVectorBackendsPreserveWidthShowOriginsWithReflectedFontMatrix(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
		"/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont " +
		"[-2 0.5 0.25 3 40 5] concat 10 20 moveto 1 2 65 (AB) widthshow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected FontMatrix widthshow: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 2 || !strings.Contains(svg, ">A</text>") || !strings.Contains(svg, ">B</text>") {
		t.Fatalf("SVG did not preserve both widthshow glyphs: %s", svg)
	}
	for _, matrix := range []string{
		"matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 24.967500000 29.900000000)",
		"matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 10.461000000 16.063000000)",
	} {
		if !strings.Contains(svg, matrix) {
			t.Errorf("SVG reflected FontMatrix widthshow missing matrix %q: %s", matrix, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected FontMatrix widthshow: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, " Tm\n") != 2 || !strings.Contains(pdf, "<41> Tj") || !strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("PDF did not preserve both widthshow glyphs: %s", pdf)
	}
	for _, matrix := range []string{
		"-0.019500 -0.011000 -0.003500 -0.031500 24.967500 29.900000 Tm",
		"-0.019500 -0.011000 -0.003500 -0.031500 10.461000 16.063000 Tm",
	} {
		if !strings.Contains(pdf, matrix) {
			t.Errorf("PDF reflected FontMatrix widthshow missing matrix %q: %s", matrix, pdf)
		}
	}
}

// A non-matching widthshow character must not add the requested
// displacement, even when the font and user transforms are non-orthogonal.
func TestRenderVectorBackendsWidthShowIgnoresNonMatchingCharacterWithReflectedFontMatrix(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 100
/Helvetica findfont dup length dict copy dup /FontMatrix [0.001 0.0002 0.0003 0.001 0.002 0.003] put 10 scalefont setfont [-2 0.5 0.25 3 40 5] concat 10 20 moveto 1 2 67 (AB) widthshow
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG non-matching widthshow: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 2 || !strings.Contains(svg, ">A</text>") || !strings.Contains(svg, ">B</text>") {
		t.Fatalf("SVG did not preserve both non-matching widthshow glyphs: %s", svg)
	}
	wantSVG := "matrix(-0.019500000 -0.011000000 0.003500000 0.031500000 11.961000000 22.563000000)"
	if !strings.Contains(svg, wantSVG) {
		t.Errorf("SVG applied widthshow displacement to a non-matching character; missing %q: %s", wantSVG, svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF non-matching widthshow: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, " Tm\n") != 2 || !strings.Contains(pdf, "<41> Tj") || !strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("PDF did not preserve both non-matching widthshow glyphs: %s", pdf)
	}
	wantPDF := "-0.019500 -0.011000 -0.003500 -0.031500 11.961000 22.563000 Tm"
	if !strings.Contains(pdf, wantPDF) {
		t.Errorf("PDF applied widthshow displacement to a non-matching character; missing %q: %s", wantPDF, pdf)
	}
}

func TestRenderVectorBackendsPreserveWidthShowGlyphOrigins(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/Helvetica findfont 10 scalefont setfont 10 20 moveto 3 2 65 (ABA) widthshow\n%%EOF\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	svg := svgOutput.String()
	if strings.Count(svg, "<text ") != 3 {
		t.Fatalf("SVG text element count = %d; want one per glyph: %s", strings.Count(svg, "<text "), svg)
	}
	for _, fragment := range []string{
		">A</text>",
		">B</text>",
		"matrix(0.010000000 0.000000000 -0.000000000 0.010000000 10.000000000 80.000000000)",
		"matrix(0.010000000 0.000000000 -0.000000000 0.010000000 19.670000000 78.000000000)",
		"matrix(0.010000000 0.000000000 -0.000000000 0.010000000 26.340000000 78.000000000)",
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG widthshow output missing %q: %s", fragment, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, "BT\n/F1 1000 Tf") != 3 {
		t.Fatalf("PDF text object count = %d; want one per glyph: %s", strings.Count(pdf, "BT\n/F1 1000 Tf"), pdf)
	}
	for _, fragment := range []string{
		"<41> Tj",
		"<42> Tj",
		"10.000000 80.000000 Tm",
		"19.670000 78.000000 Tm",
		"26.340000 78.000000 Tm",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF widthshow output missing %q: %s", fragment, pdf)
		}
	}
}


func TestRenderPDFSubstitutesCommonPostScriptFontAliases(t *testing.T) {
	tests := []struct {
		name, base string
	}{
		{"ArialMT", "Helvetica"},
		{"Arial-BoldMT", "Helvetica-Bold"},
		{"Arial-ItalicMT", "Helvetica-Oblique"},
		{"Arial-BoldItalicMT", "Helvetica-BoldOblique"},
		{"TimesNewRomanPSMT", "Times-Roman"},
		{"TimesNewRomanPS-BoldMT", "Times-Bold"},
		{"TimesNewRomanPS-ItalicMT", "Times-Italic"},
		{"TimesNewRomanPS-BoldItalicMT", "Times-BoldItalic"},
		{"CourierNewPSMT", "Courier"},
		{"CourierNewPS-BoldMT", "Courier-Bold"},
		{"CourierNewPS-ItalicMT", "Courier-Oblique"},
		{"CourierNewPS-BoldItalicMT", "Courier-BoldOblique"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 100 100\n/%s 10 selectfont 10 20 moveto (AV) show\n%%%%EOF\n", tt.name))
			var output bytes.Buffer
			if _, err := RenderPDF(source, &output, Options{}); err != nil {
				t.Fatalf("RenderPDF with %s: %v", tt.name, err)
			}
			pdf := output.String()
			if !strings.Contains(pdf, "/BaseFont /"+tt.base+" /Encoding /StandardEncoding") {
				t.Fatalf("PDF did not substitute %s with %s base font: %s", tt.name, tt.base, pdf)
			}
			if !strings.Contains(pdf, "<4156> Tj") {
				t.Fatalf("PDF text bytes missing for %s: %s", tt.name, pdf)
			}
		})
	}
}



func TestRenderSVGSubstitutesCommonPostScriptFontAliases(t *testing.T) {
	tests := []struct {
		name, family, weight, style string
	}{
		{"ArialMT", "Helvetica", "", ""},
		{"Arial-BoldMT", "Helvetica", "bold", ""},
		{"Arial-ItalicMT", "Helvetica", "", "oblique"},
		{"Arial-BoldItalicMT", "Helvetica", "bold", "oblique"},
		{"TimesNewRomanPSMT", "Times", "", ""},
		{"TimesNewRomanPS-BoldMT", "Times", "bold", ""},
		{"TimesNewRomanPS-ItalicMT", "Times", "", "italic"},
		{"TimesNewRomanPS-BoldItalicMT", "Times", "bold", "italic"},
		{"CourierNewPSMT", "Courier", "", ""},
		{"CourierNewPS-BoldMT", "Courier", "bold", ""},
		{"CourierNewPS-ItalicMT", "Courier", "", "oblique"},
		{"CourierNewPS-BoldItalicMT", "Courier", "bold", "oblique"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 100 40\n/%s findfont 12 scalefont setfont 5 20 moveto (A) show\n%%%%EOF\n", tt.name))
			var output bytes.Buffer
			if _, err := RenderSVG(source, &output, Options{}); err != nil {
				t.Fatalf("RenderSVG with %s: %v", tt.name, err)
			}
			svg := output.String()
			for _, fragment := range []string{`font-family="` + tt.family + `"`} {
				if !strings.Contains(svg, fragment) {
					t.Errorf("SVG for %s missing %q: %s", tt.name, fragment, svg)
				}
			}
			if tt.weight != "" && !strings.Contains(svg, `font-weight="`+tt.weight+`"`) {
				t.Errorf("SVG for %s missing font-weight %q: %s", tt.name, tt.weight, svg)
			}
			if tt.style != "" && !strings.Contains(svg, `font-style="`+tt.style+`"`) {
				t.Errorf("SVG for %s missing font-style %q: %s", tt.name, tt.style, svg)
			}
		})
	}
}

func TestRenderSVGUsesPostScriptStandardEncodingGlyphNames(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica 12 selectfont 5 20 moveto (\\047\\140) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with StandardEncoding quotes: %v", err)
	}
	svg := output.String()
	rightQuote := strings.Index(svg, ">’</text>")
	leftQuote := strings.Index(svg, ">‘</text>")
	if rightQuote < 0 || leftQuote <= rightQuote {
		t.Fatalf("SVG did not map StandardEncoding quoteright/quoteleft to ordered Unicode punctuation glyphs: %s", svg)
	}
}

func TestRenderSVGUsesCustomGlyphNameEncoding(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica findfont dup /Encoding get dup 65 /quoteright put pop 12 scalefont setfont 5 20 moveto (A) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with custom Encoding: %v", err)
	}
	if !strings.Contains(output.String(), "’") {
		t.Fatalf("SVG did not use custom glyph name for code A: %s", output.String())
	}
}

func TestRenderPDFSupportsCustomFontEncodingDifferencesAndToUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 40
/Helvetica findfont dup /Encoding get dup 65 /quoteright put pop 12 scalefont setfont 5 20 moveto (A) show 5 10 moveto (B) show
%%EOF
`)
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF custom Encoding: %v", err)
	}
	pdf := output.String()
	for _, fragment := range []string{"/Differences [ 65 /quoteright ]", "/ToUnicode", "<41> <2019>", "<42> <0042>", "<41> Tj", "<42> Tj"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF custom Encoding output missing %q: %s", fragment, pdf)
		}
	}
}


func TestPDFContentPreservesMultiScalarGlyphNameFromPostScriptEncoding(t *testing.T) {
	var encoding [256]string
	for code := 0; code < len(encoding); code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = "f_f_i"
	operation := graphics.TextOperation{
		Text:        "A",
		Encoding:    encoding,
		EncodingSet: true,
		FontName:    "Helvetica",
		Origin:      graphics.Point{X: 5, Y: 20},
		Matrix:      graphics.Identity(),
		Color:       color.RGBA{A: 255},
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 100, 40, 100, 40,
	)
	if err != nil {
		t.Fatalf("build PDF content with multi-scalar custom glyph name: %v", err)
	}
	pdf := string(buildPDFWithFontResources(content, 100, 40, fonts, images))
	for _, fragment := range []string{
		"/Differences [ 65 /f_f_i ]",
		"/ToUnicode",
		"<41> <006600660069>",
		"<41> Tj",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF output missing %q: %s", fragment, pdf)
		}
	}
}


func TestPDFTextPreservesNotdefBytesWithoutUnicodeMappings(t *testing.T) {
	operation := graphics.TextOperation{
		FontName: "Helvetica",
		Text:     string([]byte{0x00, 0x41}),
		Color:    color.RGBA{A: 255},
		Matrix:   graphics.Identity(),
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 10, 10, 10, 10,
	)
	if err != nil {
		t.Fatalf("PDF text containing a .notdef byte was rejected: %v", err)
	}
	if !strings.Contains(string(content), "<0041> Tj") {
		t.Fatalf("PDF text stream did not preserve the original input bytes: %s", content)
	}
	if len(fonts) != 1 {
		t.Fatalf("font resources = %d; want 1", len(fonts))
	}
	var font pdfFontResource
	for _, resource := range fonts {
		font = resource
	}
	if len(font.ToUnicodeMap) != 1 || font.ToUnicodeMap[0x41] != 'A' {
		t.Fatalf("ToUnicode mappings = %v; want only 0x41 -> A", font.ToUnicodeMap)
	}
	if _, exists := font.ToUnicodeMap[0x00]; exists {
		t.Fatal("PDF assigned a Unicode mapping to a .notdef byte")
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	cmapStart := strings.Index(pdf, "begincmap")
	cmapEnd := strings.Index(pdf, "endcmap")
	if cmapStart < 0 || cmapEnd <= cmapStart {
		t.Fatalf("PDF ToUnicode CMap is missing or malformed: %s", pdf)
	}
	cmap := pdf[cmapStart:cmapEnd]
	if !strings.Contains(cmap, "<41> <0041>") {
		t.Fatalf("PDF ToUnicode CMap is missing the A mapping: %s", cmap)
	}
	inMappings := false
	for _, line := range strings.Split(cmap, "\n") {
		if strings.Contains(line, "beginbfchar") {
			inMappings = true
			continue
		}
		if strings.Contains(line, "endbfchar") {
			inMappings = false
		}
		if inMappings && strings.HasPrefix(strings.TrimSpace(line), "<00> ") {
			t.Fatalf("PDF ToUnicode CMap contains an invented NUL mapping: %s", cmap)
		}
	}
}

func TestPDFTextAllowsGlyphNamesWithoutUnicodeMappings(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "ornament"
	encoding[0x42] = "B"
	operation := graphics.TextOperation{
		FontName:    "Helvetica",
		Text:        "AB",
		Encoding:    encoding,
		EncodingSet: true,
		Color:       color.RGBA{A: 255},
		Matrix:      graphics.Identity(),
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 10, 10, 10, 10,
	)
	if err != nil {
		t.Fatalf("PDF text with a glyph name lacking Unicode mapping was rejected: %v", err)
	}
	if !strings.Contains(string(content), "<4142> Tj") {
		t.Fatalf("PDF text stream did not preserve both encoded bytes: %s", content)
	}
	if len(fonts) != 1 {
		t.Fatalf("font resources = %d; want 1", len(fonts))
	}
	var font pdfFontResource
	for _, resource := range fonts {
		font = resource
	}
	if len(font.ToUnicodeMap) != 1 || font.ToUnicodeMap[0x42] != 'B' {
		t.Fatalf("ToUnicode mappings = %v; want only 0x42 -> B", font.ToUnicodeMap)
	}
	if _, exists := font.ToUnicodeMap[0x41]; exists {
		t.Fatal("PDF assigned an invented Unicode mapping to ornament")
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	for _, fragment := range []string{"/ornament", "/ToUnicode", "<42> <0042>"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF output missing %q: %s", fragment, pdf)
		}
	}
	if strings.Contains(pdf, "<41> <") {
		t.Fatalf("PDF ToUnicode CMap contains an invented mapping for ornament: %s", pdf)
	}
}

func TestPDFToUnicodeMapsSuffixedAndAlgorithmicGlyphNames(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "A.swash"
	encoding[0x42] = "uni03A9"
	encoding[0x43] = "u1F600"
	operation := graphics.TextOperation{
		FontName:    "Helvetica",
		Text:        "ABC",
		Encoding:    encoding,
		EncodingSet: true,
		Color:       color.RGBA{A: 255},
		Matrix:      graphics.Identity(),
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 10, 10, 10, 10,
	)
	if err != nil {
		t.Fatalf("PDF text with Unicode glyph naming conventions: %v", err)
	}
	var font pdfFontResource
	for _, resource := range fonts {
		font = resource
	}
	want := map[byte]rune{0x41: 'A', 0x42: '\u03A9', 0x43: '\U0001F600'}
	if len(font.ToUnicodeMap) != len(want) {
		t.Fatalf("ToUnicode mappings = %v; want %v", font.ToUnicodeMap, want)
	}
	for code, value := range want {
		if font.ToUnicodeMap[code] != value {
			t.Errorf("ToUnicode mapping[%02X] = %U; want %U", code, font.ToUnicodeMap[code], value)
		}
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	for _, fragment := range []string{"<41> <0041>", "<42> <03A9>", "<43> <D83DDE00>"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF ToUnicode output missing %q: %s", fragment, pdf)
		}
	}
}

func TestPDFToUnicodeMapsExtendedAdobeGlyphNames(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "Eacute"
	encoding[0x42] = "Euro"
	encoding[0x43] = "alpha"
	operation := graphics.TextOperation{
		FontName:    "Helvetica",
		Text:        "ABC",
		Encoding:    encoding,
		EncodingSet: true,
		Color:       color.RGBA{A: 255},
		Matrix:      graphics.Identity(),
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 10, 10, 10, 10,
	)
	if err != nil {
		t.Fatalf("PDF text with extended Adobe glyph names: %v", err)
	}
	var font pdfFontResource
	for _, resource := range fonts {
		font = resource
	}
	want := map[byte]rune{0x41: '\u00c9', 0x42: '\u20ac', 0x43: '\u03b1'}
	if len(font.ToUnicodeMap) != len(want) {
		t.Fatalf("ToUnicode mappings = %v; want %v", font.ToUnicodeMap, want)
	}
	for code, value := range want {
		if font.ToUnicodeMap[code] != value {
			t.Errorf("ToUnicode mapping[%02X] = %U; want %U", code, font.ToUnicodeMap[code], value)
		}
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	for _, fragment := range []string{"<41> <00C9>", "<42> <20AC>", "<43> <03B1>"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF ToUnicode output missing %q: %s", fragment, pdf)
		}
	}
}

func TestPDFToUnicodeMapsMultiScalarGlyphNames(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "f_f_i"
	encoding[0x42] = "uni00660069"
	operation := graphics.TextOperation{
		FontName:    "Helvetica",
		Text:        "AB",
		Encoding:    encoding,
		EncodingSet: true,
		Color:       color.RGBA{A: 255},
		Matrix:      graphics.Identity(),
	}
	content, fonts, images, err := pdfContentOrderedWithImages(
		[]paintEvent{{text: &operation}}, 10, 10, 10, 10,
	)
	if err != nil {
		t.Fatalf("PDF text with multi-scalar glyph names: %v", err)
	}
	var font pdfFontResource
	for _, resource := range fonts {
		font = resource
	}
	want := map[byte]string{0x41: "ffi", 0x42: "fi"}
	if len(font.ToUnicodeSequences) != len(want) {
		t.Fatalf("ToUnicode sequences = %v; want %v", font.ToUnicodeSequences, want)
	}
	for code, value := range want {
		if got := string(font.ToUnicodeSequences[code]); got != value {
			t.Errorf("ToUnicode sequence[%02X] = %q; want %q", code, got, value)
		}
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	for _, fragment := range []string{"<41> <006600660069>", "<42> <00660069>"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF ToUnicode output missing multi-scalar mapping %q: %s", fragment, pdf)
		}
	}
}

func TestPDFFontResourceKeySeparatesBaseFontsAndEncodingVectors(t *testing.T) {
	var first, second, third [256]string
	first[0] = "A:B"
	second[0], second[1] = "A", "B"
	third = first

	key := pdfFontResourceKey("Helvetica", first)
	if key != pdfFontResourceKey("Helvetica", third) {
		t.Fatal("identical font encodings produced different resource keys")
	}
	if key == pdfFontResourceKey("Helvetica", second) {
		t.Fatal("different glyph-name vectors produced the same resource key")
	}
	if key == pdfFontResourceKey("Times-Roman", first) {
		t.Fatal("different base fonts produced the same resource key")
	}

	var nulEncoding [256]string
	nulEncoding[0] = "B\x00C"
	if pdfFontResourceKey("A\x00B", [256]string{}) == pdfFontResourceKey("A", nulEncoding) {
		t.Fatal("embedded NUL caused ambiguous base-font and encoding boundaries")
	}

	var quotedEncoding [256]string
	quotedEncoding[0] = "A\"B"
	if pdfFontResourceKey("Helvetica", quotedEncoding) == pdfFontResourceKey("Helvetica", [256]string{}) {
		t.Fatal("quoted glyph name collided with an empty encoding")
	}
}

func TestPDFToUnicodeCMapEncodesSupplementaryRunes(t *testing.T) {
	cmap := string(pdfToUnicodeCMap(map[byte]rune{0x41: 'A', 0x42: '\U0001F600'}))
	for _, fragment := range []string{"2 beginbfchar", "<41> <0041>", "<42> <D83DDE00>"} {
		if !strings.Contains(cmap, fragment) {
			t.Errorf("ToUnicode CMap missing %q: %s", fragment, cmap)
		}
	}
}

func TestPDFToUnicodeCMapCountsOnlyValidUnicodeScalars(t *testing.T) {
	cmap := string(pdfToUnicodeCMap(map[byte]rune{0x41: 'A', 0x42: 0xD800, 0x43: 0x110000}))
	if !strings.Contains(cmap, "1 beginbfchar") || !strings.Contains(cmap, "<41> <0041>") {
		t.Fatalf("ToUnicode CMap should contain exactly the valid mapping: %s", cmap)
	}
	if strings.Contains(cmap, "<42>") || strings.Contains(cmap, "<43>") {
		t.Fatalf("ToUnicode CMap contains invalid Unicode scalar values: %s", cmap)
	}
}

func TestPDFToUnicodeCMapHandlesEmptyMappings(t *testing.T) {
	cmap := string(pdfToUnicodeCMap(nil))
	if strings.Contains(cmap, "beginbfchar") {
		t.Fatalf("empty ToUnicode CMap must not declare an empty bfchar section: %s", cmap)
	}
}


func TestPDFDifferencesSeparatesNoncontiguousEncodingChanges(t *testing.T) {
	var encoding [256]string
	for code := 0; code < 256; code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = "quoteright"
	encoding[67] = "bullet"
	got := pdfDifferences(encoding)
	if got != "[ 65 /quoteright 67 /bullet ]" {
		t.Fatalf("pdfDifferences() = %q, want separated runs", got)
	}
}

func TestPDFDifferencesSerializesNotdefOverride(t *testing.T) {
	var encoding [256]string
	for code := 0; code < len(encoding); code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = ""
	if got, want := pdfDifferences(encoding), "[ 65 /.notdef ]"; got != want {
		t.Fatalf("pdfDifferences() = %q, want explicit .notdef override %q", got, want)
	}
}

func TestPDFDifferencesEscapesPDFNameDelimiters(t *testing.T) {
	var encoding [256]string
	for code := 0; code < 256; code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = "A/B"
	if got := pdfDifferences(encoding); got != "[ 65 /A#2FB ]" {
		t.Fatalf("pdfDifferences() = %q, want escaped glyph name", got)
	}
}

func TestPDFDifferencesEscapesAllPDFNameDelimiterBytes(t *testing.T) {
	var encoding [256]string
	for code := 0; code < len(encoding); code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = "A B#C(D)<E>[F]{G}/H%I"
	if got, want := pdfDifferences(encoding), "[ 65 /A#20B#23C#28D#29#3CE#3E#5BF#5D#7BG#7D#2FH#25I ]"; got != want {
		t.Fatalf("pdfDifferences() = %q, want escaped PDF name %q", got, want)
	}
	encoding[65] = "	Aé"
	if got, want := pdfDifferences(encoding), "[ 65 /#09A#C3#A9 ]"; got != want {
		t.Fatalf("pdfDifferences() = %q, want byte-wise escaped PDF name %q", got, want)
	}
}

func TestPDFToUnicodeCMapSplitsLargeMappingsIntoHundredEntryBlocks(t *testing.T) {
	mapping := make(map[byte]rune, 256)
	for code := 0; code < 256; code++ {
		mapping[byte(code)] = rune(code)
	}
	cmap := string(pdfToUnicodeCMap(mapping))
	if !strings.Contains(cmap, "100 beginbfchar") || !strings.Contains(cmap, "56 beginbfchar") {
		t.Fatalf("ToUnicode CMap did not split 256 mappings into 100-entry blocks: %s", cmap)
	}
}


func TestPDFCombinedFillAndStrokeUsesIndependentColorsAndRules(t *testing.T) {
	path := []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}}, Closed: true}}
	for _, test := range []struct {
		name string
		rule graphics.ClipRule
		operator string
	}{
		{name: "nonzero", rule: graphics.ClipNonZero, operator: "B\n"},
		{name: "even-odd", rule: graphics.ClipEvenOdd, operator: "B*\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			operation := graphics.PaintOperation{
				Path: path, Fill: true, Stroke: true, FillRule: test.rule,
				FillColor: color.RGBA{R: 255, A: 255},
				StrokeColor: color.RGBA{B: 255, A: 255},
				LineWidth: 2, LineCap: 1, LineJoin: 2,
			}
			content, _, _, err := pdfContentOrderedWithImages(
				[]paintEvent{{paint: &operation}}, 10, 10, 10, 10,
			)
			if err != nil { t.Fatal(err) }
			got := string(content)
			for _, fragment := range []string{
				"1.000000 0.000000 0.000000 rg",
				"0.000000 0.000000 1.000000 RG",
				"2.000000 w", "1 J", "2 j", test.operator,
			} {
				if !strings.Contains(got, fragment) {
					t.Errorf("combined PDF paint content missing %q: %s", fragment, got)
				}
			}
		})
	}
}

func TestPDFCombinedFillAndDashedStrokePaintsBothPaths(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}}}},
		Fill: true, Stroke: true, FillRule: graphics.ClipNonZero,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 1, DashArray: []float64{2, 1}, StrokeCTM: graphics.Identity(),
	}
	content, _, _, err := pdfContentOrderedWithImages([]paintEvent{{paint: &operation}}, 10, 10, 10, 10)
	if err != nil { t.Fatal(err) }
	got := string(content)
	fillIndex, strokeIndex := strings.Index(got, "f\n"), strings.Index(got, "S\n")
	if fillIndex < 0 || strokeIndex <= fillIndex {
		t.Fatalf("dashed combined paint must fill the original path before stroking dashed geometry: %s", got)
	}
	if strings.Contains(got, "B\n") {
		t.Fatalf("dashed stroke must not use a combined PDF paint operator: %s", got)
	}
}


func TestSVGCombinedFillAndStrokeUsesIndependentColorsAndFillRule(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}}, Closed: true}},
		Fill: true, Stroke: true, FillRule: graphics.ClipEvenOdd,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 2, LineCap: 1, LineJoin: 2,
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 3); err != nil { t.Fatal(err) }
	got := output.String()
	if strings.Count(got, "<path ") != 2 {
		t.Fatalf("combined SVG paint should emit separate fill and stroke paths: %s", got)
	}
	for _, fragment := range []string{
		"fill=\"#ff0000\"", "fill-rule=\"evenodd\"",
		"stroke=\"none\"", "fill=\"none\"",
		"stroke=\"#0000ff\"", "stroke-width=\"2.000000\"",
		"stroke-linecap=\"round\"", "stroke-linejoin=\"bevel\"",
	} {
		if !strings.Contains(got, fragment) {
			t.Errorf("combined SVG paint missing %q: %s", fragment, got)
		}
	}
}

func TestSVGCombinedFillAndDashedStrokeKeepsOriginalFillGeometry(t *testing.T) {
	original := []graphics.Point{{X: 1, Y: 1}, {X: 9, Y: 1}}
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: original}},
		Fill: true, Stroke: true, FillRule: graphics.ClipNonZero,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{B: 255, A: 255},
		LineWidth: 1, DashArray: []float64{2, 1}, StrokeCTM: graphics.Identity(),
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 4); err != nil { t.Fatal(err) }
	got := output.String()
	fillPath := "<path d=\"M 1.000000000 1.000000000 L 9.000000000 1.000000000\""
	if !strings.Contains(got, fillPath) {
		t.Fatalf("dashed stroke changed the original fill geometry: %s", got)
	}
	if strings.Count(got, "<path ") != 2 || !strings.Contains(got, "stroke=\"#0000ff\"") {
		t.Fatalf("combined dashed SVG paint did not emit a separate stroke path: %s", got)
	}
	strokeStart := strings.LastIndex(got, "<path d=\"")
	if strokeStart < 0 { t.Fatalf("missing SVG stroke path: %s", got) }
	strokeDataStart := strokeStart + len("<path d=\"")
	strokeDataEnd := strings.Index(got[strokeDataStart:], "\"")
	if strokeDataEnd < 0 { t.Fatalf("malformed SVG stroke path: %s", got) }
	strokeData := got[strokeDataStart:strokeDataStart+strokeDataEnd]
	if strokeData == "M 1.000000000 1.000000000 L 9.000000000 1.000000000" {
		t.Fatalf("dashed stroke unexpectedly reused the unbroken fill geometry: %s", got)
	}
}


func TestSVGCombinedFillAndStrokePreservesPremultipliedAlpha(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}}, Closed: true}},
		Fill: true, Stroke: true, FillRule: graphics.ClipNonZero,
		// color.RGBA channels are premultiplied: these represent 50%-alpha red
		// and 25%-alpha blue, respectively.
		FillColor: color.RGBA{R: 128, A: 128},
		StrokeColor: color.RGBA{B: 64, A: 64},
		LineWidth: 1,
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 5); err != nil { t.Fatal(err) }
	got := output.String()
	for _, fragment := range []string{
		"fill=\"#ff0000\"", "fill-opacity=\"0.501961\"",
		"stroke=\"#0000ff\"", "stroke-opacity=\"0.250980\"",
	} {
		if !strings.Contains(got, fragment) {
			t.Errorf("SVG alpha serialization missing %q: %s", fragment, got)
		}
	}
}

func TestSVGOpaqueVectorPaintOmitsOpacityAttributes(t *testing.T) {
	operation := graphics.PaintOperation{
		Path: []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}}, Closed: true}},
		Fill: true, Stroke: true,
		FillColor: color.RGBA{R: 255, A: 255},
		StrokeColor: color.RGBA{G: 255, A: 255},
		LineWidth: 1,
	}
	var output strings.Builder
	if err := writeSVGPaintOperation(&output, operation, 6); err != nil { t.Fatal(err) }
	got := output.String()
	if strings.Contains(got, "opacity=") {
		t.Fatalf("opaque SVG paints should not add redundant opacity attributes: %s", got)
	}
}


func TestPDFVectorAndTextPaintPreserveAlphaGraphicsStates(t *testing.T) {
	path := []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}}, Closed: true}}
	events := []paintEvent{
		{paint: &graphics.PaintOperation{
			Path: path, Fill: true, Stroke: true,
			FillColor: color.RGBA{R: 128, A: 128},
			StrokeColor: color.RGBA{B: 64, A: 64},
			LineWidth: 1,
		}},
		{text: &graphics.TextOperation{
			FontName: "Helvetica", Text: "A",
			Color: color.RGBA{G: 128, A: 128},
			Matrix: graphics.Identity(),
		}},
	}
	content, fonts, images, err := pdfContentOrderedWithImages(events, 10, 10, 10, 10)
	if err != nil { t.Fatal(err) }
	stream := string(content)
	for _, fragment := range []string{
		"/GS128 gs", "/GS064 gs",
		"1.000000 0.000000 0.000000 rg",
		"0.000000 0.000000 1.000000 RG",
		"0.000000 1.000000 0.000000 rg",
		"f\n", "S\n",
	} {
		if !strings.Contains(stream, fragment) {
			t.Errorf("PDF alpha content missing %q: %s", fragment, stream)
		}
	}
	fillAlpha, fillOperator := strings.Index(stream, "/GS128 gs"), strings.Index(stream, "f\n")
	strokeAlpha, strokeOperator := strings.LastIndex(stream, "/GS064 gs"), strings.Index(stream, "S\n")
	if fillAlpha < 0 || fillOperator <= fillAlpha || strokeAlpha < 0 || strokeOperator <= strokeAlpha {
		t.Fatalf("PDF must apply independent fill/stroke alpha immediately before each paint: %s", stream)
	}
	pdf := string(buildPDFWithFontResources(content, 10, 10, fonts, images))
	for _, fragment := range []string{
		"/ExtGState <<", "/GS128 ", "/GS064 ",
		"/ca 0.501961 /CA 0.501961", "/ca 0.250980 /CA 0.250980",
	} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF alpha resource missing %q", fragment)
		}
	}
}

func TestPDFAlphaResourceDiscoveryIgnoresCommentsAndStrings(t *testing.T) {
	content := []byte("% /GS001 gs\n(Note /GS002 gs (nested /GS003 gs)) Tj <2F4753303034206773> /GS128 gs")
	got := pdfAlphaKeys(content)
	want := []uint8{128}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("pdfAlphaKeys() = %v, want %v; content %q", got, want, content)
	}
}

func TestValidatePDFAlphaReferencesRejectsNonCanonicalNames(t *testing.T) {
	for _, content := range []string{
		"/GS256 gs",
		"/GS999 gs",
		"/GS12 gs",
		"/GSabc gs",
		"/GS-01 gs",
		"/GS128x gs",
		"/NotAlpha gs",
	} {
		t.Run(content, func(t *testing.T) {
			if err := validatePDFAlphaReferences([]byte(content)); err == nil {
				t.Fatalf("validatePDFAlphaReferences(%q) succeeded, want an error", content)
			}
		})
	}
	for _, content := range []string{"/GS000 gs", "/GS064 gs", "/GS255 gs"} {
		t.Run(content, func(t *testing.T) {
			if err := validatePDFAlphaReferences([]byte(content)); err != nil {
				t.Fatalf("validatePDFAlphaReferences(%q) failed: %v", content, err)
			}
		})
	}
}

func TestParsePDFAlphaResourceName(t *testing.T) {
	for _, test := range []struct {
		name string
		want uint8
		valid bool
	}{
		{name: "/GS000", want: 0, valid: true},
		{name: "/GS064", want: 64, valid: true},
		{name: "/GS255", want: 255, valid: true},
		{name: "/GS256"},
		{name: "/GS999"},
		{name: "/GS12"},
		{name: "/GSabc"},
		{name: "/GS-01"},
		{name: "/GS 01"},
		{name: "GS128"},
		{name: "/gs128"},
		{name: "/GS128x"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, ok := parsePDFAlphaResourceName(test.name)
			if ok != test.valid || (ok && got != test.want) {
				t.Fatalf("parsePDFAlphaResourceName(%q) = (%d, %t), want (%d, %t)", test.name, got, ok, test.want, test.valid)
			}
		})
	}
}

func TestPDFAlphaResourceDiscoveryIgnoresInvalidNamesAndSorts(t *testing.T) {
	got := pdfAlphaKeys([]byte("/GS255 gs /GS000 gs /GS255 gs /GS256 gs /GS999 gs /GS12 gs /GSabc gs"))
	want := []uint8{0, 255}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("pdfAlphaKeys() = %v, want %v", got, want)
	}
}


func TestPDFContentTokensIgnoreNonExecutableText(t *testing.T) {
	content := []byte("/Im1 Do % /Comment Do\n(Note /Literal Do (nested) and \\(escaped\\)) Tj <2F486578446F> << /Fake /GS001 gs /Image /ImGhost Do /Font /F1 12 Tf /Nested << /Alpha /GS002 gs >> >> /F1 12 Tf /GS128 gs")
	want := []string{"/Im1", "Do", "Tj", "/F1", "12", "Tf", "/GS128", "gs"}
	got := pdfContentTokens(content)
	if len(got) != len(want) {
		t.Fatalf("pdfContentTokens() = %#v, want %#v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("pdfContentTokens() = %#v, want %#v", got, want)
		}
	}
}

func TestValidatePDFAlphaReferences(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{name: "no alpha state", content: "q Q"},
		{name: "canonical minimum", content: "/GS000 gs"},
		{name: "canonical maximum", content: "/GS255 gs"},
		{name: "multiple states", content: "/GS001 gs /GS128 gs /GS255 gs"},
		{name: "missing operand", content: "gs", wantErr: true},
		{name: "non-name operand", content: "128 gs", wantErr: true},
		{name: "noncanonical short name", content: "/GS1 gs", wantErr: true},
		{name: "out of range", content: "/GS256 gs", wantErr: true},
		{name: "nonnumeric name", content: "/GSabc gs", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFAlphaReferences([]byte(test.content))
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFAlphaReferences(%q) error = %v, wantErr %v", test.content, err, test.wantErr)
			}
		})
	}
}

func TestBuildVectorPagesPDFRejectsInvalidPageLocalAlphaReferences(t *testing.T) {
	for _, content := range []string{"gs", "/GS256 gs", "/GSabc gs", "128 gs"} {
		t.Run(content, func(t *testing.T) {
			if _, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte(content)}}, 10, 10); err == nil {
				t.Fatalf("buildVectorPagesPDF accepted invalid ExtGState reference %q", content)
			}
		})
	}
}

func TestBuildVectorPagesPDFRegistersPageLocalAlphaGraphicsStates(t *testing.T) {
	pages := []pdfVectorPage{
		{content: []byte("/GS128 gs\n0.000000 0.000000 1.000000 rg\nf\n")},
		{content: []byte("/GS064 gs\n0.000000 1.000000 0.000000 rg\nf\n")},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil { t.Fatal(err) }
	for _, fragment := range []string{
		"/ExtGState << /GS128 ",
		"/ExtGState << /GS064 ",
		"/Type /ExtGState /ca 0.501961 /CA 0.501961",
		"/Type /ExtGState /ca 0.250980 /CA 0.250980",
	} {
		if !strings.Contains(string(pdf), fragment) {
			t.Errorf("multi-page PDF is missing alpha resource %q: %s", fragment, pdf)
		}
	}
	if strings.Count(string(pdf), "/ExtGState <<") != 2 {
		t.Fatalf("expected page-local ExtGState dictionaries, got %d", strings.Count(string(pdf), "/ExtGState <<"))
	}
}


func TestValidatePDFCrossReference(t *testing.T) {
	offsets := []int{0, 9, 29, 49}
	var valid bytes.Buffer
	fmt.Fprintf(&valid, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for number := 1; number < len(offsets); number++ {
		fmt.Fprintf(&valid, "%010d 00000 n \n", offsets[number])
	}
	xrefOffset := 128
	fmt.Fprintf(&valid, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xrefOffset)
	output := append(make([]byte, xrefOffset), valid.Bytes()...)
	mutate := func(oldValue, newValue string) []byte {
		t.Helper()
		mutated := append([]byte(nil), output...)
		mutated = bytes.Replace(mutated, []byte(oldValue), []byte(newValue), 1)
		if bytes.Equal(mutated, output) {
			t.Fatalf("mutation %q -> %q did not apply", oldValue, newValue)
		}
		return mutated
	}
	tests := []struct {
		name    string
		output  []byte
		offsets []int
		xref    int
		wantErr bool
	}{
		{name: "valid cross-reference", output: output, offsets: offsets, xref: xrefOffset},
		{name: "wrong startxref offset", output: output, offsets: offsets, xref: xrefOffset - 1, wantErr: true},
		{name: "wrong object offset entry", output: output, offsets: []int{0, 9, 30, 49}, xref: xrefOffset, wantErr: true},
		{name: "truncated xref table", output: output[:len(output)-8], offsets: offsets, xref: xrefOffset, wantErr: true},
		{name: "xref outside output", output: output, offsets: offsets, xref: len(output), wantErr: true},
		{name: "noncanonical object offset padding", output: mutate("0000000029", "       29"), offsets: offsets, xref: xrefOffset, wantErr: true},
		{name: "wrong generation number", output: mutate("0000000029 00000 n", "0000000029 00001 n"), offsets: offsets, xref: xrefOffset, wantErr: true},
		{name: "trailing data after EOF", output: append(append([]byte(nil), output...), 'x'), offsets: offsets, xref: xrefOffset, wantErr: true},
		{name: "negative object offset", output: output, offsets: []int{0, 9, -1, 49}, xref: xrefOffset, wantErr: true},
		{name: "object offset exceeds ten digits", output: output, offsets: []int{0, 9, 10000000000, 49}, xref: xrefOffset, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFCrossReference(test.output, test.offsets, test.xref)
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFCrossReference() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestValidatePDFResourceObjectTypes(t *testing.T) {
	compressSamples := func(samples []byte) []byte {
		t.Helper()
		var compressed bytes.Buffer
		writer := zlib.NewWriter(&compressed)
		if _, err := writer.Write(samples); err != nil {
			t.Fatalf("compress fixture samples: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("finish compressed fixture samples: %v", err)
		}
		return compressed.Bytes()
	}
	rgbSamples := compressSamples([]byte{0, 0, 0})
	alphaSamples := compressSamples([]byte{128})
	var output bytes.Buffer
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> /ExtGState << /GS128 6 0 R >> /XObject << /Im1 7 0 R >> >> >>",
		"<< /Length 7 >>\nstream\ncontent\nendstream",

		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 9 0 R >>",
		"<< /Type /ExtGState /ca 0.501961 /CA 0.501961 >>",
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d /SMask 8 0 R >>\nstream\n%s\nendstream", len(rgbSamples), string(rgbSamples)),
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", len(alphaSamples), string(alphaSamples)),
		"<< /Length 4 >>\nstream\ncmap\nendstream",
	}
	objectOffsets := make([]int, len(objects)+1)
	for index, body := range objects {
		number := index + 1
		objectOffsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{name: "F1", object: 5, toUnicodeObject: 9}}, alphas: []pdfAlphaReference{{value: 128, object: 6}}, images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{0, 0, 0}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7, SoftMaskObjectNumber: 8}}}}
	if err := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, resources, output.Len()); err != nil {
		t.Fatalf("valid resource object types rejected: %v", err)
	}

	mismatchedResources := append([]pdfVectorPageResources(nil), resources...)
	mismatchedResources[0].images = append([]pdfImageResource(nil), resources[0].images...)
	mismatchedResources[0].images[0].RGB = []byte{0, 0, 1}
	mismatchErr := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, mismatchedResources, output.Len())
	if mismatchErr == nil ||
		!strings.Contains(mismatchErr.Error(), "first mismatch at byte 2: decoded=00 source=01") {
		t.Fatalf("image sample mismatch diagnostic = %v; want exact first differing byte", mismatchErr)
	}

	mutateSameLength := func(oldValue, newValue string) []byte {
		t.Helper()
		if len(oldValue) != len(newValue) {
			t.Fatalf("test mutation changes length: %q -> %q", oldValue, newValue)
		}
		mutated := bytes.Replace(output.Bytes(), []byte(oldValue), []byte(newValue), 1)
		if bytes.Equal(mutated, output.Bytes()) {
			t.Fatalf("test mutation %q was not found", oldValue)
		}
		return mutated
	}
	invalidSoftMasks := []struct {
		name string
		pdf  []byte
	}{
		{
			name: "soft-mask dimensions differ from parent image",
			pdf: mutateSameLength("/Width 1 /Height 1 /ColorSpace /DeviceGray", "/Width 2 /Height 1 /ColorSpace /DeviceGray"),
		},
		{
			name: "soft-mask reference targets a font object",
			pdf: mutateSameLength("/SMask 8 0 R", "/SMask 9 0 R"),
		},
		{
			name: "soft-mask decoded alpha differs from source",
			pdf: mutateSameLength(string(alphaSamples), string(compressSamples([]byte{127}))),
		},
	}
	for _, test := range invalidSoftMasks {
		t.Run(test.name, func(t *testing.T) {
			if err := validatePDFResourceObjectTypes(test.pdf, objectOffsets, resources, len(test.pdf)); err == nil {
				t.Fatal("invalid soft-mask resource was accepted")
			}
		})
	}

	mutatePageTree := func(oldValue, newValue string) ([]byte, []int) {
		t.Helper()
		mutated := bytes.Replace(output.Bytes(), []byte(oldValue), []byte(newValue), 1)
		if bytes.Equal(mutated, output.Bytes()) {
			t.Fatalf("page-tree mutation %q did not apply", oldValue)
		}
		updatedOffsets := append([]int(nil), objectOffsets...)
		delta := len(mutated) - output.Len()
		for number := 3; number < len(updatedOffsets); number++ {
			updatedOffsets[number] += delta
		}
		return mutated, updatedOffsets
	}
	commentedKids, commentedKidsOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [3 % page object\n 0\tR]")
	if err := validatePDFResourceObjectTypes(commentedKids, commentedKidsOffsets, resources, len(commentedKids)); err != nil {
		t.Fatalf("page tree /Kids with legal whitespace and comments was rejected: %v", err)
	}
	badKidsTail, badKidsTailOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [3 0 R] unexpected")
	if err := validatePDFResourceObjectTypes(badKidsTail, badKidsTailOffsets, resources, len(badKidsTail)); err == nil {
		t.Fatal("page tree /Kids array followed by bare data was accepted")
	}
	badKids, badKidsOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [4 0 R]")
	if err := validatePDFResourceObjectTypes(badKids, badKidsOffsets, resources, len(badKids)); err == nil {
		t.Fatal("page tree referencing a non-page object was accepted")
	}
	badKidsSyntax, badKidsSyntaxOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [3 0 R /Unexpected]")
	if err := validatePDFResourceObjectTypes(badKidsSyntax, badKidsSyntaxOffsets, resources, len(badKidsSyntax)); err == nil {
		t.Fatal("page tree /Kids array containing a non-reference value was accepted")
	}
	badKidsGeneration, badKidsGenerationOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [3 1 R]")
	if err := validatePDFResourceObjectTypes(badKidsGeneration, badKidsGenerationOffsets, resources, len(badKidsGeneration)); err == nil {
		t.Fatal("page tree /Kids array with a nonzero generation was accepted")
	}
	duplicateKids, duplicateKidsOffsets := mutatePageTree("/Kids [3 0 R]", "/Kids [3 0 R 3 0 R]")
	if err := validatePDFResourceObjectTypes(duplicateKids, duplicateKidsOffsets, resources, len(duplicateKids)); err == nil {
		t.Fatal("page tree listing a page more than once was accepted")
	}
	badPageCount, badPageCountOffsets := mutatePageTree("/Count 1", "/Count 2")
	if err := validatePDFResourceObjectTypes(badPageCount, badPageCountOffsets, resources, len(badPageCount)); err == nil {
		t.Fatal("page tree with an incorrect /Count was accepted")
	}
	duplicatePageCount, duplicatePageCountOffsets := mutatePageTree("/Count 1", "/Count 1 /Count 1")
	if err := validatePDFResourceObjectTypes(duplicatePageCount, duplicatePageCountOffsets, resources, len(duplicatePageCount)); err == nil {
		t.Fatal("page tree with duplicate /Count keys was accepted")
	}
	mutatePageObject := func(oldValue, newValue string) ([]byte, []int) {
		t.Helper()
		mutated := bytes.Replace(output.Bytes(), []byte(oldValue), []byte(newValue), 1)
		if bytes.Equal(mutated, output.Bytes()) {
			t.Fatalf("page dictionary mutation %q did not apply", oldValue)
		}
		updatedOffsets := append([]int(nil), objectOffsets...)
		delta := len(mutated) - output.Len()
		for number := 4; number < len(updatedOffsets); number++ {
			updatedOffsets[number] += delta
		}
		return mutated, updatedOffsets
	}

	commentedFontResource, commentedFontResourceOffsets := mutatePageObject(
		"/Font << /F1 5 0 R >>",
		"/Font << /F1 % font object\n 5\t0\fR >>",
	)

	commentedResourceCategory, commentedResourceCategoryOffsets := mutatePageObject(
		"/Font << /F1 5 0 R >>",
		"/Font % font category follows after a comment\n\f<< /F1 5 0 R >>",
	)
	if err := validatePDFResourceObjectTypes(commentedResourceCategory, commentedResourceCategoryOffsets, resources, len(commentedResourceCategory)); err != nil {
		t.Fatalf("resource category separated from its dictionary by a comment and PDF whitespace was rejected: %v", err)
	}
	if err := validatePDFResourceObjectTypes(commentedFontResource, commentedFontResourceOffsets, resources, len(commentedFontResource)); err != nil {
		t.Fatalf("resource dictionary with legal comments and PDF whitespace was rejected: %v", err)
	}

	nestedPageType, nestedPageTypeOffsets := mutatePageObject(
		"/Font << /F1 5 0 R >>",
		"/Font << /F1 5 0 R >> /Custom /Type /Nested << /Type /Custom >>",
	)
	if err := validatePDFResourceObjectTypes(nestedPageType, nestedPageTypeOffsets, resources, len(nestedPageType)); err != nil {
		t.Fatalf("page dictionary with a nested dictionary /Type key was rejected: %v", err)
	}

	badParent, badParentOffsets := mutatePageObject("/Parent 2 0 R", "/Parent 1 0 R")
	if err := validatePDFResourceObjectTypes(badParent, badParentOffsets, resources, len(badParent)); err == nil {
		t.Fatal("page with an incorrect /Parent reference was accepted")
	}

	// A valid two-page document must preserve the page-tree order and count.
	multiPageOutput := bytes.NewBuffer(append([]byte(nil), output.Bytes()...))
	multiPageOffsets := make([]int, 12)
	copy(multiPageOffsets, objectOffsets)
	multiPageOutput.WriteString("10 0 obj\n<< /Type /Page /Parent 2 0 R /Contents 11 0 R /Resources << >> >>\nendobj\n")
	multiPageOffsets[10] = bytes.Index(multiPageOutput.Bytes(), []byte("10 0 obj\n"))
	multiPageOutput.WriteString("11 0 obj\n<< /Length 1 >>\nstream\nx\nendstream\nendobj\n")
	multiPageOffsets[11] = bytes.Index(multiPageOutput.Bytes(), []byte("11 0 obj\n"))
	multiPageBytes := bytes.Replace(multiPageOutput.Bytes(), []byte("/Kids [3 0 R] /Count 1"), []byte("/Kids [3 0 R 10 0 R] /Count 2"), 1)
	if bytes.Equal(multiPageBytes, multiPageOutput.Bytes()) {
		t.Fatal("two-page page-tree mutation did not apply")
	}
	multiPageDelta := len(multiPageBytes) - multiPageOutput.Len()
	for number := 3; number < len(multiPageOffsets); number++ {
		if multiPageOffsets[number] > 0 {
			multiPageOffsets[number] += multiPageDelta
		}
	}
	multiPageResources := append(append([]pdfVectorPageResources(nil), resources...), pdfVectorPageResources{pageObject: 10, contentObject: 11})
	if err := validatePDFResourceObjectTypes(multiPageBytes, multiPageOffsets, multiPageResources, len(multiPageBytes)); err != nil {
		t.Fatalf("valid two-page page tree rejected: %v", err)
	}

	mutateObject := func(objectNumber int, oldValue, newValue string) ([]byte, []int) {
		t.Helper()
		if objectNumber <= 0 || objectNumber >= len(objectOffsets) {
			t.Fatalf("invalid object number %d for fixture mutation", objectNumber)
		}
		start := objectOffsets[objectNumber]
		end := output.Len()
		if objectNumber+1 < len(objectOffsets) {
			end = objectOffsets[objectNumber+1]
		}
		if start < 0 || end < start || end > output.Len() {
			t.Fatalf("invalid byte extent for object %d: [%d:%d]", objectNumber, start, end)
		}
		objectBytes := output.Bytes()[start:end]
		objectHeader := []byte(fmt.Sprintf("%d 0 obj", objectNumber))
		if !bytes.HasPrefix(objectBytes, objectHeader) {
			preview := objectBytes
			if len(preview) > 160 {
				preview = preview[:160]
			}
			t.Fatalf("object %d offset %d points to %q, not its indirect-object header", objectNumber, start, preview)
		}
		mutatedObject := bytes.Replace(objectBytes, []byte(oldValue), []byte(newValue), 1)
		if bytes.Equal(mutatedObject, objectBytes) {
			preview := objectBytes
			if len(preview) > 240 {
				preview = preview[:240]
			}
			t.Fatalf("object %d mutation %q did not apply within its [%d:%d] extent; object prefix %q; contains /SMask 8 0 R: %t",
				objectNumber, oldValue, start, end, preview, bytes.Contains(objectBytes, []byte("/SMask 8 0 R")))
		}
		mutated := make([]byte, 0, output.Len()+len(mutatedObject)-len(objectBytes))
		mutated = append(mutated, output.Bytes()[:start]...)
		mutated = append(mutated, mutatedObject...)
		mutated = append(mutated, output.Bytes()[end:]...)
		updatedOffsets := append([]int(nil), objectOffsets...)
		delta := len(mutatedObject) - len(objectBytes)
		for number := objectNumber + 1; number < len(updatedOffsets); number++ {
			updatedOffsets[number] += delta
		}
		return mutated, updatedOffsets
	}
	trailingRGB := append(append([]byte(nil), rgbSamples...), 0x00)
	trailingRGBStream, trailingRGBOffsets := mutateObject(
		7,
		fmt.Sprintf("/Filter /FlateDecode /Length %d /SMask 8 0 R >>\nstream\n%s\nendstream", len(rgbSamples), string(rgbSamples)),
		fmt.Sprintf("/Filter /FlateDecode /Length %d /SMask 8 0 R >>\nstream\n%s\nendstream", len(trailingRGB), string(trailingRGB)),
	)
	if err := validatePDFResourceObjectTypes(trailingRGBStream, trailingRGBOffsets, resources, len(trailingRGBStream)); err == nil {
		t.Fatal("Flate image stream with trailing bytes after its zlib member was accepted")
	}
	trailingAlpha := append(append([]byte(nil), alphaSamples...), 0x00)
	trailingAlphaStream, trailingAlphaOffsets := mutateObject(
		8,
		fmt.Sprintf("/Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", len(alphaSamples), string(alphaSamples)),
		fmt.Sprintf("/Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", len(trailingAlpha), string(trailingAlpha)),
	)
	if err := validatePDFResourceObjectTypes(trailingAlphaStream, trailingAlphaOffsets, resources, len(trailingAlphaStream)); err == nil {
		t.Fatal("Flate soft-mask stream with trailing bytes after its zlib member was accepted")
	}
	crlfFlateStream, crlfFlateOffsets := mutateObject(7, "\nstream\n", "\r\nstream\r\n")
	if err := validatePDFResourceObjectTypes(crlfFlateStream, crlfFlateOffsets, resources, len(crlfFlateStream)); err != nil {
		t.Fatalf("Flate image stream using CRLF delimiters was rejected: %v", err)
	}
	crFlateStream, crFlateOffsets := mutateObject(7, "\nstream\n", "\rstream\r")
	if err := validatePDFResourceObjectTypes(crFlateStream, crFlateOffsets, resources, len(crFlateStream)); err != nil {
		t.Fatalf("Flate image stream using CR delimiters was rejected: %v", err)
	}
	commentedLengthFlateStream, commentedLengthFlateOffsets := mutateObject(
		7,
		"7 0 obj\n<< ",
		"7 0 obj\n<< % /Length 1 is a comment, not a stream dictionary key\n ",
	)
	if err := validatePDFResourceObjectTypes(commentedLengthFlateStream, commentedLengthFlateOffsets, resources, len(commentedLengthFlateStream)); err != nil {
		t.Fatalf("Flate image stream with a commented-out decoy /Length was rejected: %v", err)
	}
	nestedLengthFlateStream, nestedLengthFlateOffsets := mutateObject(
		7,
		"/SMask 8 0 R >>",
		"/SMask 8 0 R /Metadata << /Length 1 >> >>",
	)
	if err := validatePDFResourceObjectTypes(nestedLengthFlateStream, nestedLengthFlateOffsets, resources, len(nestedLengthFlateStream)); err != nil {
		t.Fatalf("Flate image stream with a nested metadata /Length key was rejected: %v", err)
	}
	missingTopLevelLengthStream, missingTopLevelLengthOffsets := mutateObject(
		7,
		fmt.Sprintf("/Length %d", len(rgbSamples)),
		"/Metadata << /Length 1 >>",
	)
	if err := validatePDFResourceObjectTypes(missingTopLevelLengthStream, missingTopLevelLengthOffsets, resources, len(missingTopLevelLengthStream)); err == nil {
		t.Fatal("Flate image stream with only a nested metadata /Length key was accepted")
	}
	duplicateFontType, duplicateFontTypeOffsets := mutateObject(5, "/Type /Font", "/Type /Font /Type /Font")
	if err := validatePDFResourceObjectTypes(duplicateFontType, duplicateFontTypeOffsets, resources, len(duplicateFontType)); err == nil {
		t.Fatal("font object with duplicate /Type keys was accepted")
	}

	fontWithNestedEncodingType, fontWithNestedEncodingTypeOffsets := mutateObject(5, "/Type /Font", "/Type /Font /Encoding << /Type /Encoding /BaseEncoding /StandardEncoding >>")
	if err := validatePDFResourceObjectTypes(fontWithNestedEncodingType, fontWithNestedEncodingTypeOffsets, resources, len(fontWithNestedEncodingType)); err != nil {
		t.Fatalf("font object with a nested Encoding /Type was rejected: %v", err)
	}
	duplicateExtGStateType, duplicateExtGStateTypeOffsets := mutateObject(6, "/Type /ExtGState", "/Type /ExtGState /Type /Font")
	if err := validatePDFResourceObjectTypes(duplicateExtGStateType, duplicateExtGStateTypeOffsets, resources, len(duplicateExtGStateType)); err == nil {
		t.Fatal("ExtGState object with duplicate /Type keys was accepted")
	}
	duplicateImageSubtype, duplicateImageSubtypeOffsets := mutateObject(7, "/Subtype /Image", "/Subtype /Image /Subtype /Form")
	if err := validatePDFResourceObjectTypes(duplicateImageSubtype, duplicateImageSubtypeOffsets, resources, len(duplicateImageSubtype)); err == nil {
		t.Fatal("image object with duplicate /Subtype keys was accepted")
	}
	duplicateSoftMaskReference, duplicateSoftMaskReferenceOffsets := mutateObject(7, "/SMask 8 0 R", "/SMask 8 0 R /SMask 8 0 R")
	if err := validatePDFResourceObjectTypes(duplicateSoftMaskReference, duplicateSoftMaskReferenceOffsets, resources, len(duplicateSoftMaskReference)); err == nil {
		t.Fatal("image object with duplicate /SMask keys was accepted")
	}

	duplicateSoftMaskType, duplicateSoftMaskTypeOffsets := mutateObject(8, "/Type /XObject", "/Type /XObject /Type /Font")
	if err := validatePDFResourceObjectTypes(duplicateSoftMaskType, duplicateSoftMaskTypeOffsets, resources, len(duplicateSoftMaskType)); err == nil {
		t.Fatal("soft-mask image object with duplicate /Type keys was accepted")
	}
	missingSoftMaskType, missingSoftMaskTypeOffsets := mutateObject(8, "/Type /XObject", "/Type /Other")
	if err := validatePDFResourceObjectTypes(missingSoftMaskType, missingSoftMaskTypeOffsets, resources, len(missingSoftMaskType)); err == nil {
		t.Fatal("soft-mask image object without /Type /XObject was accepted")
	}

	duplicateContents, duplicateContentsOffsets := mutatePageObject("/Contents 4 0 R", "/Contents 4 0 R /Contents 4 0 R")
	if err := validatePDFResourceObjectTypes(duplicateContents, duplicateContentsOffsets, resources, len(duplicateContents)); err == nil {
		t.Fatal("page dictionary with duplicate /Contents keys was accepted")
	}
	duplicateResources, duplicateResourcesOffsets := mutatePageObject("/Resources <<", "/Resources << /Resources <<")
	if err := validatePDFResourceObjectTypes(duplicateResources, duplicateResourcesOffsets, resources, len(duplicateResources)); err == nil {
		t.Fatal("page dictionary with duplicate /Resources keys was accepted")
	}

	extraFontResource, extraFontResourceOffsets := mutatePageObject("/Font << /F1 5 0 R >>", "/Font << /F1 5 0 R /F2 5 0 R >>")
	if err := validatePDFResourceObjectTypes(extraFontResource, extraFontResourceOffsets, resources, len(extraFontResource)); err == nil {
		t.Fatal("page dictionary with an undeclared extra font resource was accepted")
	}
	wrongFontReference, wrongFontReferenceOffsets := mutatePageObject("/Font << /F1 5 0 R >>", "/Font << /F1 6 0 R >>")
	if err := validatePDFResourceObjectTypes(wrongFontReference, wrongFontReferenceOffsets, resources, len(wrongFontReference)); err == nil {
		t.Fatal("page dictionary with a font resource pointing to the wrong object was accepted")
	}
	fontResourceOutsideScope, fontResourceOutsideScopeOffsets := mutatePageObject("/Resources << /Font << /F1 5 0 R >>", "/Resources << >> /Font << /F1 5 0 R >>")
	if err := validatePDFResourceObjectTypes(fontResourceOutsideScope, fontResourceOutsideScopeOffsets, resources, len(fontResourceOutsideScope)); err == nil {
		t.Fatal("font resource dictionary outside /Resources was accepted")
	}
	fakeFontKeyInLiteral, fakeFontKeyInLiteralOffsets := mutatePageObject("/Resources <<", "/Note (/Font) /Resources <<")
	if err := validatePDFResourceObjectTypes(fakeFontKeyInLiteral, fakeFontKeyInLiteralOffsets, resources, len(fakeFontKeyInLiteral)); err != nil {
		t.Fatalf("valid page with a fake /Font key in a literal string was rejected: %v", err)
	}
	extraImageResource, extraImageResourceOffsets := mutatePageObject("/XObject << /Im1 7 0 R >>", "/XObject << /Im1 7 0 R /Im2 7 0 R >>")
	if err := validatePDFResourceObjectTypes(extraImageResource, extraImageResourceOffsets, resources, len(extraImageResource)); err == nil {
		t.Fatal("page dictionary with an undeclared extra image resource was accepted")
	}

	duplicateFontNameResources := append([]pdfVectorPageResources(nil), resources...)
	duplicateFontNameResources[0].fonts = append(append([]pdfFontReference(nil), resources[0].fonts...), resources[0].fonts[0])
	if err := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, duplicateFontNameResources, output.Len()); err == nil {
		t.Fatal("page with duplicate font resource names was accepted")
	}
	duplicateAlphaValueResources := append([]pdfVectorPageResources(nil), resources...)
	duplicateAlphaValueResources[0].alphas = append(append([]pdfAlphaReference(nil), resources[0].alphas...), resources[0].alphas[0])
	if err := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, duplicateAlphaValueResources, output.Len()); err == nil {
		t.Fatal("page with duplicate ExtGState resource names was accepted")
	}
	duplicateImageNameResources := append([]pdfVectorPageResources(nil), resources...)
	duplicateImageNameResources[0].images = append(append([]pdfImageResource(nil), resources[0].images...), resources[0].images[0])
	if err := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, duplicateImageNameResources, output.Len()); err == nil {
		t.Fatal("page with duplicate image resource names was accepted")
	}

	crossRoleCases := []struct {
		name   string
		mutate func([]pdfVectorPageResources)
	}{
		{
			name: "font aliases ExtGState",
			mutate: func(items []pdfVectorPageResources) {
				items[0].fonts[0].object = items[0].alphas[0].object
			},
		},
		{
			name: "ToUnicode aliases font",
			mutate: func(items []pdfVectorPageResources) {
				items[0].fonts[0].toUnicodeObject = items[0].fonts[0].object
			},
		},
		{
			name: "image aliases font",
			mutate: func(items []pdfVectorPageResources) {
				items[0].images[0].ObjectNumber = items[0].fonts[0].object
			},
		},
		{
			name: "soft mask aliases image",
			mutate: func(items []pdfVectorPageResources) {
				items[0].images[0].SoftMaskObjectNumber = items[0].images[0].ObjectNumber
			},
		},
		{
			name: "content aliases font",
			mutate: func(items []pdfVectorPageResources) {
				items[0].contentObject = items[0].fonts[0].object
			},
		},
	}
	for _, testCase := range crossRoleCases {
		t.Run(testCase.name, func(t *testing.T) {
			mutatedResources := append([]pdfVectorPageResources(nil), resources...)
			mutatedResources[0].fonts = append([]pdfFontReference(nil), resources[0].fonts...)
			mutatedResources[0].alphas = append([]pdfAlphaReference(nil), resources[0].alphas...)
			mutatedResources[0].images = append([]pdfImageResource(nil), resources[0].images...)
			testCase.mutate(mutatedResources)
			if err := validatePDFResourceObjectTypes(output.Bytes(), objectOffsets, mutatedResources, output.Len()); err == nil {
				t.Fatalf("cross-role object alias was accepted")
			}
		})
	}
	// Xref objectOffsets are indexed by object number, but PDF object definitions
	// may appear in any physical order in the file.
	outOfOrderOutput := new(bytes.Buffer)
	outOfOrderOffsets := make([]int, len(objectOffsets))
	for _, number := range []int{1, 2, 3, 4, 6, 5, 8, 7, 9} {
		outOfOrderOffsets[number] = outOfOrderOutput.Len()
		fmt.Fprintf(outOfOrderOutput, "%d 0 obj\n%s\nendobj\n", number, objects[number-1])
	}
	if err := validatePDFResourceObjectTypes(outOfOrderOutput.Bytes(), outOfOrderOffsets, resources, outOfOrderOutput.Len()); err != nil {
		t.Fatalf("valid resource object types serialized out of object-number order rejected: %v", err)
	}
	fakeLengthInLiteralString := bytes.Replace(output.Bytes(), []byte("<< /Length 7 >>"), []byte("<< /Note (/Length 1) /Length 7 >>"), 1)
	fakeLengthOffsets := append([]int(nil), objectOffsets...)
	lengthMutationDelta := len(fakeLengthInLiteralString) - output.Len()
	for number := 5; number < len(fakeLengthOffsets); number++ {
		fakeLengthOffsets[number] += lengthMutationDelta
	}
	if err := validatePDFResourceObjectTypes(fakeLengthInLiteralString, fakeLengthOffsets, resources, len(fakeLengthInLiteralString)); err != nil {
		t.Fatalf("valid stream with a fake /Length entry in a literal string was rejected: %v", err)
	}

	mutateContentObject := func(replacement string) ([]byte, []int) {
		t.Helper()
		mutated := bytes.Replace(output.Bytes(), []byte("<< /Length 7 >>"), []byte(replacement), 1)
		if bytes.Equal(mutated, output.Bytes()) {
			t.Fatal("content stream dictionary mutation did not apply")
		}
		updatedOffsets := append([]int(nil), objectOffsets...)
		delta := len(mutated) - output.Len()
		for number := 5; number < len(updatedOffsets); number++ {
			updatedOffsets[number] += delta
		}
		return mutated, updatedOffsets
	}
	duplicateLength, duplicateLengthOffsets := mutateContentObject("<< /Length 7 /Length 7 >>")
	if err := validatePDFResourceObjectTypes(duplicateLength, duplicateLengthOffsets, resources, len(duplicateLength)); err == nil {
		t.Fatal("stream dictionary with duplicate /Length keys was accepted")
	}
	indirectLength, indirectLengthOffsets := mutateContentObject("<< /Length 7 0 R >>")
	if err := validatePDFResourceObjectTypes(indirectLength, indirectLengthOffsets, resources, len(indirectLength)); err == nil {
		t.Fatal("stream dictionary with an indirect /Length value was accepted")
	}
	badObjectGeneration := append([]byte(nil), output.Bytes()...)
	fontObjectHeader := []byte("5 0 obj\n")
	fontHeaderIndex := bytes.Index(badObjectGeneration, fontObjectHeader)
	if fontHeaderIndex < 0 {
		t.Fatal("font object header not found")
	}
	copy(badObjectGeneration[fontHeaderIndex:fontHeaderIndex+len(fontObjectHeader)], []byte("5 1 obj\n"))
	if err := validatePDFResourceObjectTypes(badObjectGeneration, objectOffsets, resources, len(badObjectGeneration)); err == nil {
		t.Fatal("xref offset pointing to an object with a mismatched generation was accepted")
	}
	badOutput := bytes.Replace(output.Bytes(), []byte("/Type /Font"), []byte("/Type /Pages"), 1)
	if err := validatePDFResourceObjectTypes(badOutput, objectOffsets, resources, len(badOutput)); err == nil {
		t.Fatal("invalid font object type accepted")
	}
	fontTypePrefix := bytes.Replace(output.Bytes(), []byte("/Type /Font "), []byte("/Type /FontX"), 1)
	if err := validatePDFResourceObjectTypes(fontTypePrefix, objectOffsets, resources, len(fontTypePrefix)); err == nil {
		t.Fatal("font type name with an invalid token suffix was accepted")
	}
	fontTypeInLiteralString := bytes.Replace(output.Bytes(), []byte("<< /Type /Font /Subtype"), []byte("<< /Note (/Type /Font) /Type /Pages /Subtype"), 1)
	if err := validatePDFResourceObjectTypes(fontTypeInLiteralString, objectOffsets, resources, len(fontTypeInLiteralString)); err == nil {
		t.Fatal("font type text inside a literal string was accepted as a dictionary token")
	}
	fontTypeInComment := bytes.Replace(output.Bytes(), []byte("<< /Type /Font /Subtype"), []byte("<< /Note % /Type /Font\n /Type /Pages /Subtype"), 1)
	if err := validatePDFResourceObjectTypes(fontTypeInComment, objectOffsets, resources, len(fontTypeInComment)); err == nil {
		t.Fatal("font type text inside a comment was accepted as a dictionary token")
	}
	imageTypeOnlyInStream := bytes.Replace(output.Bytes(), []byte("/Type /XObject /Subtype /Image"), []byte("/Type /Font /Subtype /Image"), 1)
	imageTypeOnlyInStream = bytes.Replace(imageTypeOnlyInStream, []byte("compressed-rgb"), []byte("/Type /XObject"), 1)
	if err := validatePDFResourceObjectTypes(imageTypeOnlyInStream, objectOffsets, resources, len(imageTypeOnlyInStream)); err == nil {
		t.Fatal("image type text inside a stream payload was accepted as a dictionary token")
	}
	fontTypeOpeningBrace := bytes.Replace(output.Bytes(), []byte("/Type /Font "), []byte("/Type /Font{"), 1)
	if err := validatePDFResourceObjectTypes(fontTypeOpeningBrace, objectOffsets, resources, len(fontTypeOpeningBrace)); err != nil {
		t.Fatalf("font type followed by an opening-brace delimiter was rejected: %v", err)
	}
	fontTypeClosingBrace := bytes.Replace(output.Bytes(), []byte("/Type /Font "), []byte("/Type /Font}"), 1)
	if err := validatePDFResourceObjectTypes(fontTypeClosingBrace, objectOffsets, resources, len(fontTypeClosingBrace)); err != nil {
		t.Fatalf("font type followed by a closing-brace delimiter was rejected: %v", err)
	}
	badFontReference := bytes.Replace(output.Bytes(), []byte("/F1 5 0 R"), []byte("/F1 6 0 R"), 1)
	if err := validatePDFResourceObjectTypes(badFontReference, objectOffsets, resources, len(badFontReference)); err == nil {
		t.Fatal("page font resource pointing to a non-font object was accepted")
	}
	mutateObjectLength := func(objectNumber int, oldLength, newLength string) []byte {
		mutated := append([]byte(nil), output.Bytes()...)
		start := objectOffsets[objectNumber]
		end := len(mutated)
		if objectNumber+1 < len(objectOffsets) {
			end = objectOffsets[objectNumber+1]
		}
		object := mutated[start:end]
		oldEntry := []byte("/Length " + oldLength)
		if !bytes.Contains(object, oldEntry) {
			t.Fatalf("object %d does not contain expected length entry %q", objectNumber, oldEntry)
		}
		updated := bytes.Replace(object, oldEntry, []byte("/Length "+newLength), 1)
		if bytes.Equal(updated, object) || !bytes.Contains(updated, []byte("/Length "+newLength)) {
			t.Fatalf("object %d length mutation from %s to %s did not apply", objectNumber, oldLength, newLength)
		}
		copy(mutated[start:end], updated)
		return mutated
	}
	mutateObjectDictionary := func(objectNumber int, oldDictionary, newDictionary string) ([]byte, []int) {
		t.Helper()
		mutated := append([]byte(nil), output.Bytes()...)
		start := objectOffsets[objectNumber]
		end := len(mutated)
		if objectNumber+1 < len(objectOffsets) {
			end = objectOffsets[objectNumber+1]
		}
		object := mutated[start:end]
		if !bytes.Contains(object, []byte(oldDictionary)) {
			t.Fatalf("object %d does not contain expected dictionary %q", objectNumber, oldDictionary)
		}
		updated := bytes.Replace(object, []byte(oldDictionary), []byte(newDictionary), 1)
		result := make([]byte, 0, len(mutated)+len(updated)-len(object))
		result = append(result, mutated[:start]...)
		result = append(result, updated...)
		result = append(result, mutated[end:]...)
		updatedOffsets := append([]int(nil), objectOffsets...)
		delta := len(updated) - len(object)
		for number := objectNumber+1; number < len(updatedOffsets); number++ {
			if updatedOffsets[number] > 0 {
				updatedOffsets[number] += delta
			}
		}
		return result, updatedOffsets
	}
	// The EOL-inclusive compatibility form is valid for unfiltered streams.
	// A nested /Filter key must not be mistaken for a stream dictionary key.
	nestedFilterContent, nestedFilterOffsets := mutateObjectDictionary(
		4, "<< /Length 7 >>", "<< /Length 8 /Metadata << /Filter /FlateDecode >> >>",
	)
	if err := validatePDFResourceObjectTypes(nestedFilterContent, nestedFilterOffsets, resources, len(nestedFilterContent)); err != nil {
		t.Fatalf("unfiltered content stream with a nested /Filter key and EOL-inclusive length was rejected: %v", err)
	}
	topLevelFilterContent, topLevelFilterOffsets := mutateObjectDictionary(
		4, "<< /Length 7 >>", "<< /Length 8 /Filter /FlateDecode >>",
	)
	if err := validatePDFResourceObjectTypes(topLevelFilterContent, topLevelFilterOffsets, resources, len(topLevelFilterContent)); err == nil {
		t.Fatal("filtered content stream with an EOL-inclusive /Length was accepted")
	}
	crTerminatedContent, crTerminatedOffsets := mutateObjectDictionary(
		4, "<< /Length 7 >>\nstream\ncontent\nendstream",
		"<< /Length 7 >>\nstream\ncontent\rendstream",
	)
	if err := validatePDFResourceObjectTypes(crTerminatedContent, crTerminatedOffsets, resources, len(crTerminatedContent)); err != nil {
		t.Fatalf("content stream with a CR-only endstream delimiter was rejected: %v", err)
	}
	endstreamPrefixContent, endstreamPrefixOffsets := mutateObjectDictionary(
		4, "<< /Length 7 >>\nstream\ncontent\nendstream",
		"<< /Length 7 >>\nstream\ncontent\nendstreamX",
	)
	if err := validatePDFResourceObjectTypes(endstreamPrefixContent, endstreamPrefixOffsets, resources, len(endstreamPrefixContent)); err == nil {
		t.Fatal("content stream with trailing bytes attached to the endstream keyword was accepted")
	}
	badContentStreamLength := mutateObjectLength(4, "7", "6")
	if err := validatePDFResourceObjectTypes(badContentStreamLength, objectOffsets, resources, len(badContentStreamLength)); err == nil {
		t.Fatal("page content stream with a mismatched /Length was accepted")
	}
	badToUnicodeStreamLength := mutateObjectLength(9, "4", "3")
	if err := validatePDFResourceObjectTypes(badToUnicodeStreamLength, objectOffsets, resources, len(badToUnicodeStreamLength)); err == nil {
		t.Fatal("ToUnicode CMap stream with a mismatched /Length was accepted")
	}
	imageStreamLength := strconv.Itoa(len(rgbSamples))
	badImageStreamLength := mutateObjectLength(7, imageStreamLength, strconv.Itoa(len(rgbSamples)-1))
	if err := validatePDFResourceObjectTypes(badImageStreamLength, objectOffsets, resources, len(badImageStreamLength)); err == nil {
		t.Fatal("image stream with a mismatched /Length was accepted")
	}
	maskStreamLength := strconv.Itoa(len(alphaSamples))
	badMaskStreamLength := mutateObjectLength(8, maskStreamLength, strconv.Itoa(len(alphaSamples)+1))
	if err := validatePDFResourceObjectTypes(badMaskStreamLength, objectOffsets, resources, len(badMaskStreamLength)); err == nil {
		t.Fatal("soft-mask stream with a mismatched /Length was accepted")
	}
	badImageDimensions := bytes.Replace(output.Bytes(), []byte("/Width 1 /Height 1 /ColorSpace /DeviceRGB"), []byte("/Width 2 /Height 1 /ColorSpace /DeviceRGB"), 1)
	if err := validatePDFResourceObjectTypes(badImageDimensions, objectOffsets, resources, len(badImageDimensions)); err == nil {
		t.Fatal("image dimensions that differ from the declared resource were accepted")
	}
	badImageColorSpace := bytes.Replace(output.Bytes(), []byte("/ColorSpace /DeviceRGB /BitsPerComponent 8"), []byte("/ColorSpace /DeviceGray /BitsPerComponent 8"), 1)
	if err := validatePDFResourceObjectTypes(badImageColorSpace, objectOffsets, resources, len(badImageColorSpace)); err == nil {
		t.Fatal("image color space that differs from the declared resource was accepted")
	}
	badImageBitDepth := bytes.Replace(output.Bytes(), []byte("/BitsPerComponent 8 /Filter /FlateDecode"), []byte("/BitsPerComponent 1 /Filter /FlateDecode"), 1)
	if err := validatePDFResourceObjectTypes(badImageBitDepth, objectOffsets, resources, len(badImageBitDepth)); err == nil {
		t.Fatal("image with a non-8-bit sample depth was accepted")
	}
	badImageFilter := bytes.Replace(output.Bytes(), []byte("/Filter /FlateDecode"), []byte("/Filter /DCTDecode"), 1)
	if err := validatePDFResourceObjectTypes(badImageFilter, objectOffsets, resources, len(badImageFilter)); err == nil {
		t.Fatal("image stream with an unexpected filter was accepted")
	}
	badImageType := bytes.Replace(output.Bytes(), []byte("/Type /XObject /Subtype /Image"), []byte("/Type /Font /Subtype /Image"), 1)
	if err := validatePDFResourceObjectTypes(badImageType, objectOffsets, resources, len(badImageType)); err == nil {
		t.Fatal("image resource without an XObject type was accepted")
	}
	badMaskReference := bytes.Replace(output.Bytes(), []byte("/SMask 8 0 R"), []byte("/SMask 7 0 R"), 1)
	if err := validatePDFResourceObjectTypes(badMaskReference, objectOffsets, resources, len(badMaskReference)); err == nil {
		t.Fatal("image soft-mask reference pointing to its RGB image object was accepted")
	}
	badMaskDimensions := bytes.Replace(output.Bytes(), []byte("/Width 1 /Height 1 /ColorSpace /DeviceGray"), []byte("/Width 2 /Height 1 /ColorSpace /DeviceGray"), 1)
	if err := validatePDFResourceObjectTypes(badMaskDimensions, objectOffsets, resources, len(badMaskDimensions)); err == nil {
		t.Fatal("soft-mask dimensions that differ from the base image were accepted")
	}
	badMaskBitDepth := bytes.Replace(output.Bytes(), []byte("/ColorSpace /DeviceGray /BitsPerComponent 8"), []byte("/ColorSpace /DeviceGray /BitsPerComponent 1"), 1)
	if err := validatePDFResourceObjectTypes(badMaskBitDepth, objectOffsets, resources, len(badMaskBitDepth)); err == nil {
		t.Fatal("soft mask with a non-8-bit sample depth was accepted")
	}
	badUnicodeReference := bytes.Replace(output.Bytes(), []byte("/ToUnicode 9 0 R"), []byte("/ToUnicode 4 0 R"), 1)
	if err := validatePDFResourceObjectTypes(badUnicodeReference, objectOffsets, resources, len(badUnicodeReference)); err == nil {
		t.Fatal("font ToUnicode reference pointing to a page content stream was accepted")
	}
}
func TestValidatePDFObjectReferences(t *testing.T) {
	valid := []byte("1 0 obj\n<< /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Kids [3 0 R] >>\nendobj\n3 0 obj\n<< /Parent 2 0 R >>\nendobj\n")
	offsets := []int{0, 0, 34, 69}
	nonzeroGeneration := []byte("1 0 obj\n<< /Pages 2 1 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	nonzeroGenerationOffsets := []int{
		0,
		bytes.Index(nonzeroGeneration, []byte("1 0 obj")),
		bytes.Index(nonzeroGeneration, []byte("2 0 obj")),
		bytes.Index(nonzeroGeneration, []byte("3 0 obj")),
	}
	outOfOrderObjects := []byte("2 0 obj\n<< /Next 3 0 R >>\nendobj\n1 0 obj\n<< /Pages 2 0 R >>\nendobj\n3 0 obj\n<< /Parent 2 0 R >>\nendobj\n")
	outOfOrderOffsets := []int{
		0,
		bytes.Index(outOfOrderObjects, []byte("1 0 obj")),
		bytes.Index(outOfOrderObjects, []byte("2 0 obj")),
		bytes.Index(outOfOrderObjects, []byte("3 0 obj")),
	}
	rollingTokenWindow := []byte("1 0 obj\n<< /Flag true false null /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	rollingTokenOffsets := []int{
		0,
		bytes.Index(rollingTokenWindow, []byte("1 0 obj")),
		bytes.Index(rollingTokenWindow, []byte("2 0 obj")),
		bytes.Index(rollingTokenWindow, []byte("3 0 obj")),
	}
	cyclicReferences := []byte("1 0 obj\n<< /First 2 0 R /Second 3 0 R >>\nendobj\n2 0 obj\n<< /Shared 3 0 R >>\nendobj\n3 0 obj\n<< /Back 2 0 R >>\nendobj\n")
	cyclicReferenceOffsets := []int{
		0,
		bytes.Index(cyclicReferences, []byte("1 0 obj")),
		bytes.Index(cyclicReferences, []byte("2 0 obj")),
		bytes.Index(cyclicReferences, []byte("3 0 obj")),
	}
	tests := []struct {
		name    string
		output  []byte
		offsets []int
		wantErr bool
	}{
		{name: "all references resolve", output: valid, offsets: offsets},
		{name: "reference points outside object table", output: []byte("1 0 obj\n<< /Pages 9 0 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 0, 34, 67}, wantErr: true},
		{name: "zero object reference", output: []byte("1 0 obj\n<< /Pages 0 0 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 0, 34, 67}, wantErr: true},
		{name: "numeric glyph name is not an indirect reference", output: []byte("1 0 obj\n<< /Glyph0 0 R /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 0, 46, 79}},
		{name: "reference-like literal string is ignored", output: []byte("1 0 obj\n<< /Note (glyph0 0 R) /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Next 3 0 R >>\nendobj\n3 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 0, 53, 86}},
		{name: "existing object with unavailable nonzero generation is rejected", output: nonzeroGeneration, offsets: nonzeroGenerationOffsets, wantErr: true},
		{name: "references resolve when objects are serialized out of number order", output: outOfOrderObjects, offsets: outOfOrderOffsets},
		{name: "reference is recognized after more than three ordinary tokens", output: rollingTokenWindow, offsets: rollingTokenOffsets},
		{name: "shared and cyclic references remain reachable", output: cyclicReferences, offsets: cyclicReferenceOffsets},
		{name: "unreachable indirect object is rejected", output: []byte("1 0 obj\n<< /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Kids [3 0 R] >>\nendobj\n3 0 obj\n<< /Parent 2 0 R >>\nendobj\n4 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 0, 34, 69, 104}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFObjectReferences(test.output, test.offsets, len(test.output))
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFObjectReferences() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
	streamFixture := func(dictionaryReference string, lineEnding string) ([]byte, []int) {
		var output bytes.Buffer
		offsets := []int{0, 0, 0, 0}
		offsets[1] = output.Len()
		fmt.Fprintf(&output, "1 0 obj\n<< /Note (stream\n999 0 R) /Pages %s /Length 7 >>\nstream%s999 0 R%sendstream\nendobj\n", dictionaryReference, lineEnding, lineEnding)
		offsets[2] = output.Len()
		output.WriteString("2 0 obj\n<< /Next 3 0 R >>\nendobj\n")
		offsets[3] = output.Len()
		output.WriteString("3 0 obj\n<<>>\nendobj\n")
		return output.Bytes(), offsets
	}
	validCRLFStream, validCRLFOffsets := streamFixture("2 0 R", "\r\n")
	badReferenceAfterLiteralStreamWord, badReferenceOffsets := streamFixture("9 0 R", "\n")
	streamTests := []struct {
		name    string
		output  []byte
		offsets []int
		wantErr bool
	}{
		{name: "binary stream references are ignored with CRLF", output: validCRLFStream, offsets: validCRLFOffsets},
		{name: "stream keyword inside literal string does not hide dictionary references", output: badReferenceAfterLiteralStreamWord, offsets: badReferenceOffsets, wantErr: true},
	}
	for _, test := range streamTests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFObjectReferences(test.output, test.offsets, len(test.output))
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFObjectReferences() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestValidatePDFWrittenObjects(t *testing.T) {
	valid := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n2 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	tests := []struct {
		name    string
		output  []byte
		offsets []int
		wantErr bool
	}{
		{name: "valid sequential objects", output: valid, offsets: []int{0, 9, 29, 49}},
		{name: "valid objects serialized out of object-number order", output: []byte("%PDF-1.4\n2 0 obj\n<<>>\nendobj\n1 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n"), offsets: []int{0, 29, 9, 49}},
		{name: "missing offset", output: valid, offsets: []int{0, 9, 0, 49}, wantErr: true},
		{name: "duplicate offset", output: valid, offsets: []int{0, 9, 9, 49}, wantErr: true},
		{name: "offset points outside output", output: valid, offsets: []int{0, 9, 29, len(valid)}, wantErr: true},
		{name: "offset points to wrong object", output: valid, offsets: []int{0, 9, 29, 9}, wantErr: true},
		{name: "truncated object header", output: []byte("1 0"), offsets: []int{0, 0, 0, 1}, wantErr: true},
		{name: "missing final object terminator", output: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n2 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\n"), offsets: []int{0, 9, 29, 49}, wantErr: true},
		{name: "trailing bytes after final object terminator", output: append(append([]byte(nil), valid...), []byte("unexpected")...), offsets: []int{0, 9, 29, 49}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFWrittenObjects(test.output, test.offsets)
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFWrittenObjects() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
func TestValidatePDFObjectAllocations(t *testing.T) {
	tests := []struct {
		name      string
		resources []pdfVectorPageResources
		count     int
		wantErr   bool
	}{
		{name: "complete allocation", resources: []pdfVectorPageResources{{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 5, toUnicodeObject: 6}}, alphas: []pdfAlphaReference{{object: 7}}, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 8}}}}, count: 8},
		{name: "duplicate object number", resources: []pdfVectorPageResources{{pageObject: 3, contentObject: 4, images: []pdfImageResource{{ObjectNumber: 4}}}}, count: 4, wantErr: true},
		{name: "image and soft mask object collision", resources: []pdfVectorPageResources{{pageObject: 3, contentObject: 4, images: []pdfImageResource{{ObjectNumber: 5, SoftMaskObjectNumber: 5}}}}, count: 5, wantErr: true},
		{name: "object number below reserved range", resources: []pdfVectorPageResources{{pageObject: 1, contentObject: 4}}, count: 4, wantErr: true},
		{name: "object number beyond xref size", resources: []pdfVectorPageResources{{pageObject: 3, contentObject: 5}}, count: 4, wantErr: true},
		{name: "unallocated object number", resources: []pdfVectorPageResources{{pageObject: 3, contentObject: 5}}, count: 5, wantErr: true},
		{name: "shared font changes ToUnicode object", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 9}}},
		}, count: 9, wantErr: true},
		{name: "shared font changes from no ToUnicode to ToUnicode", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8}}},
		}, count: 8, wantErr: true},
		{name: "shared font retains same ToUnicode object", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8}}},
		}, count: 8},
		{name: "shared font object changes serialization semantics", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, serializationKey: "Helvetica/EncodingA"}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 7, serializationKey: "Helvetica/EncodingB"}}},
		}, count: 7, wantErr: true},
		{name: "shared ToUnicode object changes stream bytes", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8, toUnicodeDigest: sha256.Sum256([]byte("cmap-a"))}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 9, toUnicodeObject: 8, toUnicodeDigest: sha256.Sum256([]byte("cmap-b"))}}},
		}, count: 9, wantErr: true},
		{name: "shared ToUnicode object rejects digest collision with different stream bytes", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8, toUnicodeDigest: [32]byte{1}, toUnicode: []byte("cmap-a")}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 9, toUnicodeObject: 8, toUnicodeDigest: [32]byte{1}, toUnicode: []byte("cmap-b")}}},
		}, count: 9, wantErr: true},
		{name: "shared ToUnicode object retains stream bytes", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{object: 7, toUnicodeObject: 8, toUnicodeDigest: sha256.Sum256([]byte("cmap"))}}},
			{pageObject: 5, contentObject: 6, fonts: []pdfFontReference{{object: 9, toUnicodeObject: 8, toUnicodeDigest: sha256.Sum256([]byte("cmap"))}}},
		}, count: 9},
		{name: "shared alpha object changes value", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, alphas: []pdfAlphaReference{{value: 128, object: 7}}},
			{pageObject: 5, contentObject: 6, alphas: []pdfAlphaReference{{value: 64, object: 7}}},
		}, count: 7, wantErr: true},
		{name: "shared alpha object retains same value", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, alphas: []pdfAlphaReference{{value: 128, object: 7}}},
			{pageObject: 5, contentObject: 6, alphas: []pdfAlphaReference{{value: 128, object: 7}}},
		}, count: 7},
		{name: "shared image object changes samples", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7}}},
			{pageObject: 5, contentObject: 6, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{4, 5, 6}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7}}},
		}, count: 7, wantErr: true},
		{name: "shared image object retains identical samples", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7}}},
			{pageObject: 5, contentObject: 6, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7}}},
		}, count: 7},
		{name: "shared soft mask changes alpha samples", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7, SoftMaskObjectNumber: 8}}},
			{pageObject: 5, contentObject: 6, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{4, 5, 6}, Alpha: []byte{64}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 9, SoftMaskObjectNumber: 8}}},
		}, count: 9, wantErr: true},
		{name: "shared soft mask retains identical alpha samples", resources: []pdfVectorPageResources{
			{pageObject: 3, contentObject: 4, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7, SoftMaskObjectNumber: 8}}},
			{pageObject: 5, contentObject: 6, images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{4, 5, 6}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 9, SoftMaskObjectNumber: 8}}},
		}, count: 9},
		{name: "negative object count", count: -1, wantErr: true},
		{name: "minimum object count", count: 1, wantErr: true},
		{name: "maximum integer object count", count: int(^uint(0) >> 1), wantErr: true},
		{name: "unbacked huge object count", count: int(^uint(0)>>1) - 1, wantErr: true},
		{name: "missing page object", resources: []pdfVectorPageResources{{contentObject: 3}}, count: 3, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFObjectAllocations(test.resources, test.count)
			if (err != nil) != test.wantErr {
				t.Fatalf("validatePDFObjectAllocations() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
func TestBuildVectorPagesPDFRejectsUnresolvedImageReferences(t *testing.T) {
	validImage := pdfImageResource{Name: "Im1", Width: 1, Height: 1, RGB: []byte{10, 20, 30}, ColorSpace: graphics.ImageColorSpaceRGB}
	tests := []struct {
		name    string
		content []byte
		images  []pdfImageResource
	}{
		{name: "missing image resource", content: []byte("q\n/Im2 Do\nQ\n"), images: []pdfImageResource{validImage}},
		{name: "missing resource operand", content: []byte("q\nDo\nQ\n"), images: []pdfImageResource{validImage}},
		{name: "unsafe image resource operand", content: []byte("q\n/Im/1 Do\nQ\n"), images: []pdfImageResource{validImage}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildVectorPagesPDF([]pdfVectorPage{{content: test.content, images: test.images}}, 10, 10)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("buildVectorPagesPDF error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}

func TestBuildVectorPagesPDFAcceptsResolvedImageReferences(t *testing.T) {
	image := pdfImageResource{Name: "Im1", Width: 1, Height: 1, RGB: []byte{10, 20, 30}, ColorSpace: graphics.ImageColorSpaceRGB}
	content := []byte("q\n/Im1 Do\nQ\n")
	if _, err := buildVectorPagesPDF([]pdfVectorPage{{content: content, images: []pdfImageResource{image}}}, 10, 10); err != nil {
		t.Fatalf("buildVectorPagesPDF returned error for a resolved image reference: %v", err)
	}
}
func TestBuildVectorPagesPDFRejectsInvalidImageResources(t *testing.T) {
	valid := pdfImageResource{Name: "Im1", Width: 2, Height: 1, RGB: []byte{255, 0, 0, 0, 255, 0}, ColorSpace: graphics.ImageColorSpaceRGB}
	tests := []struct {
		name   string
		images []pdfImageResource
	}{
		{name: "empty resource name", images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{0, 0, 0}}}},
		{name: "resource name with delimiter", images: []pdfImageResource{{Name: "Im/1", Width: 1, Height: 1, RGB: []byte{0, 0, 0}}}},
		{name: "resource name with whitespace", images: []pdfImageResource{{Name: "Im 1", Width: 1, Height: 1, RGB: []byte{0, 0, 0}}}},
		{name: "resource name with non-ASCII byte", images: []pdfImageResource{{Name: "Imé", Width: 1, Height: 1, RGB: []byte{0, 0, 0}}}},
		{name: "zero width", images: []pdfImageResource{{Name: "Im1", Width: 0, Height: 1, RGB: []byte{0, 0, 0}}}},
		{name: "negative height", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: -1}}},
		{name: "short RGB data", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{0, 0}}}},
		{name: "long RGB data", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{0, 0, 0, 0}}}},
		{name: "short alpha data", images: []pdfImageResource{{Name: "Im1", Width: 2, Height: 1, RGB: []byte{0, 0, 0, 0, 0, 0}, Alpha: []byte{255}}}},
		{name: "long alpha data", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{0, 0, 0}, Alpha: []byte{255, 0}}}},
		{name: "duplicate resource names", images: []pdfImageResource{valid, valid}},
		{name: "dimension overflow", images: []pdfImageResource{{Name: "Im1", Width: int(^uint(0) >> 1), Height: int(^uint(0) >> 1)}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildVectorPagesPDF([]pdfVectorPage{{images: test.images}}, 10, 10)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("buildVectorPagesPDF error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}

func BenchmarkSharePDFPageImageSamples(b *testing.B) {
	for _, pageCount := range []int{4, 64, 256} {
		for _, unique := range []bool{false, true} {
			name := fmt.Sprintf("pages-%d/repeated", pageCount)
			if unique {
				name = fmt.Sprintf("pages-%d/unique", pageCount)
			}
			b.Run(name, func(b *testing.B) {
				const sampleBytes = 1023
				pages := make([]pdfVectorPage, pageCount)
				originals := make([][]byte, pageCount)
				for pageIndex := range pages {
					samples := make([]byte, sampleBytes)
					for sampleIndex := range samples {
						samples[sampleIndex] = byte((sampleIndex*31 + pageIndex*17) % 256)
					}
					if !unique && pageIndex > 0 {
						samples = append([]byte(nil), originals[0]...)
					}
					originals[pageIndex] = samples
					pages[pageIndex].images = []pdfImageResource{{
						Name: fmt.Sprintf("Im%d", pageIndex+1), Width: sampleBytes / 3, Height: 1,
						RGB: samples, ColorSpace: graphics.ImageColorSpaceRGB,
					}}
				}
				b.ReportAllocs()
				b.SetBytes(int64(pageCount * sampleBytes))
				b.ResetTimer()
				for iteration := 0; iteration < b.N; iteration++ {
					for pageIndex := range pages {
						pages[pageIndex].images[0].RGB = originals[pageIndex]
					}
					sharePDFPageImageSamples(pages)
				}
			})
		}
	}
}

func TestSharePDFPageImageSamples(t *testing.T) {
	firstRGB := []byte{12, 34, 56}
	secondRGB := append([]byte(nil), firstRGB...)
	firstAlpha := []byte{128}
	secondAlpha := append([]byte(nil), firstAlpha...)
	pages := []pdfVectorPage{
		{images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: firstRGB, Alpha: firstAlpha, ColorSpace: graphics.ImageColorSpaceRGB}}},
		{images: []pdfImageResource{{Name: "Im2", Width: 1, Height: 1, RGB: secondRGB, Alpha: secondAlpha, ColorSpace: graphics.ImageColorSpaceRGB}}},
	}
	sharePDFPageImageSamples(pages)
	if &pages[0].images[0].RGB[0] != &pages[1].images[0].RGB[0] {
		t.Fatal("identical RGB sample buffers were not shared")
	}
	if &pages[0].images[0].Alpha[0] != &pages[1].images[0].Alpha[0] {
		t.Fatal("identical alpha sample buffers were not shared")
	}

	pages = []pdfVectorPage{
		{images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB}}},
		{images: []pdfImageResource{{Width: 1, Height: 1, RGB: []byte{1, 2, 4}, ColorSpace: graphics.ImageColorSpaceRGB}}},
		{images: []pdfImageResource{{Width: 1, Height: 1, Gray: []byte{1}, ColorSpace: graphics.ImageColorSpaceGray}}},
	}
	sharePDFPageImageSamples(pages)
	if &pages[0].images[0].RGB[0] == &pages[1].images[0].RGB[0] {
		t.Fatal("different RGB samples unexpectedly share a buffer")
	}
	if pages[0].images[0].RGB[0] != 1 || pages[1].images[0].RGB[2] != 4 {
		t.Fatal("sharing changed image sample contents")
	}
	if &pages[0].images[0].RGB[0] == &pages[2].images[0].Gray[0] {
		t.Fatal("different color spaces unexpectedly share a buffer")
	}
}

func samplePlaneReferenceCount(index map[[32]byte][]pdfImageSamplePlaneReference) int {
	count := 0
	for _, bucket := range index {
		count += len(bucket)
	}
	return count
}

func TestPDFImageSamplePlaneIndexHandlesDigestCollisions(t *testing.T) {
	firstSamples := []byte{1, 2, 3}
	digest := pdfImageResourceDigestParts(1, 1, false, sha256.Sum256(firstSamples), [32]byte{})
	index := map[[32]byte][]pdfImageSamplePlaneReference{
		digest: {{width: 1, height: 1, samples: []byte{9, 9, 9}}},
	}
	if got := sharePDFImageSamplePlane(index, 1, 1, firstSamples); &got[0] != &firstSamples[0] {
		t.Fatal("digest collision unexpectedly reused different samples")
	}
	canonical := index[digest][1].samples
	if got := sharePDFImageSamplePlane(index, 1, 1, firstSamples); &got[0] != &canonical[0] {
		t.Fatal("sample bytes in a digest bucket were not canonicalized")
	}
	if !bytes.Equal(canonical, firstSamples) {
		t.Fatal("collision bucket changed canonical sample contents")
	}
}

func TestPDFPageImageSampleSetSharesSamplesIncrementally(t *testing.T) {
	set := newPDFPageImageSampleSet()
	first := pdfVectorPage{images: []pdfImageResource{{
		Name: "Im1", Width: 2, Height: 1, RGB: []byte{12, 34, 56, 78, 90, 123},
		Alpha: []byte{255, 128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 101,
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Name: "Im2", Width: 2, Height: 1, RGB: []byte{12, 34, 56, 78, 90, 123},
		Alpha: []byte{255, 128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 202,
	}}}
	set.sharePage(&first)
	canonicalRGB := &first.images[0].RGB[0]
	canonicalAlpha := &first.images[0].Alpha[0]
	set.sharePage(&second)
	if &second.images[0].RGB[0] != canonicalRGB {
		t.Fatal("second page did not immediately reuse the first page RGB samples")
	}
	if &second.images[0].Alpha[0] != canonicalAlpha {
		t.Fatal("second page did not immediately reuse the first page alpha samples")
	}
	if second.images[0].Name != "Im2" || second.images[0].ObjectNumber != 202 {
		t.Fatalf("sharing changed page-local image metadata: name=%q object=%d", second.images[0].Name, second.images[0].ObjectNumber)
	}
	if samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.alphaPlanes) != 2 {
		t.Fatalf("unique sample plane count = %d, want 2", samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes))
	}

	third := pdfVectorPage{images: []pdfImageResource{{
		Name: "Im3", Width: 2, Height: 1, RGB: []byte{12, 34, 56, 78, 90, 124},
		Alpha: []byte{255, 128}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}}
	set.sharePage(&third)
	if &third.images[0].RGB[0] == canonicalRGB {
		t.Fatal("different image samples unexpectedly reused the canonical RGB buffer")
	}
	if samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes) != 3 {
		t.Fatalf("unique sample plane count after distinct image = %d, want 3", samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes))
	}
}

func TestPDFPageImageSampleSetReleasePreservesPageSamples(t *testing.T) {
	set := newPDFPageImageSampleSet()
	first := pdfVectorPage{images: []pdfImageResource{{
		Width: 1, Height: 1, RGB: []byte{10, 20, 30},
		Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Width: 1, Height: 1, RGB: []byte{10, 20, 30},
		Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}}
	set.sharePage(&first)
	set.sharePage(&second)
	if &first.images[0].RGB[0] != &second.images[0].RGB[0] ||
		&first.images[0].Alpha[0] != &second.images[0].Alpha[0] {
		t.Fatal("test pages did not share canonical sample buffers before release")
	}

	set.release()
	if set.rgbPlanes != nil || set.grayPlanes != nil || set.alphaPlanes != nil {
		t.Fatal("release retained one or more sample-plane lookup indexes")
	}
	if !bytes.Equal(first.images[0].RGB, []byte{10, 20, 30}) ||
		!bytes.Equal(second.images[0].RGB, []byte{10, 20, 30}) ||
		!bytes.Equal(first.images[0].Alpha, []byte{128}) ||
		!bytes.Equal(second.images[0].Alpha, []byte{128}) {
		t.Fatal("release changed or invalidated page-owned image samples")
	}
	set.release()
}


func TestSharePDFPageImageSamplesSharesManyRepeatedPages(t *testing.T) {
	const pageCount = 128
	pages := make([]pdfVectorPage, pageCount)
	for pageIndex := range pages {
		samples := []byte{17, 34, 51, 68, 85, 102}
		if pageIndex > 0 {
			samples = append([]byte(nil), samples...)
		}
		pages[pageIndex].images = []pdfImageResource{{
			Name: fmt.Sprintf("Im%d", pageIndex+1), Width: 2, Height: 1,
			RGB: samples, ColorSpace: graphics.ImageColorSpaceRGB,
		}}
	}
	sharePDFPageImageSamples(pages)
	canonical := &pages[0].images[0].RGB[0]
	for pageIndex := 1; pageIndex < len(pages); pageIndex++ {
		if &pages[pageIndex].images[0].RGB[0] != canonical {
			t.Fatalf("page %d did not reuse the canonical RGB sample buffer", pageIndex+1)
		}
	}
}

func TestBuildVectorPagesPDFDoesNotMutateCallerImageResources(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("/ImA Do\n"),
			images: []pdfImageResource{{
				Name: "ImA", Width: 1, Height: 1, RGB: []byte{12, 34, 56},
				Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB,
				ObjectNumber: 777, SoftMaskObjectNumber: 778,
			}},
		},
		{
			content: []byte("/ImB Do\n"),
			images: []pdfImageResource{{
				Name: "ImB", Width: 1, Height: 1, RGB: []byte{65, 43, 21},
				Alpha: []byte{192}, ColorSpace: graphics.ImageColorSpaceRGB,
				ObjectNumber: 779, SoftMaskObjectNumber: 780,
			}},
		},
	}
	if _, err := buildVectorPagesPDF(pages, 100, 100); err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}
	want := [][2]int{{777, 778}, {779, 780}}
	for pageIndex := range pages {
		image := pages[pageIndex].images[0]
		if image.ObjectNumber != want[pageIndex][0] || image.SoftMaskObjectNumber != want[pageIndex][1] {
			t.Fatalf("page %d caller image object numbers = (%d, %d), want unchanged (%d, %d)",
				pageIndex+1, image.ObjectNumber, image.SoftMaskObjectNumber,
				want[pageIndex][0], want[pageIndex][1])
		}
	}
}

func TestBuildVectorPagesPDFReusesIdenticalImageResourcesAcrossPages(t *testing.T) {
	pixels := []byte{12, 34, 56}
	alpha := []byte{128}
	pages := []pdfVectorPage{
		{
			content: []byte("/ImA Do\n"),
			images: []pdfImageResource{{
				Name: "ImA", Width: 1, Height: 1, RGB: append([]byte(nil), pixels...),
				Alpha: append([]byte(nil), alpha...), ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			content: []byte("/ImB Do\n"),
			images: []pdfImageResource{{
				Name: "ImB", Width: 1, Height: 1, RGB: append([]byte(nil), pixels...),
				Alpha: append([]byte(nil), alpha...), ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
	}
	output, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(output, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(output[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(output[start : start+end])
	}
	imageReference := func(pageNumber int, name string) int {
		t.Helper()
		body := objectBody(pageNumber)
		prefix := []byte("/" + name + " ")
		start := bytes.Index([]byte(body), prefix)
		if start < 0 {
			t.Fatalf("page %d does not reference %s: %s", pageNumber, name, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[start+len(prefix):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse image reference on page %d: %v", pageNumber, err)
		}
		return object
	}
	firstImage := imageReference(3, "ImA")
	secondImage := imageReference(5, "ImB")
	if firstImage != secondImage {
		t.Fatalf("identical cross-page image objects = %d and %d; want shared object", firstImage, secondImage)
	}
	imageBody := objectBody(firstImage)
	maskIndex := strings.Index(imageBody, "/SMask ")
	if maskIndex < 0 {
		t.Fatalf("shared image has no soft mask: %s", imageBody)
	}
	var softMask int
	if _, err := fmt.Sscanf(imageBody[maskIndex+len("/SMask "):], "%d 0 R", &softMask); err != nil {
		t.Fatalf("parse shared image soft mask: %v", err)
	}
	if softMask <= 0 {
		t.Fatalf("shared image soft mask object = %d; want positive object number", softMask)
	}
	if got := bytes.Count(output, []byte(fmt.Sprintf("%d 0 obj\n", firstImage))); got != 1 {
		t.Fatalf("shared image object definition count = %d; want 1", got)
	}
	if got := bytes.Count(output, []byte(fmt.Sprintf("%d 0 obj\n", softMask))); got != 1 {
		t.Fatalf("shared soft-mask object definition count = %d; want 1", got)
	}
}

func TestBuildVectorPagesPDFReusesOpaqueGrayAndRGBImagesAcrossPages(t *testing.T) {
	tests := []struct {
		name      string
		color     graphics.ImageColorSpace
		rgb       []byte
		gray      []byte
	}{
		{name: "gray", color: graphics.ImageColorSpaceGray, gray: []byte{42}},
		{name: "rgb", color: graphics.ImageColorSpaceRGB, rgb: []byte{12, 34, 56}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pages := []pdfVectorPage{
				{content: []byte("/First Do\n"), images: []pdfImageResource{{
					Name: "First", Width: 1, Height: 1, ColorSpace: tt.color,
					RGB: append([]byte(nil), tt.rgb...), Gray: append([]byte(nil), tt.gray...),
				}}},
				{content: []byte("/Second Do\n"), images: []pdfImageResource{{
					Name: "Second", Width: 1, Height: 1, ColorSpace: tt.color,
					RGB: append([]byte(nil), tt.rgb...), Gray: append([]byte(nil), tt.gray...),
				}}},
			}
			output, err := buildVectorPagesPDF(pages, 10, 10)
			if err != nil {
				t.Fatal(err)
			}
			pageImageObject := func(pageObject int, name string) int {
				t.Helper()
				header := []byte(fmt.Sprintf("%d 0 obj\n", pageObject))
				start := bytes.Index(output, header)
				if start < 0 {
					t.Fatalf("page object %d missing", pageObject)
				}
				start += len(header)
				end := bytes.Index(output[start:], []byte("\nendobj"))
				if end < 0 {
					t.Fatalf("page object %d has no endobj", pageObject)
				}
				body := output[start : start+end]
				prefix := []byte("/" + name + " ")
				ref := bytes.Index(body, prefix)
				if ref < 0 {
					t.Fatalf("page object %d does not reference %s: %s", pageObject, name, body)
				}
				var object int
				if _, err := fmt.Sscanf(string(body[ref+len(prefix):]), "%d 0 R", &object); err != nil {
					t.Fatalf("parse image reference: %v", err)
				}
				return object
			}
			first := pageImageObject(3, "First")
			second := pageImageObject(5, "Second")
			if first != second {
				t.Fatalf("identical opaque %s images use objects %d and %d", tt.name, first, second)
			}
			if got := bytes.Count(output, []byte(fmt.Sprintf("%d 0 obj\n", first))); got != 1 {
				t.Fatalf("shared image object definition count = %d; want 1", got)
			}
		})
	}
}

func TestBuildVectorPagesPDFDoesNotReuseImagesAcrossColorSpaces(t *testing.T) {
	pages := []pdfVectorPage{
		{content: []byte("/Gray Do\n"), images: []pdfImageResource{{
			Name: "Gray", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceGray,
			Gray: []byte{42},
		}}},
		{content: []byte("/RGB Do\n"), images: []pdfImageResource{{
			Name: "RGB", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{42, 0, 0},
		}}},
	}
	output, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	imageObject := func(pageObject int, name string) int {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", pageObject))
		start := bytes.Index(output, header)
		if start < 0 {
			t.Fatalf("page object %d missing", pageObject)
		}
		start += len(header)
		end := bytes.Index(output[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("page object %d has no endobj", pageObject)
		}
		body := output[start : start+end]
		ref := bytes.Index(body, []byte("/"+name+" "))
		if ref < 0 {
			t.Fatalf("page object %d does not reference %s", pageObject, name)
		}
		var object int
		if _, err := fmt.Sscanf(string(body[ref+len(name)+2:]), "%d 0 R", &object); err != nil {
			t.Fatalf("parse image object: %v", err)
		}
		return object
	}
	grayObject := imageObject(3, "Gray")
	rgbObject := imageObject(5, "RGB")
	if grayObject == rgbObject {
		t.Fatalf("DeviceGray and DeviceRGB images incorrectly share object %d", grayObject)
	}
}

func TestBuildVectorPagesPDFKeepsImageAndSoftMaskResourcesPageLocal(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("/GS128 gs\n/Im1 Do\n"),
			images: []pdfImageResource{{
				Name: "Im1", Width: 1, Height: 1,
				RGB: []byte{255, 0, 0}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			content: []byte("/Im1 Do\n"),
			images: []pdfImageResource{{
				Name: "Im1", Width: 1, Height: 1,
				RGB: []byte{0, 0, 255}, ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatal(err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte("\nendobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	imageReference := func(pageNumber int) int {
		t.Helper()
		body := objectBody(pageNumber)
		const resource = "/XObject << /Im1 "
		start := strings.Index(body, resource)
		if start < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageNumber, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(resource):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageNumber, err)
		}
		return number
	}

	firstImage := imageReference(3)
	secondImage := imageReference(5)
	if firstImage == secondImage {
		t.Fatalf("both pages reference image object %d; want independent page-local XObjects", firstImage)
	}
	firstImageBody := objectBody(firstImage)
	secondImageBody := objectBody(secondImage)
	if !strings.Contains(firstImageBody, "/SMask ") {
		t.Fatalf("transparent page image has no soft-mask reference: %s", firstImageBody)
	}
	if strings.Contains(secondImageBody, "/SMask ") {
		t.Fatalf("opaque page image unexpectedly references a soft mask: %s", secondImageBody)
	}
	var maskObject int
	if _, err := fmt.Sscanf(firstImageBody[strings.Index(firstImageBody, "/SMask "):], "/SMask %d 0 R", &maskObject); err != nil {
		t.Fatalf("parse first page soft-mask reference: %v", err)
	}
	if !strings.Contains(objectBody(maskObject), "/ColorSpace /DeviceGray") {
		t.Fatalf("first page soft-mask reference %d is not a grayscale image object", maskObject)
	}

	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("RGB image streams = %d; want 2", len(rgbStreams))
	}
	if !bytes.Equal(rgbStreams[0], []byte{255, 0, 0}) {
		t.Fatalf("first page RGB data = %v; want red", rgbStreams[0])
	}
	if !bytes.Equal(rgbStreams[1], []byte{0, 0, 255}) {
		t.Fatalf("second page RGB data = %v; want blue", rgbStreams[1])
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 || !bytes.Equal(maskStreams[0], []byte{128}) {
		t.Fatalf("page-local soft-mask streams = %v; want one alpha sample [128]", maskStreams)
	}
	if got := strings.Count(objectBody(3), "/ExtGState <<"); got != 1 {
		t.Fatalf("first page ExtGState dictionaries = %d; want 1", got)
	}
	if got := strings.Count(objectBody(5), "/ExtGState <<"); got != 0 {
		t.Fatalf("second page unexpectedly has %d ExtGState dictionaries", got)
	}
}


func TestBuildVectorPagesPDFDoesNotMutateCallerFontResources(t *testing.T) {
	toUnicode := []byte("begincmap\nendcmap")
	fonts := map[string]pdfFontResource{
		"F1": {
			BaseFont: "Helvetica", ToUnicode: toUnicode,
			ToUnicodeObjectNumber: 71,
		},
	}
	pages := []pdfVectorPage{{
		content: []byte("/F1 12 Tf\n"),
		fonts: fonts,
	}}
	first, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("first PDF build: %v", err)
	}
	second, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("second PDF build: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("reusing the same page resources produced different PDF output")
	}
	if got := fonts["F1"].ToUnicodeObjectNumber; got != 71 {
		t.Fatalf("caller ToUnicode object number = %d; want unchanged value 71", got)
	}
	if !bytes.Equal(fonts["F1"].ToUnicode, toUnicode) {
		t.Fatal("caller ToUnicode bytes were modified")
	}

	const workers = 12
	outputs := make([][]byte, workers)
	errs := make([]error, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for index := range outputs {
		go func(index int) {
			defer wait.Done()
			outputs[index], errs[index] = buildVectorPagesPDF(pages, 10, 10)
		}(index)
	}
	wait.Wait()
	for index, output := range outputs {
		if errs[index] != nil {
			t.Fatalf("concurrent worker %d: %v", index, errs[index])
		}
		if !bytes.Equal(output, first) {
			t.Fatalf("concurrent worker %d produced different PDF output", index)
		}
	}
	if got := fonts["F1"].ToUnicodeObjectNumber; got != 71 {
		t.Fatalf("caller ToUnicode object number after concurrent builds = %d; want 71", got)
	}
}

func TestBuildVectorPagesPDFKeepsFontAndToUnicodeResourcesPageLocal(t *testing.T) {
	firstCMap := pdfToUnicodeCMap(map[byte]rune{65: 'Á'})
	secondCMap := pdfToUnicodeCMap(map[byte]rune{65: 'Å'})
	firstEncoding, secondEncoding := [256]string{}, [256]string{}
	for code := 0; code < 256; code++ {
		name, ok := graphics.StandardEncodingGlyphName(byte(code))
		if !ok {
			name = ""
		}
		firstEncoding[code], secondEncoding[code] = name, name
	}
	firstEncoding[65] = "Aacute"
	secondEncoding[65] = "Aring"
	pages := []pdfVectorPage{
		{
			content: []byte("/F1 12 Tf\n"),
			fonts: map[string]pdfFontResource{
				"F1": {BaseFont: "Helvetica", Encoding: firstEncoding, EncodingSet: true, ToUnicode: firstCMap},
			},
		},
		{
			content: []byte("/F1 12 Tf\n"),
			fonts: map[string]pdfFontResource{
				"F1": {BaseFont: "Courier", Encoding: secondEncoding, EncodingSet: true, ToUnicode: secondCMap},
			},
		},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatal(err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], []byte("\nendobj"))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}
	pageFontReference := func(pageObject int) int {
		t.Helper()
		body := objectBody(pageObject)
		const resource = "/Font << /F1 "
		start := strings.Index(body, resource)
		if start < 0 {
			t.Fatalf("page object %d has no F1 font resource: %s", pageObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(resource):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d font reference: %v", pageObject, err)
		}
		return number
	}
	toUnicodeReference := func(fontObject int) int {
		t.Helper()
		body := objectBody(fontObject)
		start := strings.Index(body, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start:], "/ToUnicode %d 0 R", &number); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		return number
	}

	firstFont := pageFontReference(3)
	secondFont := pageFontReference(5)
	if firstFont == secondFont {
		t.Fatalf("both pages reference font object %d; want independent page-local fonts", firstFont)
	}
	firstFontBody, secondFontBody := objectBody(firstFont), objectBody(secondFont)
	if !strings.Contains(firstFontBody, "/BaseFont /Helvetica") {
		t.Fatalf("first page font object %d is not Helvetica: %s", firstFont, firstFontBody)
	}
	if !strings.Contains(secondFontBody, "/BaseFont /Courier") {
		t.Fatalf("second page font object %d is not Courier: %s", secondFont, secondFontBody)
	}
	if !strings.Contains(firstFontBody, "/Differences [ 65 /Aacute ]") {
		t.Fatalf("first page font encoding does not preserve Aacute difference: %s", firstFontBody)
	}
	if !strings.Contains(secondFontBody, "/Differences [ 65 /Aring ]") {
		t.Fatalf("second page font encoding does not preserve Aring difference: %s", secondFontBody)
	}
	firstCMapObject := toUnicodeReference(firstFont)
	secondCMapObject := toUnicodeReference(secondFont)
	if firstCMapObject == secondCMapObject {
		t.Fatalf("both page fonts reference ToUnicode object %d; want independent CMaps", firstCMapObject)
	}
	firstCMapBody, secondCMapBody := objectBody(firstCMapObject), objectBody(secondCMapObject)
	if !strings.Contains(firstCMapBody, fmt.Sprintf("/Length %d", len(firstCMap))) ||
		!strings.Contains(firstCMapBody, string(firstCMap)) {
		t.Fatalf("first page ToUnicode stream does not preserve its CMap: %s", firstCMapBody)
	}
	if !strings.Contains(secondCMapBody, fmt.Sprintf("/Length %d", len(secondCMap))) ||
		!strings.Contains(secondCMapBody, string(secondCMap)) {
		t.Fatalf("second page ToUnicode stream does not preserve its CMap: %s", secondCMapBody)
	}
	if strings.Contains(firstCMapBody, string(secondCMap)) || strings.Contains(secondCMapBody, string(firstCMap)) {
		t.Fatal("page-local ToUnicode streams contain the other page's CMap")
	}
	if !strings.Contains(firstCMapBody, "<41> <00C1>") {
		t.Fatalf("first page CMap does not map code 0x41 to U+00C1: %s", firstCMapBody)
	}
	if !strings.Contains(secondCMapBody, "<41> <00C5>") {
		t.Fatalf("second page CMap does not map code 0x41 to U+00C5: %s", secondCMapBody)
	}
}


func TestRenderPDFKeepsCustomFontEncodingAndToUnicodePageLocal(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /Aacute put pop
12 scalefont setfont
5 45 moveto (A) show
showpage
/Helvetica findfont dup /Encoding get dup 65 /Aring put pop
12 scalefont setfont
5 15 moveto (A) show
showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local custom font encodings: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+end])
	}
	fontReference := func(pageObject int) int {
		t.Helper()
		body := objectBody(pageObject)
		start := strings.Index(body, "/Font <<")
		if start < 0 {
			t.Fatalf("page object %d has no font resources: %s", pageObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start:], "/Font << /F1 %d 0 R", &number); err != nil {
			t.Fatalf("parse page %d font reference: %v", pageObject, err)
		}
		return number
	}
	readFont := func(fontObject int) (string, string) {
		t.Helper()
		body := objectBody(fontObject)
		start := strings.Index(body, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, body)
		}
		var cmapObject int
		if _, err := fmt.Sscanf(body[start:], "/ToUnicode %d 0 R", &cmapObject); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		return body, objectBody(cmapObject)
	}

	firstFont := fontReference(3)
	secondFont := fontReference(5)
	if firstFont == secondFont {
		t.Fatalf("both pages reference font object %d; want page-local font resources", firstFont)
	}
	firstDictionary, firstCMap := readFont(firstFont)
	secondDictionary, secondCMap := readFont(secondFont)
	for _, check := range []struct {
		name, dictionary, cmap, difference, mapping string
	}{
		{"first page", firstDictionary, firstCMap, "/Differences [ 65 /Aacute ]", "<41> <00C1>"},
		{"second page", secondDictionary, secondCMap, "/Differences [ 65 /Aring ]", "<41> <00C5>"},
	} {
		if !strings.Contains(check.dictionary, check.difference) {
			t.Errorf("%s font dictionary lacks %q: %s", check.name, check.difference, check.dictionary)
		}
		if !strings.Contains(check.cmap, check.mapping) {
			t.Errorf("%s ToUnicode CMap lacks %q: %s", check.name, check.mapping, check.cmap)
		}
	}
	if strings.Contains(firstCMap, "<41> <00C5>") || strings.Contains(secondCMap, "<41> <00C1>") {
		t.Fatal("page-local ToUnicode CMaps contain mappings from the other page")
	}
}

func TestRenderPDFReusesFontResourceWhenEncodingIsRestored(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 45 moveto (A) show
/Helvetica findfont dup /Encoding get dup 65 /C put pop
12 scalefont setfont 5 30 moveto (A) show
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 15 moveto (A) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with restored font encoding: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj"+string([]byte{10}), number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], append([]byte{10}, []byte("endobj")...))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}

	page := objectBody(3)
	fontStart := strings.Index(page, "/Font <<")
	if fontStart < 0 {
		t.Fatalf("page has no font resource dictionary: %s", page)
	}
	fontEnd := strings.Index(page[fontStart:], ">>")
	if fontEnd < 0 {
		t.Fatalf("page font resource dictionary is unterminated: %s", page)
	}
	fontResources := page[fontStart : fontStart+fontEnd+2]
	fields := strings.Fields(strings.NewReplacer("<<", " ", ">>", " ").Replace(fontResources))
	fontRefs := make(map[string]int)
	for index := 0; index+2 < len(fields); index++ {
		if !strings.HasPrefix(fields[index], "/F") {
			continue
		}
		var objectNumber int
		if _, err := fmt.Sscanf(fields[index+1], "%d", &objectNumber); err == nil && fields[index+2] == "0" {
			fontRefs[fields[index]] = objectNumber
		}
	}
	if len(fontRefs) != 2 {
		t.Fatalf("font resources = %v; want exactly two resources for B and C encodings: %s", fontRefs, page)
	}
	first, firstOK := fontRefs["/F1"]
	second, secondOK := fontRefs["/F2"]
	if !firstOK || !secondOK || first == second {
		t.Fatalf("expected distinct F1/F2 resources, got %v", fontRefs)
	}

	fontEncoding := func(fontObject int, expectedDifference, expectedUnicode string) {
		t.Helper()
		body := objectBody(fontObject)
		if !strings.Contains(body, "/BaseFont /Helvetica") ||
			!strings.Contains(body, expectedDifference) {
			t.Fatalf("font object %d does not retain expected encoding %q: %s", fontObject, expectedDifference, body)
		}
		start := strings.Index(body, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, body)
		}
		var cmapObject int
		if _, err := fmt.Sscanf(body[start:], "/ToUnicode %d 0 R", &cmapObject); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		cmap := objectBody(cmapObject)
		if !strings.Contains(cmap, expectedUnicode) {
			t.Fatalf("font object %d ToUnicode stream lacks %q: %s", fontObject, expectedUnicode, cmap)
		}
	}
	fontEncoding(first, "/Differences [ 65 /B ]", "<41> <0042>")
	fontEncoding(second, "/Differences [ 65 /C ]", "<41> <0043>")

	content := objectBody(4)
	if strings.Count(content, "BT"+string([]byte{10})) != 3 ||
		strings.Count(content, "/F1 1000 Tf") != 2 ||
		strings.Count(content, "/F2 1000 Tf") != 1 ||
		strings.Count(content, "<41> Tj") != 3 {
		t.Fatalf("content stream did not reuse F1 after restoring its encoding: %s", content)
	}
}


func TestRenderPDFReusesStandardEncodingResourceAfterCustomEncoding(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 45 moveto (A) show
/Helvetica findfont dup /Encoding StandardEncoding put
12 scalefont setfont 5 30 moveto (A) show
/Helvetica findfont dup /Encoding get dup 65 /B put pop
12 scalefont setfont 5 15 moveto (A) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF after restoring StandardEncoding: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj"+string([]byte{10}), number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], append([]byte{10}, []byte("endobj")...))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}

	page := objectBody(3)
	fontStart := strings.Index(page, "/Font <<")
	if fontStart < 0 {
		t.Fatalf("page has no font resource dictionary: %s", page)
	}
	fontEnd := strings.Index(page[fontStart:], ">>")
	if fontEnd < 0 {
		t.Fatalf("page font resource dictionary is unterminated: %s", page)
	}
	fontResources := page[fontStart : fontStart+fontEnd+2]
	fields := strings.Fields(strings.NewReplacer("<<", " ", ">>", " ").Replace(fontResources))
	fontRefs := make(map[string]int)
	for index := 0; index+2 < len(fields); index++ {
		if !strings.HasPrefix(fields[index], "/F") {
			continue
		}
		var objectNumber int
		if _, err := fmt.Sscanf(fields[index+1], "%d", &objectNumber); err == nil && fields[index+2] == "0" {
			fontRefs[fields[index]] = objectNumber
		}
	}
	if len(fontRefs) != 2 {
		t.Fatalf("font resources = %v; want custom and StandardEncoding resources only: %s", fontRefs, page)
	}
	customFont, customOK := fontRefs["/F1"]
	standardFont, standardOK := fontRefs["/F2"]
	if !customOK || !standardOK || customFont == standardFont {
		t.Fatalf("expected separate custom/standard font resources, got %v", fontRefs)
	}

	readToUnicode := func(fontObject int) (string, string) {
		t.Helper()
		body := objectBody(fontObject)
		start := strings.Index(body, "/ToUnicode ")
		if start < 0 {
			t.Fatalf("font object %d has no ToUnicode reference: %s", fontObject, body)
		}
		var cmapObject int
		if _, err := fmt.Sscanf(body[start:], "/ToUnicode %d 0 R", &cmapObject); err != nil {
			t.Fatalf("parse font object %d ToUnicode reference: %v", fontObject, err)
		}
		return body, objectBody(cmapObject)
	}
	customDictionary, customCMap := readToUnicode(customFont)
	if !strings.Contains(customDictionary, "/Differences [ 65 /B ]") ||
		!strings.Contains(customCMap, "<41> <0042>") {
		t.Fatalf("custom font resource lost its B mapping: dictionary=%s cmap=%s", customDictionary, customCMap)
	}
	standardDictionary, standardCMap := readToUnicode(standardFont)
	if !strings.Contains(standardDictionary, "/Encoding /StandardEncoding") ||
		strings.Contains(standardDictionary, "/Differences") ||
		!strings.Contains(standardCMap, "<41> <0041>") {
		t.Fatalf("StandardEncoding resource was not restored correctly: dictionary=%s cmap=%s", standardDictionary, standardCMap)
	}

	content := objectBody(4)
	if strings.Count(content, "/F1 1000 Tf") != 2 ||
		strings.Count(content, "/F2 1000 Tf") != 1 ||
		strings.Count(content, "<41> Tj") != 3 {
		t.Fatalf("content stream did not reuse custom F1 around StandardEncoding F2: %s", content)
	}
}


func TestRenderPDFSharesFontResourceAcrossFontSizes(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont 12 scalefont setfont
5 45 moveto (A) show
/Helvetica findfont 24 scalefont setfont
5 15 moveto (A) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with multiple font sizes: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	pageHeader := []byte("3 0 obj" + string([]byte{10}))
	pageStart := bytes.Index(pdf, pageHeader)
	if pageStart < 0 {
		t.Fatal("PDF page object 3 is missing")
	}
	pageStart += len(pageHeader)
	pageEnd := bytes.Index(pdf[pageStart:], append([]byte{10}, []byte("endobj")...))
	if pageEnd < 0 {
		t.Fatal("PDF page object 3 has no endobj marker")
	}
	page := string(pdf[pageStart : pageStart+pageEnd])
	fontStart := strings.Index(page, "/Font <<")
	if fontStart < 0 {
		t.Fatalf("page has no font resources: %s", page)
	}
	fontEnd := strings.Index(page[fontStart:], ">>")
	if fontEnd < 0 {
		t.Fatalf("page font resources are unterminated: %s", page)
	}
	fontResources := page[fontStart : fontStart+fontEnd+2]
	if strings.Count(fontResources, " 0 R") != 1 ||
		!strings.Contains(fontResources, "/F1 ") {
		t.Fatalf("different font sizes should share one font resource: %s", fontResources)
	}

	contentHeader := []byte("4 0 obj" + string([]byte{10}))
	contentStart := bytes.Index(pdf, contentHeader)
	if contentStart < 0 {
		t.Fatal("PDF content object 4 is missing")
	}
	contentStart += len(contentHeader)
	contentEnd := bytes.Index(pdf[contentStart:], append([]byte{10}, []byte("endobj")...))
	if contentEnd < 0 {
		t.Fatal("PDF content object 4 has no endobj marker")
	}
	content := string(pdf[contentStart : contentStart+contentEnd])
	if strings.Count(content, "/F1 1000 Tf") != 2 ||
		strings.Contains(content, "/F2 1000 Tf") ||
		strings.Count(content, "<41> Tj") != 2 {
		t.Fatalf("content stream should select the shared font resource for both text runs: %s", content)
	}
	if !strings.Contains(content, "0.012000 0.000000") ||
		!strings.Contains(content, "0.024000 0.000000") {
		t.Fatalf("text matrices do not preserve the two requested font sizes: %s", content)
	}
}


func TestRenderPDFWritesSupplementaryGlyphNameToUnicodeCMap(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /uniD83DDE00 put dup 66 /eacute put pop
12 scalefont setfont
5 45 moveto (A) show
5 15 moveto (B) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with supplementary glyph encoding: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.String()
	for _, expected := range []string{
		"/Differences [ 65 /uniD83DDE00 /eacute ]",
		"<41> <D83DDE00>",
		"<42> <00E9>",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF output is missing %q", expected)
		}
	}
	if strings.Count(pdf, "/Type /Font") != 1 {
		t.Errorf("expected one shared font resource for both text runs; found %d", strings.Count(pdf, "/Type /Font"))
	}
}

func TestRenderPDFAccumulatesToUnicodeAcrossTextRuns(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont 12 scalefont setfont
5 45 moveto (A) show
5 15 moveto (B) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with separate text runs: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj"+string([]byte{10}), number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		relativeEnd := bytes.Index(pdf[start:], append([]byte{10}, []byte("endobj")...))
		if relativeEnd < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return string(pdf[start : start+relativeEnd])
	}

	page := objectBody(3)
	fontStart := strings.Index(page, "/Font <<")
	if fontStart < 0 {
		t.Fatalf("page has no font resource dictionary: %s", page)
	}
	fontEnd := strings.Index(page[fontStart:], ">>")
	if fontEnd < 0 {
		t.Fatalf("page font resource dictionary is unterminated: %s", page)
	}
	fontResources := page[fontStart : fontStart+fontEnd+2]
	if strings.Count(fontResources, " 0 R") != 1 ||
		!strings.Contains(fontResources, "/F1 ") {
		t.Fatalf("same font and encoding should use one resource: %s", fontResources)
	}
	fontObject := objectBody(5)
	if !strings.Contains(fontObject, "/ToUnicode ") {
		t.Fatalf("font resource has no ToUnicode reference: %s", fontObject)
	}
	var cmapObject int
	if _, err := fmt.Sscanf(fontObject[strings.Index(fontObject, "/ToUnicode "):], "/ToUnicode %d 0 R", &cmapObject); err != nil {
		t.Fatalf("parse ToUnicode object reference: %v", err)
	}
	cmap := objectBody(cmapObject)
	for _, mapping := range []string{"<41> <0041>", "<42> <0042>"} {
		if !strings.Contains(cmap, mapping) {
			t.Errorf("merged ToUnicode CMap is missing %s: %s", mapping, cmap)
		}
	}
	if strings.Count(cmap, "beginbfchar") != 1 ||
		!strings.Contains(cmap, "2 beginbfchar") {
		t.Fatalf("expected one two-entry bfchar block after merging runs: %s", cmap)
	}

	content := objectBody(4)
	if strings.Count(content, "/F1 1000 Tf") != 2 ||
		!strings.Contains(content, "<41> Tj") ||
		!strings.Contains(content, "<42> Tj") {
		t.Fatalf("content stream did not use the shared font for both characters: %s", content)
	}
}


// TestRenderSVGPagesKeepsImageClippingPageLocalAcrossShowPage verifies that
// image clip paths are captured with the page that owns the image operation.

// A font's Encoding is captured when each text operation is recorded.
// Mutating the shared font dictionary between showpage calls must not rewrite
// the glyph names already captured for an earlier SVG page.
// A scaled font dictionary must retain its mutable Encoding array. Changes
// made after scalefont but before setfont must be visible to both vector backends.
// setfont captures the selected font's Encoding. Later mutation through
// another reference to the font dictionary must not rewrite recorded text.
// A PostScript dictionary copy is shallow: its Encoding array remains shared.
// Each setfont must nevertheless snapshot the Encoding as it exists at selection.
func TestRenderVectorBackendsSnapshotEncodingAcrossSetFontCalls(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup length dict exch copy
dup /Encoding get dup 65 /Aacute put pop
dup 12 scalefont setfont
5 40 moveto (A) show
dup /Encoding get dup 65 /Aring put pop
dup 12 scalefont setfont
5 20 moveto (A) show
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG across repeated setfont calls: %v", err)
	}
	svg := svgOutput.String()
	if !strings.Contains(svg, ">Á</text>") || !strings.Contains(svg, ">Å</text>") {
		t.Fatalf("SVG did not preserve distinct Encoding snapshots across setfont calls: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF across repeated setfont calls: %v", err)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, "/Type /Font"); got != 2 {
		t.Fatalf("PDF font resource count = %d; want two distinct resources for different Encoding snapshots: %s", got, pdf)
	}
	if !strings.Contains(pdf, "/Differences [ 65 /Aacute ]") || !strings.Contains(pdf, "/Differences [ 65 /Aring ]") {
		t.Fatalf("PDF did not preserve both font Encoding snapshots: %s", pdf)
	}
	if !strings.Contains(pdf, "<41> <00C1>") || !strings.Contains(pdf, "<41> <00C5>") {
		t.Fatalf("PDF ToUnicode maps do not preserve both setfont snapshots: %s", pdf)
	}
	if got := strings.Count(pdf, "/ToUnicode "); got != 2 {
		t.Fatalf("PDF ToUnicode resource count = %d; want one independent CMap per Encoding snapshot: %s", got, pdf)
	}
}

func TestRenderVectorBackendsSnapshotEncodingAtSetFont(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /Aacute put pop
12 scalefont dup setfont
dup /Encoding get dup 65 /Aring put pop
5 30 moveto (A) show
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG after post-setfont Encoding mutation: %v", err)
	}
	if !strings.Contains(svgOutput.String(), ">Á</text>") || strings.Contains(svgOutput.String(), ">Å</text>") {
		t.Fatalf("SVG text Encoding changed after setfont: %s", svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF after post-setfont Encoding mutation: %v", err)
	}
	pdf := pdfOutput.String()
	if !strings.Contains(pdf, "/Differences [ 65 /Aacute ]") || !strings.Contains(pdf, "<41> <00C1>") {
		t.Fatalf("PDF font Encoding snapshot changed after setfont: %s", pdf)
	}
	if strings.Contains(pdf, "/Differences [ 65 /Aring ]") || strings.Contains(pdf, "<41> <00C5>") {
		t.Fatalf("PDF output contains post-setfont Encoding mutation: %s", pdf)
	}
}

func TestRenderVectorBackendsKeepCustomEncodingThroughScalefont(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont 12 scalefont dup /Encoding get dup 65 /Aacute put pop setfont
5 30 moveto (A) show
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with scaled custom font Encoding: %v", err)
	}
	if !strings.Contains(svgOutput.String(), ">Á</text>") {
		t.Fatalf("SVG did not use the custom Encoding retained by scalefont: %s", svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with scaled custom font Encoding: %v", err)
	}
	pdf := pdfOutput.String()
	if !strings.Contains(pdf, "/Differences [ 65 /Aacute ]") {
		t.Fatalf("PDF font resource lost the custom Encoding retained by scalefont: %s", pdf)
	}
	if !strings.Contains(pdf, "<41> <00C1>") {
		t.Fatalf("PDF ToUnicode map lost the custom Encoding retained by scalefont: %s", pdf)
	}
}

func TestRenderSVGPagesKeepsCustomFontEncodingPageLocal(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /Aacute put pop
12 scalefont setfont
5 45 moveto (A) show
showpage
/Helvetica findfont dup /Encoding get dup 65 /Aring put pop
12 scalefont setfont
5 15 moveto (A) show
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with page-local custom font encodings: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index, err)
		}
	}
	if !bytes.Contains(pages[0], []byte(">Á</text>")) {
		t.Errorf("first SVG page lost its Aacute snapshot: %s", pages[0])
	}
	if !bytes.Contains(pages[1], []byte(">Å</text>")) {
		t.Errorf("second SVG page lost its Aring snapshot: %s", pages[1])
	}
	if bytes.Contains(pages[0], []byte(">Å</text>")) || bytes.Contains(pages[1], []byte(">Á</text>")) {
		t.Fatal("custom glyph encoding leaked across SVG pages")
	}
}

func TestRenderSVGPagesKeepsCompoundClippingPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 12 12
gsave
newpath 1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath clip
newpath
3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath
5 5 moveto 7 5 lineto 7 7 lineto 5 7 lineto closepath
eoclip
newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath
1 0 0 setrgbcolor fill
grestore
showpage
gsave
newpath 2 2 moveto 10 2 lineto 10 10 lineto 2 10 lineto closepath clip
newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath
0 0 1 setrgbcolor fill
grestore
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with compound clipping: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	first, second := string(pages[0]), string(pages[1])
	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index, err)
		}
	}
	if got := strings.Count(first, "<clipPath "); got != 2 {
		t.Fatalf("first SVG clipPath count = %d; want 2: %s", got, first)
	}
	for _, fragment := range []string{
		`id="clip-0-0"`,
		`id="clip-0-1"`,
		`clip-rule="evenodd"`,
		`clip-path="url(#clip-0-0)"`,
		`clip-path="url(#clip-0-1)"`,
		`fill="#ff0000"`,
	} {
		if !strings.Contains(first, fragment) {
			t.Errorf("first SVG is missing compound clipping detail %q: %s", fragment, first)
		}
	}
	if got := strings.Count(second, "<clipPath "); got != 1 {
		t.Fatalf("second SVG clipPath count = %d; want 1: %s", got, second)
	}
	for _, fragment := range []string{`id="clip-0-0"`, `clip-rule="nonzero"`, `fill="#0000ff"`} {
		if !strings.Contains(second, fragment) {
			t.Errorf("second SVG is missing page-local clipping detail %q: %s", fragment, second)
		}
	}
	if strings.Contains(second, "clip-0-1") || strings.Contains(second, "evenodd") || strings.Contains(second, "#ff0000") {
		t.Errorf("first-page compound clip leaked into second SVG: %s", second)
	}
}


// gsave/grestore isolates each page's clip; showpage alone preserves graphics state.
func TestRenderSVGPagesKeepsImageClippingPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 4 4
gsave
newpath 0 0 moveto 1 0 lineto 1 2 lineto 0 2 lineto closepath clip
2 2 8 [1 0 0 -1 0 2] <ff000080> image
grestore
showpage
gsave
newpath 0 0 moveto 2 0 lineto 2 2 lineto 0 2 lineto closepath clip
2 2 8 [1 0 0 -1 0 2] <008080ff> image
grestore
showpage
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with page-local image clipping: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index, err)
		}
		if got := strings.Count(string(page), "<clipPath "); got != 1 {
			t.Errorf("SVG page %d clipPath count = %d; want 1: %s", index, got, page)
		}
		if !bytes.Contains(page, []byte("clip-path=\"url(#image-clip-0-0)\"")) {
			t.Errorf("SVG page %d image is not associated with its page-local clip path: %s", index, page)
		}
		if !bytes.Contains(page, []byte("<image ")) || !bytes.Contains(page, []byte("data:image/png;base64,")) {
			t.Errorf("SVG page %d is missing its embedded image: %s", index, page)
		}
	}
	if bytes.Equal(pages[0], pages[1]) {
		t.Fatal("SVG pages have identical clipping output; want their distinct clip geometries")
	}
}


func TestPDFToUnicodeCMapSequencesHandlesSupplementaryAndChunkBoundaries(t *testing.T) {
	mapping := make(map[byte][]rune, 103)
	for code := 0; code <= 100; code++ {
		mapping[byte(code)] = []rune{rune('A' + code%26)}
	}
	mapping[0x41] = []rune{0x1F600}
	mapping[0x64] = []rune{'e', 0x0301}
	mapping[0x65] = []rune{0xD800}
	mapping[0x66] = []rune{0x110000}

	cmap := string(pdfToUnicodeCMapSequences(mapping))
	if !strings.Contains(cmap, "<41> <D83DDE00>") {
		t.Fatalf("supplementary-plane mapping was not encoded as a UTF-16 surrogate pair: %s", cmap)
	}
	if !strings.Contains(cmap, "<64> <00650301>") {
		t.Fatalf("multi-scalar mapping was not encoded in sequence order: %s", cmap)
	}
	if strings.Contains(cmap, "<65>") || strings.Contains(cmap, "<66>") {
		t.Fatalf("invalid Unicode scalar mappings must be omitted: %s", cmap)
	}
	if got := strings.Count(cmap, "beginbfchar"); got != 2 {
		t.Fatalf("bfchar block count = %d; want 2 for 101 valid entries", got)
	}
	if !strings.Contains(cmap, "100 beginbfchar") || !strings.Contains(cmap, "1 beginbfchar") {
		t.Fatalf("CMap entries were not split into bounded 100-entry blocks: %s", cmap)
	}
}

func TestPDFToUnicodeCMapSequencesAreDeterministicAtCodeBoundaries(t *testing.T) {
	first := map[byte][]rune{
		0xFF: []rune{'Z'},
		0x00: []rune{'A'},
		0x80: []rune{0x1F642},
	}
	second := map[byte][]rune{
		0x80: []rune{0x1F642},
		0x00: []rune{'A'},
		0xFF: []rune{'Z'},
	}

	firstCMap := pdfToUnicodeCMapSequences(first)
	secondCMap := pdfToUnicodeCMapSequences(second)
	if !bytes.Equal(firstCMap, secondCMap) {
		t.Fatalf("equivalent Unicode mappings produced different CMaps:\nfirst: %s\nsecond: %s", firstCMap, secondCMap)
	}

	cmap := string(firstCMap)
	for _, expected := range []string{
		`1 begincodespacerange
<00> <FF>
endcodespacerange`,
		"<00> <0041>",
		"<80> <D83DDE42>",
		"<FF> <005A>",
	} {
		if !strings.Contains(cmap, expected) {
			t.Errorf("boundary CMap is missing %q: %s", expected, cmap)
		}
	}
	if strings.Index(cmap, "<00> <0041>") > strings.Index(cmap, "<80> <D83DDE42>") ||
		strings.Index(cmap, "<80> <D83DDE42>") > strings.Index(cmap, "<FF> <005A>") {
		t.Fatalf("CMap source codes are not serialized in ascending order: %s", cmap)
	}
}

func TestPDFToUnicodeCMapSequencesChunkAtOneHundredAndSkipInvalidRunes(t *testing.T) {
	mapping := make(map[byte][]rune, 102)
	for code := 0; code <= 100; code++ {
		mapping[byte(code)] = []rune{rune('A' + code%26)}
	}
	// Invalid Unicode scalar values must not leak into UTF-16BE CMap output.
	mapping[0xFF] = []rune{rune(0xD800)}

	cmap := string(pdfToUnicodeCMapSequences(mapping))
	if got := strings.Count(cmap, "beginbfchar"); got != 2 {
		t.Fatalf("CMap bfchar block count = %d; want 2 (100 + 1 valid entries): %s", got, cmap)
	}
	if !strings.Contains(cmap, "100 beginbfchar\n") || !strings.Contains(cmap, "1 beginbfchar\n") {
		t.Fatalf("CMap did not split entries into 100-entry blocks: %s", cmap)
	}
	if strings.Contains(cmap, "<FF> <") {
		t.Fatalf("CMap serialized an invalid Unicode scalar for source code FF: %s", cmap)
	}
	if !strings.Contains(cmap, "<64> <0057>") {
		t.Fatalf("CMap omitted the 101st valid mapping at source code 64: %s", cmap)
	}
}

func TestRenderPNGAndJPEGPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
newpath 1 1 moveto 7 1 lineto 7 7 lineto 1 7 lineto closepath
1 0 0 setrgbcolor fill
showpage
newpath 1 1 moveto 7 1 lineto 7 7 lineto 1 7 lineto closepath
0 0 1 setrgbcolor fill
showpage
`)

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if len(pngPages) != 2 || pngInfo.Pages != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		got := color.RGBAModel.Convert(decoded.At(4, 4)).(color.RGBA)
		want := color.RGBA{R: 255, A: 255}
		if index == 1 {
			want = color.RGBA{B: 255, A: 255}
		}
		if got != want {
			t.Errorf("PNG page %d center = %+v; want %+v", index+1, got, want)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 95, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(jpegPages) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if decoded.Bounds().Dx() != 8 || decoded.Bounds().Dy() != 8 {
			t.Errorf("JPEG page %d dimensions = %v; want 8x8", index+1, decoded.Bounds())
		}
	}
}

func TestRenderRasterPagesRejectInvalidJPEGQuality(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 2 2
showpage
`)
	if _, _, err := RenderJPEGPages(source, 0, nil, Options{}); err == nil {
		t.Fatal("RenderJPEGPages accepted invalid quality")
	}
}

func TestRenderJPEGValidatesQualityBeforeExecutingInput(t *testing.T) {
	for _, quality := range []int{0, 101} {
		var output bytes.Buffer
		_, err := RenderJPEG([]byte("not a PostScript document"), &output, quality, nil, Options{})
		if !errors.Is(err, raster.ErrInvalidJPEGQuality) {
			t.Errorf("quality %d error = %v; want ErrInvalidJPEGQuality before input parsing", quality, err)
		}
		if output.Len() != 0 {
			t.Errorf("quality %d wrote %d bytes before rejecting the options", quality, output.Len())
		}
	}
}

func TestRenderJPEGPagesValidatesQualityBeforeExecutingInput(t *testing.T) {
	for _, quality := range []int{0, 101} {
		_, _, err := RenderJPEGPages([]byte("not a PostScript document"), quality, nil, Options{})
		if !errors.Is(err, raster.ErrInvalidJPEGQuality) {
			t.Errorf("quality %d error = %v; want ErrInvalidJPEGQuality before input parsing", quality, err)
		}
	}
}

func TestSVGTextPreservesSubMicroUnitTransformPrecision(t *testing.T) {
	operation := graphics.TextOperation{
		FontName: "Helvetica",
		Text:     "A",
		Origin:   graphics.Point{X: 1.234567891, Y: 2.345678912},
		Matrix: graphics.Matrix{
			A: 0.123456789,
			B: 0.234567891,
			C: -0.345678912,
			D: 0.456789123,
		},
		Color: color.RGBA{A: 255},
	}
	svg, err := renderSVGDocumentWithViewport(
		[]paintEvent{{text: &operation}}, 100, 100, "", 100,
	)
	if err != nil {
		t.Fatalf("renderSVGDocumentWithViewport: %v", err)
	}
	const transform = `matrix(0.123456789 0.234567891 0.345678912 -0.456789123 1.234567891 2.345678912)`
	if !strings.Contains(string(svg), transform) {
		t.Fatalf("SVG text transform lost sub-micro-unit precision; missing %q in %s", transform, svg)
	}
	if err := xml.Unmarshal(svg, new(struct{})); err != nil {
		t.Fatalf("SVG text with precise transform is not well-formed XML: %v", err)
	}
}

func TestSVGTextFromEncodingSupportsGlyphNameSequences(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "f_f_i"
	encoding[0x42] = "eacute"
	encoding[0x43] = "u1F600"

	operation := graphics.TextOperation{
		Text:        string([]byte{0x41, 0x42, 0x43}),
		Encoding:    encoding,
		EncodingSet: true,
	}
	got, ok := svgTextFromEncoding(operation)
	if !ok {
		t.Fatal("svgTextFromEncoding rejected valid multi-scalar and supplementary glyph names")
	}
	if want := "ffié😀"; got != want {
		t.Fatalf("decoded SVG text = %q; want %q", got, want)
	}
}

func TestSupplementaryUniGlyphNameFlowsThroughSVGAndPDFTextMappings(t *testing.T) {
	const glyphName = "uniD83DDE00"
	var encoding [256]string
	encoding[0x41] = glyphName

	operation := graphics.TextOperation{
		Text:        "A",
		Encoding:    encoding,
		EncodingSet: true,
	}
	svgText, ok := svgTextFromEncoding(operation)
	if !ok || svgText != "😀" {
		t.Fatalf("SVG decoded text = %q, %v; want 😀, true", svgText, ok)
	}

	unicodeSequence, ok := graphics.GlyphNameUnicodeSequence(glyphName)
	if !ok {
		t.Fatalf("GlyphNameUnicodeSequence(%q) failed", glyphName)
	}
	cmap := string(pdfToUnicodeCMapSequences(map[byte][]rune{0x41: unicodeSequence}))
	if !strings.Contains(cmap, "<41> <D83DDE00>") {
		t.Fatalf("PDF ToUnicode CMap did not preserve the supplementary scalar: %s", cmap)
	}
}

func TestSVGTextFromEncodingRejectsUndefinedGlyphNames(t *testing.T) {
	var encoding [256]string
	encoding[0x41] = "notARealGlyphName"
	operation := graphics.TextOperation{Text: "A", Encoding: encoding, EncodingSet: true}
	if got, ok := svgTextFromEncoding(operation); ok {
		t.Fatalf("undefined glyph unexpectedly decoded as %q", got)
	}
}

func TestRenderSVGReplacesCharactersForbiddenByXML10(t *testing.T) {
	// PostScript glyph names can map to valid Unicode scalars that XML 1.0
	// cannot represent (for example, C0 controls and Unicode noncharacters).
	// SVG must remain parseable rather than leaking those scalars into markup.
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 40
/Helvetica findfont dup /Encoding get dup 65 /uni0001 put dup 66 /uniFFFE put pop
12 scalefont setfont 5 20 moveto (ABC) show
%%EOF
`)
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with XML-forbidden glyph mappings: %v", err)
	}
	if err := xml.Unmarshal(output.Bytes(), new(struct{})); err != nil {
		t.Fatalf("SVG containing XML-forbidden glyph mappings is not well-formed XML: %v\n%s", err, output.String())
	}
	if got := strings.Count(output.String(), ">�</text>"); got != 2 {
		t.Fatalf("SVG replacement glyph count = %d; want 2: %s", got, output.String())
	}
	if !strings.Contains(output.String(), ">C</text>") {
		t.Fatalf("SVG did not preserve the valid glyph following XML-forbidden mappings: %s", output.String())
	}
	if strings.ContainsRune(output.String(), rune(1)) || strings.ContainsRune(output.String(), rune(0xfffe)) {
		t.Fatalf("SVG leaked a character forbidden by XML 1.0: %q", output.String())
	}
}

func TestSVGTextFromEncodingUsesStandardEncodingByDefault(t *testing.T) {
	operation := graphics.TextOperation{Text: "A"}
	got, ok := svgTextFromEncoding(operation)
	if !ok || got != "A" {
		t.Fatalf("default StandardEncoding decoded as %q, %v; want A, true", got, ok)
	}
}

func TestSVGFontStyleMapsCore14Faces(t *testing.T) {
	tests := []struct {
		name, family, weight, style string
	}{
		{"Courier", "Courier", "", ""},
		{"Courier-Bold", "Courier", "bold", ""},
		{"Courier-Oblique", "Courier", "", "oblique"},
		{"Courier-BoldOblique", "Courier", "bold", "oblique"},
		{"Helvetica", "Helvetica", "", ""},
		{"Helvetica-Bold", "Helvetica", "bold", ""},
		{"Helvetica-Oblique", "Helvetica", "", "oblique"},
		{"Helvetica-BoldOblique", "Helvetica", "bold", "oblique"},
		{"Times-Roman", "Times", "", ""},
		{"Times-Bold", "Times", "bold", ""},
		{"Times-Italic", "Times", "", "italic"},
		{"Times-BoldItalic", "Times", "bold", "italic"},
		{"NimbusSans-BoldItalic", "Helvetica", "bold", "oblique"},
		{"Arial-BoldMT", "Helvetica", "bold", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			family, weight, style := svgFontStyle(tt.name)
			if family != tt.family || weight != tt.weight || style != tt.style {
				t.Fatalf("svgFontStyle(%q) = (%q, %q, %q); want (%q, %q, %q)",
					tt.name, family, weight, style, tt.family, tt.weight, tt.style)
			}
		})
	}
}

func TestSVGXMLAttributeEscapesQuotesAndMarkup(t *testing.T) {
	got, err := svgXMLAttribute("Custom\"Font & <Family>\tTab\nLine\rReturn\x01\uFFFE")
	if err != nil {
		t.Fatalf("svgXMLAttribute: %v", err)
	}
	document := "<svg xmlns=\"http://www.w3.org/2000/svg\" font-family=\"" + got + "\"/>"
	var parsed struct {
		XMLName xml.Name
		FontFamily string `xml:"font-family,attr"`
	}
	if err := xml.Unmarshal([]byte(document), &parsed); err != nil {
		t.Fatalf("escaped SVG font-family attribute is not well-formed XML: %v; %s", err, document)
	}
	if parsed.FontFamily != "Custom\"Font & <Family>\tTab\nLine\rReturn\uFFFD\uFFFD" {
		t.Fatalf("decoded font-family = %q; want original font name", parsed.FontFamily)
	}
}

func TestRenderSVGProducesWellFormedXMLForForbiddenGlyphUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /uni0001 put dup 66 /uni000B put dup 67 /uniFFFE put pop
12 scalefont setfont
5 45 moveto (ABC) show
%%EOF
`)

	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with XML-forbidden glyph Unicode: %v", err)
	}
	var parsed struct {
		Texts []string `xml:"text"`
	}
	if err := xml.Unmarshal(output.Bytes(), &parsed); err != nil {
		t.Fatalf("RenderSVG produced malformed XML: %v\n%s", err, output.String())
	}
	// These glyphs have valid Unicode mappings but no Core 14 advance metrics.
	// The SVG renderer therefore falls back to vector outlines instead of
	// emitting text nodes; the complete document must still remain valid XML.
	if len(parsed.Texts) != 0 {
		t.Fatalf("SVG unexpectedly emitted text nodes for glyphs without metrics: %#v", parsed.Texts)
	}
}


func TestRenderSVGPagesProducesWellFormedXMLForForbiddenGlyphUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 40
/Helvetica findfont dup /Encoding get dup 65 /uni0001 put pop
12 scalefont setfont 5 20 moveto (A) show showpage
/Helvetica findfont dup /Encoding get dup 65 /uniFFFE put pop
12 scalefont setfont 5 20 moveto (A) show showpage
%%EOF
`)

	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with XML-forbidden glyph mappings: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, page := range pages {
		var parsed struct {
			Texts []string `xml:"text"`
		}
		if err := xml.Unmarshal(page, &parsed); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v\n%s", index+1, err, page)
			continue
		}
		// The custom glyph has no Core 14 advance metric, so this page is
		// represented by vector outlines rather than an SVG text node.
		if len(parsed.Texts) != 0 {
			t.Errorf("SVG page %d unexpectedly emitted text nodes: %#v", index+1, parsed.Texts)
		}
	}
}

func TestSVGXMLTextReplacesInvalidUTF8AndXMLControls(t *testing.T) {
	value := "Before" + string([]byte{0xff, 0xc3, 0x28, 0x80, 0x01, 0x0b, 0x1f}) + "\t\n\rAfter🙂&<"
	got, err := svgXMLText(value)
	if err != nil {
		t.Fatalf("svgXMLText: %v", err)
	}

	document := "<svg xmlns=\"http://www.w3.org/2000/svg\"><text>" + got + "</text></svg>"
	var parsed struct {
		Text string `xml:"text"`
	}
	if err := xml.Unmarshal([]byte(document), &parsed); err != nil {
		t.Fatalf("escaped SVG text is not well-formed XML: %v; %s", err, document)
	}
	want := "Before\uFFFD\uFFFD(\uFFFD\uFFFD\uFFFD\uFFFD\t\n\rAfter🙂&<"
	if parsed.Text != want {
		t.Fatalf("decoded text = %q; want %q", parsed.Text, want)
	}
}

func TestSVGXMLAttributeReplacesInvalidUTF8(t *testing.T) {
	// PostScript font names originate in byte strings and may contain malformed
	// UTF-8. SVG output must remain valid XML instead of copying invalid bytes.
	fontName := "Before" + string([]byte{0xff, 0xc3, 0x28, 0x80, 0x01, 0x0b, 0x1f}) + "\t\n\rAfter🙂"
	got, err := svgXMLAttribute(fontName)
	if err != nil {
		t.Fatalf("svgXMLAttribute: %v", err)
	}

	document := "<svg xmlns=\"http://www.w3.org/2000/svg\" font-family=\"" + got + "\"/>"
	var parsed struct {
		FontFamily string `xml:"font-family,attr"`
	}
	if err := xml.Unmarshal([]byte(document), &parsed); err != nil {
		t.Fatalf("escaped SVG font-family attribute is not well-formed XML: %v; %s", err, document)
	}
	want := "Before\uFFFD\uFFFD(\uFFFD\uFFFD\uFFFD\uFFFD\t\n\rAfter🙂"
	if parsed.FontFamily != want {
		t.Fatalf("decoded font-family = %q; want %q", parsed.FontFamily, want)
	}
}

func TestWriteSVGPNGDataURIRejectsShortWrites(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := writeSVGPNGDataURI(shortSVGWriter{}, pixels); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short prefix write error = %v; want %v", err, io.ErrShortWrite)
	}

	writer := &shortFinalSVGQuoteWriter{}
	if err := writeSVGPNGDataURI(writer, pixels); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short closing-quote write error = %v; want %v", err, io.ErrShortWrite)
	}
}

type shortFinalSVGQuoteWriter struct {
	target bytes.Buffer
}

func (w *shortFinalSVGQuoteWriter) Write(data []byte) (int, error) {
	if string(data) == `"` {
		return 0, nil
	}
	return w.target.Write(data)
}

func TestSVGFontStylePreservesUnknownFontFamily(t *testing.T) {
	family, weight, style := svgFontStyle("CustomPSFont-Regular")
	if family != "CustomPSFont-Regular" || weight != "" || style != "" {
		t.Fatalf("unknown font style = (%q, %q, %q); want original family without synthetic style",
			family, weight, style)
	}
}

func TestRenderSVGPreservesCore14BoldItalicAttributes(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 40 20\n/Helvetica-BoldOblique findfont 12 scalefont setfont 2 5 moveto (A) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	for _, fragment := range []string{`font-family="Helvetica"`, `font-weight="bold"`, `font-style="oblique"`} {
		if !strings.Contains(output.String(), fragment) {
			t.Errorf("SVG is missing %q: %s", fragment, output.String())
		}
	}
}


func TestRenderPDFAggregatesMultiScalarToUnicodeAcrossTextRuns(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /uni00650301 put dup 66 /uniD83DDE00 put pop
12 scalefont setfont
5 45 moveto (A) show
5 15 moveto (B) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with multi-scalar glyphs across text runs: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}

	pdf := output.String()
	for _, expected := range []string{
		"/Differences [ 65 /uni00650301 /uniD83DDE00 ]",
		"<41> <00650301>",
		"<42> <D83DDE00>",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF output is missing %q", expected)
		}
	}
	if got := strings.Count(pdf, "/Type /Font"); got != 1 {
		t.Errorf("expected one shared font resource for both text runs; found %d", got)
	}
}

func TestRenderVectorBackendsMapLigatureGlyphNamesToUnicodeSequences(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /f_f_i put dup 66 /f_f_l put pop
12 scalefont setfont
5 45 moveto (AB) show
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with ligature glyph names: %v", err)
	}
	for _, expected := range []string{">ffi</text>", ">ffl</text>"} {
		if !strings.Contains(svgOutput.String(), expected) {
			t.Errorf("SVG output is missing decoded ligature text %q: %s", expected, svgOutput.String())
		}
	}

	var pdfOutput bytes.Buffer
	info, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with ligature glyph names: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := pdfOutput.String()
	for _, expected := range []string{
		"/Differences [ 65 /f_f_i /f_f_l ]",
		"/Differences [ 65 /f_f_i /f_f_l ] >> /ToUnicode",
		"<41> <006600660069>",
		"<42> <00660066006C>",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF output is missing %q: %s", expected, pdf)
		}
	}
	if got := strings.Count(pdf, "/Type /Font"); got != 1 {
		t.Errorf("expected one font resource for both ligature glyphs; found %d", got)
	}
}

func TestSVGTextRunsPreservePerGlyphAdvancesAndLigatureBoundaries(t *testing.T) {
	font, err := graphics.NewFont("Helvetica", graphics.Identity())
	if err != nil {
		t.Fatal(err)
	}
	font.Encoding[65] = "f_f_i"
	font.Encoding[66] = "f_f_l"
	operation := graphics.TextOperation{
		Text: "ABCD",
		FontName: "Helvetica",
		Encoding: font.Encoding,
		EncodingSet: true,
		Origin: graphics.Point{X: 5, Y: 15},
		Matrix: graphics.Matrix{A: 0.012, D: 0.012},
	}
	runs, ok := svgTextRuns(operation)
	if !ok {
		t.Fatal("svgTextRuns rejected valid ligature encoding")
	}
	if len(runs) != 4 {
		t.Fatalf("SVG text run count = %d; want 4 independently positioned glyphs: %#v", len(runs), runs)
	}
	for i, want := range []string{"ffi", "ffl", "C", "D"} {
		if runs[i].text != want {
			t.Errorf("SVG text run %d = %q; want %q", i, runs[i].text, want)
		}
	}
	advances := make([]float64, len(operation.Text))
	for i, code := range []byte(operation.Text) {
		width, err := font.StringWidth([]byte{code})
		if err != nil { t.Fatal(err) }
		advances[i] = operation.Matrix.A*width.X + operation.Matrix.C*width.Y
	}
	position := 5.0
	for i, want := range []float64{position, position + advances[0], position + advances[0] + advances[1], position + advances[0] + advances[1] + advances[2]} {
		if math.Abs(runs[i].origin.X-want) > 1e-9 {
			t.Errorf("SVG text run %d origin X = %.9f; want %.9f", i, runs[i].origin.X, want)
		}
	}

	// Operations captured without an explicit Encoding must still use
	// PostScript StandardEncoding rather than an all-zero encoding vector.
	standardRuns, ok := svgTextRuns(graphics.TextOperation{
		Text: "fi",
		FontName: "Helvetica",
		Origin: graphics.Point{X: 2, Y: 3},
		Matrix: graphics.Matrix{A: 0.01, D: 0.01},
	})
	if !ok || len(standardRuns) != 2 || standardRuns[0].text != "f" || standardRuns[1].text != "i" {
		t.Errorf("StandardEncoding SVG text runs = %#v, %v; want two independently positioned glyphs", standardRuns, ok)
	}

	invalid := operation
	invalid.Encoding[65] = "notARealGlyph"
	if runs, ok := svgTextRuns(invalid); ok {
		t.Errorf("svgTextRuns accepted an unknown glyph name: %#v", runs)
	}
}

// Spacing operators must preserve custom multi-scalar glyph mappings while
// recording each glyph at its independently advanced text origin.
func TestRenderVectorBackendsPreserveLigaturesWithCharacterSpacing(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /f_f_i put dup 66 /f_f_l put pop
12 scalefont setfont
5 45 moveto 2 1 (AB) ashow
5 20 moveto 3 2 65 (ABA) widthshow
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with spaced ligatures: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<text "); got != 5 {
		t.Fatalf("SVG text element count = %d; want five independently positioned glyphs: %s", got, svg)
	}
	if got := strings.Count(svg, ">ffi</text>"); got != 3 {
		t.Errorf("SVG ffi glyph count = %d; want three: %s", got, svg)
	}
	if got := strings.Count(svg, ">ffl</text>"); got != 2 {
		t.Errorf("SVG ffl glyph count = %d; want two: %s", got, svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with spaced ligatures: %v", err)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, "BT\n/F1 1000 Tf"); got != 5 {
		t.Fatalf("PDF text object count = %d; want five independently positioned glyphs: %s", got, pdf)
	}
	for _, expected := range []string{
		"/Differences [ 65 /f_f_i /f_f_l ]",
		"<41> <006600660069>",
		"<42> <00660066006C>",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF spaced ligature output is missing %q: %s", expected, pdf)
		}
	}
	if got := strings.Count(pdf, "<41> Tj"); got != 3 {
		t.Errorf("PDF ffi source-byte draw count = %d; want three", got)
	}
	if got := strings.Count(pdf, "<42> Tj"); got != 2 {
		t.Errorf("PDF ffl source-byte draw count = %d; want two", got)
	}
}

func TestRenderPDFKeepsLigatureToUnicodeSequencesPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 100 60
/Helvetica findfont dup /Encoding get dup 65 /f_f_i put pop
12 scalefont setfont
5 45 moveto (A) show
showpage
/Helvetica findfont dup /Encoding get dup 65 /f_f_l put pop
12 scalefont setfont
5 15 moveto (A) show
showpage
`)

	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local ligature encodings: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}

	pdf := output.String()
	for _, expected := range []string{
		"/Differences [ 65 /f_f_i ]",
		"/Differences [ 65 /f_f_i ] >> /ToUnicode",
		"/Differences [ 65 /f_f_l ]",
		"/Differences [ 65 /f_f_l ] >> /ToUnicode",
		"<41> <006600660069>",
		"<41> <00660066006C>",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF output is missing page-specific ligature mapping %q", expected)
		}
	}
	if got := strings.Count(pdf, "/Type /Font"); got != 2 {
		t.Errorf("PDF font resource count = %d; want two page-local font resources", got)
	}
	if got := strings.Count(pdf, "/ToUnicode "); got != 2 {
		t.Errorf("PDF ToUnicode reference count = %d; want two page-local CMaps", got)
	}
}

func TestVectorBackendsSerializeClosedCubicDashSeamAsNativeCurves(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 20\n2 setlinewidth [4 2] 0 setdash newpath 16 12 moveto 16 0 0 0 16 12 curveto closepath stroke\n")

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG closed dashed cubic seam: %v", err)
	}
	svgSource := svg.String()
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG emitted an unexpanded dash pattern: %s", svgSource)
	}
	svgCurves := strings.Count(svgSource, " C ")
	if svgCurves < 2 {
		t.Fatalf("SVG retained only %d native cubic dash pieces across the closed seam: %s", svgCurves, svgSource)
	}
	if strings.Contains(svgSource, " Z") {
		t.Fatalf("SVG marked a partial seam-crossing dash as a closed subpath: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF closed dashed cubic seam: %v", err)
	}
	pdfSource := pdf.String()
	pdfCurves := strings.Count(pdfSource, " c\n")
	if pdfCurves < 2 {
		t.Fatalf("PDF retained only %d native cubic dash pieces across the closed seam: %s", pdfCurves, pdfSource)
	}
	if pdfCurves != svgCurves {
		t.Fatalf("SVG/PDF native cubic dash-piece counts differ: SVG=%d PDF=%d", svgCurves, pdfCurves)
	}
	if strings.Contains(pdfSource, " h\n") {
		t.Fatalf("PDF marked a partial seam-crossing dash as a closed subpath: %s", pdfSource)
	}
	if strings.Contains(pdfSource, "[4.000000 2.000000] 0.000000 d") {
		t.Fatalf("PDF emitted an unexpanded dash operator: %s", pdfSource)
	}
}

func TestMultiPageRasterBackendsIncludeFinalUndeliveredPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 16 16
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
1 0 0 setrgbcolor fill
showpage
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
0 1 0 setrgbcolor fill
showpage
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
0 0 1 setrgbcolor fill
`)

	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
	}
	surfaces, _, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages: %v", err)
	}
	if len(surfaces) != len(want) {
		t.Fatalf("RenderPages returned %d pages; want %d including final undelivered page", len(surfaces), len(want))
	}
	for index, surface := range surfaces {
		got := color.RGBAModel.Convert(surface.RGBA().At(8, 8)).(color.RGBA)
		if got != want[index] {
			t.Errorf("raster page %d center = %+v; want %+v", index+1, got, want[index])
		}
	}

	pngPages, _, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if len(pngPages) != len(want) {
		t.Fatalf("RenderPNGPages returned %d pages; want %d", len(pngPages), len(want))
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		got := color.RGBAModel.Convert(decoded.At(8, 8)).(color.RGBA)
		if got != want[index] {
			t.Errorf("PNG page %d center = %+v; want %+v", index+1, got, want[index])
		}
	}

	jpegPages, _, err := RenderJPEGPages(source, 100, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(jpegPages) != len(want) {
		t.Fatalf("RenderJPEGPages returned %d pages; want %d", len(jpegPages), len(want))
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		got := color.RGBAModel.Convert(decoded.At(8, 8)).(color.RGBA)
		channel := []uint8{got.R, got.G, got.B}
		if channel[index] < 240 || channel[(index+1)%3] > 15 || channel[(index+2)%3] > 15 {
			t.Errorf("JPEG page %d center = %+v; want dominant %v channel", index+1, got, []string{"red", "green", "blue"}[index])
		}
	}
}

func TestMultiPageVectorBackendsIncludeFinalUndeliveredPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 16 16
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
1 0 0 setrgbcolor fill
showpage
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
0 1 0 setrgbcolor fill
showpage
newpath 0 0 moveto 16 0 lineto 16 16 lineto 0 16 lineto closepath
0 0 1 setrgbcolor fill
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 3 || svgInfo.Pages != 3 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 3 including final undelivered page", len(svgPages), svgInfo.Pages)
	}
	for index, expected := range []string{"#ff0000", "#00ff00", "#0000ff"} {
		if err := xml.Unmarshal(svgPages[index], new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
		if !bytes.Contains(svgPages[index], []byte(expected)) {
			t.Errorf("SVG page %d does not contain its expected color %s: %s", index+1, expected, svgPages[index])
		}
		for otherIndex, otherColor := range []string{"#ff0000", "#00ff00", "#0000ff"} {
			if otherIndex != index && bytes.Contains(svgPages[index], []byte(otherColor)) {
				t.Errorf("SVG page %d leaked color from page %d: %s", index+1, otherIndex+1, svgPages[index])
			}
		}
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 3 {
		t.Fatalf("PDF info.Pages = %d; want 3 including final undelivered page", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	if got := strings.Count(pdf, "/Type /Page /Parent"); got != 3 {
		t.Fatalf("PDF page object count = %d; want 3", got)
	}
	for index, expected := range []string{
		"1.000000 0.000000 0.000000 rg",
		"0.000000 1.000000 0.000000 rg",
		"0.000000 0.000000 1.000000 rg",
	} {
		if !strings.Contains(pdf, expected) {
			t.Errorf("PDF is missing page %d's expected color operator %q", index+1, expected)
		}
	}
}

// showpage delivers pixels but must preserve the active PostScript clip for
// subsequent raster painting. Clearing the delivered surface must not reset
// the graphics-state clipping region.
func TestRenderPagesPreservesClipAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
newpath 2 2 moveto 8 2 lineto 8 8 lineto 2 8 lineto closepath clip
newpath
showpage
0 0 10 10 rectfill
`)
	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages preserving clipping path: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	first := pages[0].RGBA()
	if got := first.RGBAAt(5, 5); got.A != 0 {
		t.Errorf("first page center = %+v; want transparent", got)
	}
	second := pages[1].RGBA()
	if got := second.RGBAAt(5, 5); got != (color.RGBA{R: 0, G: 0, B: 0, A: 255}) {
		t.Errorf("second page clipped center = %+v; want opaque black", got)
	}
	for _, point := range []image.Point{{X: 0, Y: 0}, {X: 1, Y: 5}, {X: 8, Y: 5}, {X: 9, Y: 9}} {
		if got := second.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("second page pixel outside retained clip at %v = %+v; want transparent", point, got)
		}
	}
}

// showpage must not behave like initgraphics: the current transformation
// matrix and fill color remain active when the next raster page is painted.
func TestRenderPagesPreservesCTMAndFillColorAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 10 10
2 2 translate
1 0 0 setrgbcolor
showpage
0 0 2 2 rectfill
`)
	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages preserving CTM and fill color: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	if got := pages[0].RGBA().RGBAAt(3, 6); got.A != 0 {
		t.Errorf("first page pixel = %+v; want transparent", got)
	}
	if got := pages[1].RGBA().RGBAAt(3, 6); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("second page translated fill pixel = %+v; want opaque red", got)
	}
	if got := pages[1].RGBA().RGBAAt(1, 8); got.A != 0 {
		t.Errorf("second page pixel outside translated rectangle = %+v; want transparent", got)
	}
}

// showpage preserves stroke parameters as part of the graphics state. The
// second page relies on the first page's width, round caps, and dash pattern.
// The eight-unit gap is wider than the four-unit round-cap diameter, so the
// dash-off assertions exercise a genuinely unpainted region.
func TestRenderPagesPreservesStrokeStateAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 12 10
4 setlinewidth
1 setlinecap
[2 6] 0 setdash
showpage
newpath 1 5 moveto 11 5 lineto stroke
`)
	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages preserving stroke state: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	pixels := pages[1].RGBA()
	for _, x := range []int{1, 2, 9, 10} {
		if got := pixels.RGBAAt(x, 5); got.A == 0 {
			t.Errorf("expected dash-on pixel at (%d,5), got transparent", x)
		}
	}
	for _, x := range []int{5, 6} {
		if got := pixels.RGBAAt(x, 5); got.A != 0 {
			t.Errorf("expected dash-off pixel at (%d,5), got %+v", x, got)
		}
	}
	if got := pixels.RGBAAt(2, 3); got.A == 0 {
		t.Errorf("stroke width was not retained: outer stroke pixel (2,3) is transparent")
	}
	if got := pages[0].RGBA().RGBAAt(2, 5); got.A != 0 {
		t.Errorf("first page unexpectedly contains stroke pixels: %+v", got)
	}
}

// showpage must preserve line-join and miter-limit parameters. Compare the
// second page against an equivalent uninterrupted render so the assertion
// covers the complete rasterized corner, not a hand-picked edge pixel.
func TestRenderPagesPreservesLineJoinAndMiterLimitAcrossShowPage(t *testing.T) {
	const drawing = `newpath 3 3 moveto 8 8 lineto 13 3 lineto stroke
`
	const style = `4 setlinewidth
0 setlinejoin
2 setmiterlimit
`
	withPageBreak := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 16 16
` + style + `showpage
` + drawing)
	withoutPageBreak := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 16 16
` + style + drawing)
	bevelJoin := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 16 16
4 setlinewidth
2 setlinejoin
2 setmiterlimit
` + drawing)

	pages, info, err := RenderPages(withPageBreak, Options{})
	if err != nil {
		t.Fatalf("RenderPages preserving line join and miter limit: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	reference, _, err := RenderPages(withoutPageBreak, Options{})
	if err != nil {
		t.Fatalf("RenderPages uninterrupted miter reference: %v", err)
	}
	bevel, _, err := RenderPages(bevelJoin, Options{})
	if err != nil {
		t.Fatalf("RenderPages bevel reference: %v", err)
	}
	if !bytes.Equal(pages[1].RGBA().Pix, reference[0].RGBA().Pix) {
		t.Fatal("second page corner differs from uninterrupted render; line join or miter limit was not preserved")
	}
	if bytes.Equal(reference[0].RGBA().Pix, bevel[0].RGBA().Pix) {
		t.Fatal("miter and bevel reference renders are identical; test geometry does not distinguish join styles")
	}
}



// Explicit output dimensions must be applied consistently to every page and
// every backend, including a final page that is not followed by showpage.
func TestMultiPageBackendsPreserveExplicitRasterDimensions(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
0 1 0 setrgbcolor 1 1 7 7 rectfill
`)
	options := Options{Width: 16, Height: 8}

	rasterPages, rasterInfo, err := RenderPages(source, options)
	if err != nil {
		t.Fatalf("RenderPages with explicit dimensions: %v", err)
	}
	if len(rasterPages) != 3 || rasterInfo.Pages != 3 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 3", len(rasterPages), rasterInfo.Pages)
	}
	for index, page := range rasterPages {
		if got := page.Bounds().Size(); got != (image.Point{X: 16, Y: 8}) {
			t.Errorf("raster page %d dimensions = %v; want 16x8", index+1, got)
		}
	}

	pngPages, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages with explicit dimensions: %v", err)
	}
	if len(pngPages) != 3 || pngInfo.Pages != 3 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 3", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 16, Y: 8}) {
			t.Errorf("PNG page %d dimensions = %v; want 16x8", index+1, got)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages with explicit dimensions: %v", err)
	}
	if len(jpegPages) != 3 || jpegInfo.Pages != 3 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 3", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 16, Y: 8}) {
			t.Errorf("JPEG page %d dimensions = %v; want 16x8", index+1, got)
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, options)
	if err != nil {
		t.Fatalf("RenderSVGPages with explicit dimensions: %v", err)
	}
	if len(svgPages) != 3 || svgInfo.Pages != 3 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 3", len(svgPages), svgInfo.Pages)
	}
	for index, encoded := range svgPages {
		if !bytes.Contains(encoded, []byte(`width="16" height="8" viewBox="0 0 16 8"`)) {
			t.Errorf("SVG page %d does not retain 16x8 dimensions: %s", index+1, encoded)
		}
		if err := xml.Unmarshal(encoded, new(struct{})); err != nil {
			t.Errorf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
	}

	var pdf bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdf, options)
	if err != nil {
		t.Fatalf("RenderPDF with explicit dimensions: %v", err)
	}
	if pdfInfo.Pages != 3 {
		t.Fatalf("PDF pages = %d; want 3", pdfInfo.Pages)
	}
	pdfSource := pdf.String()
	if !strings.Contains(pdfSource, "/Count 3") {
		t.Fatalf("PDF page tree does not declare three pages: %s", pdfSource)
	}
	if got := strings.Count(pdfSource, "/Type /Page /Parent 2 0 R /MediaBox [0 0 8.000000 8.000000]"); got != 3 {
		t.Fatalf("PDF pages with 8x8 PostScript media bounds = %d; want 3", got)
	}
}


func TestPDFReusesIdenticalImageResourcesWithinPage(t *testing.T) {
	firstPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	firstPixels.SetRGBA(0, 0, color.RGBA{R: 100, G: 50, B: 25, A: 128})
	differentPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	differentPixels.SetRGBA(0, 0, color.RGBA{R: 100, G: 50, B: 25, A: 64})

	first := graphics.ImageOperation{Pixels: firstPixels, Matrix: graphics.Matrix{A: 1, D: 1, TX: 1}}
	repeated := graphics.ImageOperation{Pixels: firstPixels, Matrix: graphics.Matrix{A: 2, D: 2, TX: 3}}
	different := graphics.ImageOperation{Pixels: differentPixels, Matrix: graphics.Matrix{A: 1, D: 1, TX: 5}}
	events := []paintEvent{{image: &first}, {image: &repeated}, {image: &different}}

	content, _, resources, err := pdfContentOrderedWithImages(events, 10, 10, 10, 10)
	if err != nil {
		t.Fatalf("build PDF content with repeated images: %v", err)
	}
	if len(resources) != 2 {
		t.Fatalf("PDF image resource count = %d; want 2 unique pixel payloads", len(resources))
	}
	if resources[0].Name != "Im1" || resources[1].Name != "Im2" {
		t.Fatalf("PDF image resource names = %q, %q; want Im1, Im2", resources[0].Name, resources[1].Name)
	}
	if got := strings.Count(string(content), "/Im1 Do"); got != 2 {
		t.Fatalf("Im1 paint count = %d; want 2 placements sharing the resource", got)
	}
	if got := strings.Count(string(content), "/Im2 Do"); got != 1 {
		t.Fatalf("Im2 paint count = %d; want 1 placement for distinct alpha samples", got)
	}
	if !strings.Contains(string(content), "1.000000 0.000000 0.000000 1.000000 1.000000 0.000000 cm") ||
		!strings.Contains(string(content), "2.000000 0.000000 0.000000 2.000000 3.000000 0.000000 cm") {
		t.Fatalf("deduplicating image samples changed per-placement transforms: %s", content)
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: content, images: resources}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF with deduplicated image resources: %v", err)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 4 {
		t.Fatalf("PDF image and soft-mask XObject count = %d; want 4", got)
	}
	if got := bytes.Count(pdf, []byte("/SMask ")); got != 2 {
		t.Fatalf("PDF soft-mask references = %d; want 2 (one per unique partial-alpha image)", got)
	}
}


func TestPDFReusesDeviceGrayImagesWithDifferentUnusedRGBChannels(t *testing.T) {
	firstPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	firstPixels.SetRGBA(0, 0, color.RGBA{R: 80, G: 20, B: 240, A: 255})
	secondPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	secondPixels.SetRGBA(0, 0, color.RGBA{R: 80, G: 240, B: 10, A: 255})

	first := graphics.ImageOperation{
		Pixels: firstPixels, ColorSpace: graphics.ImageColorSpaceGray,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	second := graphics.ImageOperation{
		Pixels: secondPixels, ColorSpace: graphics.ImageColorSpaceGray,
		Matrix: graphics.Matrix{A: 1, D: 1, TX: 2},
	}
	content, _, resources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &first}, {image: &second}}, 3, 1, 3, 1,
	)
	if err != nil {
		t.Fatalf("encode equivalent DeviceGray images: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("DeviceGray image resources = %d; want one shared resource", len(resources))
	}
	if !bytes.Equal(resources[0].Gray, []byte{80}) || len(resources[0].RGB) != 0 {
		t.Fatalf("shared DeviceGray samples = %#v; want one gray sample", resources[0])
	}
	if got := strings.Count(string(content), "/Im1 Do"); got != 2 {
		t.Fatalf("DeviceGray image paint operations = %d; want 2", got)
	}
}


func TestPDFImageResourceDigestSeparatesDimensionsAndAlphaPresence(t *testing.T) {
	rgb := []byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc}
	base := pdfImageResourceDigest(2, 1, rgb, nil)
	cases := []struct {
		name   string
		width  int
		height int
		alpha  []byte
	}{
		{name: "different dimensions", width: 1, height: 2},
		{name: "different width", width: 3, height: 1},
		{name: "alpha present", width: 2, height: 1, alpha: []byte{255, 255}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := pdfImageResourceDigest(testCase.width, testCase.height, rgb, testCase.alpha); got == base {
				t.Fatalf("image digest collided with 2x1 opaque resource for %+v", testCase)
			}
		})
	}
	if got := pdfImageResourceDigest(2, 1, rgb, nil); got != base {
		t.Fatal("identical image payload produced a non-deterministic digest")
	}
	grayDigest := pdfImageResourceDigestWithColorSpace(2, 1, graphics.ImageColorSpaceGray, rgb, nil)
	if grayDigest == base {
		t.Fatal("identical sample bytes in DeviceGray and DeviceRGB collided")
	}
	if got := pdfImageResourceDigestWithColorSpace(2, 1, graphics.ImageColorSpaceGray, rgb, nil); got != grayDigest {
		t.Fatal("identical DeviceGray payload produced a non-deterministic digest")
	}
}


func TestPDFImagePixelsDigestMatchesSerializedSamples(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(2, 3, 4, 5))
	pixels.SetRGBA(2, 3, color.RGBA{R: 120, G: 60, B: 30, A: 255})
	pixels.SetRGBA(3, 3, color.RGBA{R: 10, G: 20, B: 30, A: 128})
	pixels.SetRGBA(2, 4, color.RGBA{R: 200, G: 100, B: 50, A: 64})
	pixels.SetRGBA(3, 4, color.RGBA{R: 1, G: 2, B: 3, A: 0})

	rgb := make([]byte, 0, 12)
	alpha := make([]byte, 0, 4)
	for y := 3; y < 5; y++ {
		for x := 2; x < 4; x++ {
			pixel := color.NRGBAModel.Convert(pixels.At(x, y)).(color.NRGBA)
			rgb = append(rgb, pixel.R, pixel.G, pixel.B)
			alpha = append(alpha, pixel.A)
		}
	}
	got, hasAlpha := pdfImagePixelsDigest(pixels)
	if !hasAlpha {
		t.Fatal("partially transparent pixels were not detected")
	}
	if want := pdfImageResourceDigest(2, 2, rgb, alpha); got != want {
		t.Fatalf("streamed pixel digest = %x; serialized sample digest = %x", got, want)
	}
}


func TestPDFImagePixelsDigestOpaqueMatchesSerializedSamples(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(-2, 5, 1, 7))
	pixels.Stride += 7
	pixels.Pix = make([]byte, pixels.Stride*pixels.Rect.Dy())
	values := [][]color.RGBA{
		{{R: 12, G: 34, B: 56, A: 255}, {R: 90, G: 80, B: 70, A: 255}, {R: 1, G: 2, B: 3, A: 255}},
		{{R: 200, G: 100, B: 50, A: 255}, {R: 10, G: 20, B: 30, A: 255}, {R: 255, G: 240, B: 220, A: 255}},
	}
	rgb := make([]byte, 0, 18)
	for row, y := range []int{5, 6} {
		for column, x := range []int{-2, -1, 0} {
			value := values[row][column]
			pixels.SetRGBA(x, y, value)
			normalized := color.NRGBAModel.Convert(value).(color.NRGBA)
			rgb = append(rgb, normalized.R, normalized.G, normalized.B)
		}
	}
	got, hasAlpha := pdfImagePixelsDigest(pixels)
	if hasAlpha {
		t.Fatal("fully opaque pixels were reported as having an alpha plane")
	}
	if want := pdfImageResourceDigest(3, 2, rgb, nil); got != want {
		t.Fatalf("opaque streamed pixel digest = %x; serialized sample digest = %x", got, want)
	}
}

func TestPDFImagePixelsDigestLazilyBuildsAlphaPlane(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 3, 2))
	values := []color.RGBA{
		{R: 10, G: 20, B: 30, A: 255},
		{R: 40, G: 50, B: 60, A: 255},
		{R: 70, G: 80, B: 90, A: 255},
		{R: 11, G: 21, B: 31, A: 255},
		{R: 41, G: 51, B: 61, A: 255},
		{R: 71, G: 81, B: 91, A: 127},
	}
	rgb := make([]byte, 0, len(values)*3)
	alpha := make([]byte, 0, len(values))
	for index, value := range values {
		pixels.SetRGBA(index%3, index/3, value)
		normalized := color.NRGBAModel.Convert(value).(color.NRGBA)
		rgb = append(rgb, normalized.R, normalized.G, normalized.B)
		alpha = append(alpha, normalized.A)
	}

	got, hasAlpha := pdfImagePixelsDigest(pixels)
	if !hasAlpha {
		t.Fatal("transparent sample was not detected")
	}
	if want := pdfImageResourceDigest(3, 2, rgb, alpha); got != want {
		t.Fatalf("lazy alpha digest = %x; serialized sample digest = %x", got, want)
	}
}


func TestPDFGrayImagePixelsDigestMatchesSerializedSamples(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(2, 3, 4, 4))
	pixels.SetRGBA(2, 3, color.RGBA{R: 80, G: 20, B: 240, A: 255})
	pixels.SetRGBA(3, 3, color.RGBA{R: 160, G: 240, B: 10, A: 128})

	gray := make([]byte, 0, 2)
	alpha := make([]byte, 0, 2)
	for x := 2; x < 4; x++ {
		pixel := color.NRGBAModel.Convert(pixels.At(x, 3)).(color.NRGBA)
		gray = append(gray, pixel.R)
		alpha = append(alpha, pixel.A)
	}

	got, hasAlpha := pdfImagePixelsDigestWithColorSpace(pixels, graphics.ImageColorSpaceGray)
	if !hasAlpha {
		t.Fatal("partially transparent grayscale pixels were not detected")
	}
	if want := pdfImageResourceDigestWithColorSpace(2, 1, graphics.ImageColorSpaceGray, gray, alpha); got != want {
		t.Fatalf("DeviceGray pixel digest = %x; serialized sample digest = %x", got, want)
	}

	opaque := image.NewRGBA(image.Rect(0, 0, 2, 1))
	opaque.SetRGBA(0, 0, color.RGBA{R: 80, G: 20, B: 240, A: 255})
	opaque.SetRGBA(1, 0, color.RGBA{R: 80, G: 200, B: 30, A: 255})
	first, firstHasAlpha := pdfImagePixelsDigestWithColorSpace(opaque, graphics.ImageColorSpaceGray)
	if firstHasAlpha {
		t.Fatal("opaque grayscale pixels reported transparency")
	}
	opaque.SetRGBA(1, 0, color.RGBA{R: 80, G: 1, B: 1, A: 255})
	second, secondHasAlpha := pdfImagePixelsDigestWithColorSpace(opaque, graphics.ImageColorSpaceGray)
	if secondHasAlpha || first != second {
		t.Fatal("DeviceGray digest depends on RGB channels that are not serialized")
	}
}


func TestPDFImagePixelsDigestMatchesSerializedSamplesWithPaddedStride(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(3, 5, 6, 7))
	pixels.Stride += 5
	pixels.Pix = make([]byte, pixels.Stride*pixels.Rect.Dy())
	values := [][]color.RGBA{
		{{R: 12, G: 34, B: 56, A: 255}, {R: 90, G: 80, B: 70, A: 128}, {R: 1, G: 2, B: 3, A: 0}},
		{{R: 200, G: 100, B: 50, A: 64}, {R: 10, G: 20, B: 30, A: 255}, {R: 255, G: 240, B: 220, A: 192}},
	}
	rgb := make([]byte, 0, 18)
	alpha := make([]byte, 0, 6)
	for row, y := range []int{5, 6} {
		for column, x := range []int{3, 4, 5} {
			value := values[row][column]
			pixels.SetRGBA(x, y, value)
			normalized := color.NRGBAModel.Convert(value).(color.NRGBA)
			rgb = append(rgb, normalized.R, normalized.G, normalized.B)
			alpha = append(alpha, normalized.A)
		}
	}
	got, hasAlpha := pdfImagePixelsDigest(pixels)
	if !hasAlpha {
		t.Fatal("partially transparent pixels were not detected")
	}
	if want := pdfImageResourceDigest(3, 2, rgb, alpha); got != want {
		t.Fatalf("padded-stride pixel digest = %x; serialized sample digest = %x", got, want)
	}
}

func TestPDFUnpremultiplyRGBAExactlyMatchesColorModel(t *testing.T) {
	for alpha := 0; alpha <= 255; alpha++ {
		for sample := 0; sample <= 255; sample++ {
			red, green, blue := byte(sample), byte(255-sample), byte((sample*37)%256)
			gotRed, gotGreen, gotBlue := pdfUnpremultiplyRGBA(red, green, blue, byte(alpha))
			want := color.NRGBAModel.Convert(color.RGBA{R: red, G: green, B: blue, A: byte(alpha)}).(color.NRGBA)
			if gotRed != want.R || gotGreen != want.G || gotBlue != want.B {
				t.Fatalf("input RGBA=(%d,%d,%d,%d): got RGB=(%d,%d,%d), want (%d,%d,%d)", red, green, blue, alpha, gotRed, gotGreen, gotBlue, want.R, want.G, want.B)
			}
		}
	}
}

func TestWriteCompressedPDFRasterStreamsMatchPixelSamples(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(-2, 3, 2, 5))
	for i := 0; i < len(pixels.Pix); i += 4 {
		pixels.Pix[i] = byte(30 + i%90)
		pixels.Pix[i+1] = byte(50 + i%70)
		pixels.Pix[i+2] = byte(70 + i%50)
		pixels.Pix[i+3] = byte(100 + i%156)
	}
	rgb, alpha, err := pdfRasterPixelSamples(pixels)
	if err != nil {
		t.Fatal(err)
	}
	decompress := func(t *testing.T, build func(*bytes.Buffer, []int) error) []byte {
		t.Helper()
		var output bytes.Buffer
		offsets := make([]int, 2)
		if err := build(&output, offsets); err != nil {
			t.Fatal(err)
		}
		stream := bytes.Index(output.Bytes(), []byte("stream\n"))
		if stream < 0 {
			t.Fatal("compressed stream marker missing")
		}
		reader, err := zlib.NewReader(bytes.NewReader(output.Bytes()[stream+len("stream\n"):]))
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		decoded, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return decoded
	}
	rgbDecoded := decompress(t, func(output *bytes.Buffer, offsets []int) error {
		return writeCompressedPDFRasterImageObject(output, offsets, 1, "<< ", " >>", pixels)
	})
	if !bytes.Equal(rgbDecoded, rgb) {
		t.Fatal("streamed RGB samples differ from reference conversion")
	}
	alphaDecoded := decompress(t, func(output *bytes.Buffer, offsets []int) error {
		return writeCompressedPDFRasterAlphaObject(output, offsets, 1, "<< ", " >>", pixels)
	})
	if !bytes.Equal(alphaDecoded, alpha) {
		t.Fatal("streamed alpha samples differ from reference conversion")
	}
}

func TestPDFRasterPixelSamplesAllocatesAlphaOnlyWhenNeeded(t *testing.T) {
	opaque := image.NewRGBA(image.Rect(3, 4, 5, 6))
	opaque.SetRGBA(3, 4, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	opaque.SetRGBA(4, 4, color.RGBA{R: 40, G: 50, B: 60, A: 255})
	opaque.SetRGBA(3, 5, color.RGBA{R: 70, G: 80, B: 90, A: 255})
	opaque.SetRGBA(4, 5, color.RGBA{R: 100, G: 110, B: 120, A: 255})
	rgb, alpha, err := pdfRasterPixelSamples(opaque)
	if err != nil {
		t.Fatalf("encode opaque raster samples: %v", err)
	}
	if alpha != nil {
		t.Fatalf("opaque raster allocated alpha samples: %v", alpha)
	}
	if got, want := rgb, []byte{10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120}; !bytes.Equal(got, want) {
		t.Fatalf("opaque RGB samples = %v; want %v", got, want)
	}

	transparent := image.NewRGBA(image.Rect(2, 2, 4, 3))
	transparent.SetRGBA(2, 2, color.RGBA{R: 255, A: 255})
	transparent.SetRGBA(3, 2, color.RGBA{B: 255, A: 128})
	_, alpha, err = pdfRasterPixelSamples(transparent)
	if err != nil {
		t.Fatalf("encode transparent raster samples: %v", err)
	}
	if got, want := alpha, []byte{255, 128}; !bytes.Equal(got, want) {
		t.Fatalf("transparent alpha samples = %v; want %v", got, want)
	}
}


 
func TestPDFRasterHasTransparency(t *testing.T) {
	opaque := image.NewRGBA(image.Rect(3, 4, 5, 6))
	for y := 4; y < 6; y++ {
		for x := 3; x < 5; x++ {
			opaque.SetRGBA(x, y, color.RGBA{R: 10, G: 20, B: 30, A: 255})
		}
	}
	if got, err := pdfRasterHasTransparency(opaque); err != nil || got {
		t.Fatalf("opaque transparency = %v, error = %v; want false, nil", got, err)
	}

	transparent := image.NewRGBA(image.Rect(-2, 7, 0, 8))
	transparent.Stride = 12
	transparent.Pix = make([]byte, 12)
	transparent.Pix[transparent.PixOffset(-1, 7)+3] = 127
	if got, err := pdfRasterHasTransparency(transparent); err != nil || !got {
		t.Fatalf("transparent image detection = %v, error = %v; want true, nil", got, err)
	}

	if got, err := pdfRasterHasTransparency(nil); !errors.Is(err, ErrInvalidOptions) || got {
		t.Fatalf("nil image transparency = %v, error = %v; want false, ErrInvalidOptions", got, err)
	}
}

func TestPDFRasterPixelSamplesRejectsInvalidRGBAStorage(t *testing.T) {
	tests := []struct {
		name   string
		pixels *image.RGBA
	}{
		{name: "nil pixels"},
		{name: "empty bounds", pixels: &image.RGBA{Rect: image.Rectangle{}}},
		{name: "missing backing bytes", pixels: &image.RGBA{Pix: nil, Stride: 4, Rect: image.Rect(0, 0, 1, 1)}},
		{name: "short row stride", pixels: &image.RGBA{Pix: make([]byte, 4), Stride: 3, Rect: image.Rect(0, 0, 1, 1)}},
		{name: "truncated final row", pixels: &image.RGBA{Pix: make([]byte, 7), Stride: 4, Rect: image.Rect(0, 0, 1, 2)}},
		{name: "overflowing row size", pixels: &image.RGBA{Stride: int(^uint(0) >> 1), Rect: image.Rect(0, 0, int(^uint(0)>>1), 2)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, _, err := pdfRasterPixelSamples(test.pixels); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("pdfRasterPixelSamples error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}


func TestPDFRasterPixelSamplesSupportsPaddedStrideAndNegativeBounds(t *testing.T) {
	pixels := &image.RGBA{
		Pix:    make([]byte, 12),
		Stride: 8,
		Rect:   image.Rect(-3, -2, -2, 0),
	}
	pixels.SetRGBA(-3, -2, color.RGBA{R: 11, G: 22, B: 33, A: 255})
	// image.RGBA stores premultiplied channels. Conversion back to NRGBA
	// quantizes 8-bit channels, so assert the standard library's exact result.
	pixels.SetRGBA(-3, -1, color.RGBA{R: 20, G: 30, B: 40, A: 128})
	// Poison the inter-row padding: it must never leak into serialized samples.
	copy(pixels.Pix[4:8], []byte{250, 251, 252, 253})

	rgb, alpha, err := pdfRasterPixelSamples(pixels)
	if err != nil {
		t.Fatalf("encode padded negative-origin RGBA: %v", err)
	}
	if got, want := rgb, []byte{11, 22, 33, 39, 59, 79}; !bytes.Equal(got, want) {
		t.Fatalf("RGB samples = %v; want %v", got, want)
	}
	if got, want := alpha, []byte{255, 128}; !bytes.Equal(got, want) {
		t.Fatalf("alpha samples = %v; want %v", got, want)
	}
}


// TestPDFPreservesDeviceGrayImageSamples verifies that PostScript grayscale
// image operations become one-channel PDF image XObjects, while neutral RGB
// images remain DeviceRGB and cannot alias the grayscale resource.
func TestPDFPreservesDeviceGrayImageSamples(t *testing.T) {
	grayPixels := image.NewRGBA(image.Rect(0, 0, 2, 1))
	grayPixels.SetRGBA(0, 0, color.RGBA{R: 0x22, G: 0x22, B: 0x22, A: 255})
	grayPixels.SetRGBA(1, 0, color.RGBA{R: 0xCC, G: 0xCC, B: 0xCC, A: 255})
	rgbPixels := image.NewRGBA(image.Rect(0, 0, 2, 1))
	rgbPixels.SetRGBA(0, 0, color.RGBA{R: 0x22, G: 0x22, B: 0x22, A: 255})
	rgbPixels.SetRGBA(1, 0, color.RGBA{R: 0xCC, G: 0xCC, B: 0xCC, A: 255})

	grayOperation := graphics.ImageOperation{
		Pixels: grayPixels, ColorSpace: graphics.ImageColorSpaceGray,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	rgbOperation := graphics.ImageOperation{
		Pixels: rgbPixels, ColorSpace: graphics.ImageColorSpaceRGB,
		Matrix: graphics.Matrix{A: 1, D: 1, TX: 2},
	}
	repeatedGrayOperation := grayOperation
	repeatedGrayOperation.Matrix.TX = 4
	content, _, resources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &grayOperation}, {image: &rgbOperation}, {image: &repeatedGrayOperation}}, 6, 1, 6, 1,
	)
	if err != nil {
		t.Fatalf("encode grayscale and RGB image resources: %v", err)
	}
	if len(resources) != 2 {
		t.Fatalf("image resources = %d; want distinct DeviceGray and DeviceRGB resources", len(resources))
	}
	if resources[0].ColorSpace != graphics.ImageColorSpaceGray ||
		!bytes.Equal(resources[0].Gray, []byte{0x22, 0xCC}) || len(resources[0].RGB) != 0 {
		t.Fatalf("grayscale resource = %#v; want two one-channel samples", resources[0])
	}
	if resources[1].ColorSpace != graphics.ImageColorSpaceRGB ||
		!bytes.Equal(resources[1].RGB, []byte{0x22, 0x22, 0x22, 0xCC, 0xCC, 0xCC}) {
		t.Fatalf("neutral RGB resource = %#v; want six RGB samples", resources[1])
	}
	if got := strings.Count(string(content), "/Im1 Do"); got != 2 {
		t.Fatalf("DeviceGray image placements = %d; want 2 placements sharing one resource", got)
	}
	if got := strings.Count(string(content), "/Im2 Do"); got != 1 {
		t.Fatalf("DeviceRGB image placements = %d; want 1", got)
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: content, images: resources}}, 6, 1)
	if err != nil {
		t.Fatalf("build PDF with grayscale image resources: %v", err)
	}
	grayStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(grayStreams) != 1 || !bytes.Equal(grayStreams[0], []byte{0x22, 0xCC}) {
		t.Fatalf("decoded DeviceGray image streams = %v; want [[34 204]]", grayStreams)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0x22, 0x22, 0x22, 0xCC, 0xCC, 0xCC}) {
		t.Fatalf("decoded DeviceRGB image streams = %v; want six RGB samples", rgbStreams)
	}
}


// TestPDFGrayImageSoftMaskPreservesSingleChannelSamples verifies that a
// partially transparent grayscale image keeps one color sample per pixel and
// uses a separate one-channel DeviceGray soft mask.
func TestPDFGrayImageSoftMaskPreservesSingleChannelSamples(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 1))
	pixels.SetRGBA(0, 0, color.RGBA{R: 0x33, G: 0x33, B: 0x33, A: 255})
	// image.RGBA stores premultiplied samples; set the valid premultiplied
	// value directly so conversion back to NRGBA recovers the intended gray.
	pixels.SetRGBA(1, 0, color.RGBA{R: 0x4D, G: 0x4D, B: 0x4D, A: 128})
	operation := graphics.ImageOperation{
		Pixels: pixels, ColorSpace: graphics.ImageColorSpaceGray,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	content, _, resources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &operation}}, 2, 1, 2, 1,
	)
	if err != nil {
		t.Fatalf("encode partially transparent DeviceGray image: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("grayscale image resources = %d; want 1", len(resources))
	}
	resource := resources[0]
	wantTranslucentGray := color.NRGBAModel.Convert(pixels.At(1, 0)).(color.NRGBA).R
	if resource.ColorSpace != graphics.ImageColorSpaceGray ||
		!bytes.Equal(resource.Gray, []byte{0x33, wantTranslucentGray}) ||
		len(resource.RGB) != 0 ||
		!bytes.Equal(resource.Alpha, []byte{255, 128}) {
		t.Fatalf("grayscale image resource = %#v; want two gray samples and separate alpha", resource)
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: content, images: resources}}, 2, 1)
	if err != nil {
		t.Fatalf("build PDF with transparent DeviceGray image: %v", err)
	}
	if !bytes.Contains(pdf, []byte("/ColorSpace /DeviceGray")) ||
		!bytes.Contains(pdf, []byte("/SMask ")) {
		t.Fatalf("PDF grayscale image does not reference a DeviceGray soft mask: %s", pdf)
	}
	streams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(streams) != 2 {
		t.Fatalf("DeviceGray image and soft-mask streams = %d; want 2", len(streams))
	}
	want := [][]byte{{0x33, 0x99}, {255, 128}}
	for _, expected := range want {
		found := false
		for _, stream := range streams {
			if bytes.Equal(stream, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("DeviceGray streams %v do not contain expected samples %v", streams, expected)
		}
	}
}


// TestPDFImageResourcesArePageLocal verifies that identical resource names on
// different pages resolve to distinct image objects and retain each page's
// own color space and samples.
// TestValidatePDFImageResourcesRejectsUnknownColorSpace prevents invalid
// internal color-space values from being silently serialized as DeviceRGB.
// TestBuildPDFWithFontResourcesRejectsInvalidImageResources keeps the
// single-page PDF serializer from bypassing the shared image validation rules.
func TestBuildPDFWithFontResourcesRejectsInvalidImageResources(t *testing.T) {
	valid := pdfImageResource{
		Name: "Im1", Width: 1, Height: 1,
		RGB: []byte{0x11, 0x22, 0x33},
		ColorSpace: graphics.ImageColorSpaceRGB,
	}
	tests := []struct {
		name    string
		images  []pdfImageResource
		content []byte
	}{
		{name: "unknown color space", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2, 3}}}, content: []byte("/Im1 Do")},
		{name: "short RGB samples", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2}, ColorSpace: graphics.ImageColorSpaceRGB}}, content: []byte("/Im1 Do")},
		{name: "unresolved image reference", images: []pdfImageResource{valid}, content: []byte("/Im2 Do")},
		{name: "duplicate resource names", images: []pdfImageResource{valid, valid}, content: []byte("/Im1 Do")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pdf := buildPDFWithFontResources(test.content, 10, 10, nil, test.images)
			if len(pdf) != 0 {
				t.Fatalf("invalid image resources produced %d PDF bytes", len(pdf))
			}
		})
	}
}

func TestValidatePDFImageResourcesRejectsUnknownColorSpace(t *testing.T) {
	resource := pdfImageResource{
		Name: "Im1", Width: 1, Height: 1,
		RGB: []byte{0x11, 0x22, 0x33},
		ColorSpace: graphics.ImageColorSpaceUnknown,
	}
	if err := validatePDFImageResources([]pdfImageResource{resource}); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("validate unknown image color space error = %v; want %v", err, ErrInvalidOptions)
	}
}

func TestBuildVectorPagesPDFSharesIdenticalImagesWithPageLocalNames(t *testing.T) {
	imageA := pdfImageResource{
		Name: "ImFirst", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{0x12, 0x34, 0x56},
	}
	imageB := imageA
	imageB.Name = "ImSecond"
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		{content: []byte("/ImFirst Do\n"), images: []pdfImageResource{imageA}},
		{content: []byte("/ImSecond Do\n"), images: []pdfImageResource{imageB}},
	}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF with shared image under page-local names: %v", err)
	}

	objectFor := func(name string) string {
		t.Helper()
		needle := []byte("/" + name + " ")
		index := bytes.Index(pdf, needle)
		if index < 0 {
			t.Fatalf("missing page-local XObject resource %q", name)
		}
		fields := strings.Fields(string(pdf[index+len(needle):]))
		if len(fields) < 3 || fields[1] != "0" || fields[2] != "R" {
			t.Fatalf("invalid XObject reference for %s: %q", name, fields)
		}
		return fields[0]
	}
	first, second := objectFor("ImFirst"), objectFor("ImSecond")
	if first != second {
		t.Fatalf("identical image resources use objects %s and %s; want one shared object", first, second)
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 1 {
		t.Fatalf("image object definitions = %d; want 1", got)
	}
	if !bytes.Contains(pdf, []byte("/ImFirst Do")) || !bytes.Contains(pdf, []byte("/ImSecond Do")) {
		t.Fatal("page content streams did not retain their independent XObject names")
	}
}

func TestBuildVectorPagesPDFRejectsDuplicateOrUnboundImageNames(t *testing.T) {
	valid := pdfImageResource{
		Name: "Im1", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3},
	}
	tests := []struct {
		name    string
		content string
		images  []pdfImageResource
	}{
		{name: "duplicate names", content: "/Im1 Do", images: []pdfImageResource{valid, valid}},
		{name: "unbound content name", content: "/ImMissing Do", images: []pdfImageResource{valid}},
		{name: "missing Do operand", content: "Do", images: []pdfImageResource{valid}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildVectorPagesPDF([]pdfVectorPage{{
				content: []byte(test.content), images: test.images,
			}}, 10, 10)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("buildVectorPagesPDF error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}

func TestPDFImageResourcesArePageLocal(t *testing.T) {
	grayPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	grayPixels.SetRGBA(0, 0, color.RGBA{R: 0x44, G: 0x44, B: 0x44, A: 255})
	rgbPixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	rgbPixels.SetRGBA(0, 0, color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 255})
	grayOperation := graphics.ImageOperation{
		Pixels: grayPixels, ColorSpace: graphics.ImageColorSpaceGray,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	rgbOperation := graphics.ImageOperation{
		Pixels: rgbPixels, ColorSpace: graphics.ImageColorSpaceRGB,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	grayContent, _, grayResources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &grayOperation}}, 1, 1, 1, 1,
	)
	if err != nil {
		t.Fatalf("build first-page grayscale image: %v", err)
	}
	rgbContent, _, rgbResources, err := pdfContentOrderedWithImages(
		[]paintEvent{{image: &rgbOperation}}, 1, 1, 1, 1,
	)
	if err != nil {
		t.Fatalf("build second-page RGB image: %v", err)
	}
	if grayResources[0].Name != "Im1" || rgbResources[0].Name != "Im1" {
		t.Fatalf("page-local image names = %q and %q; want Im1 on both pages", grayResources[0].Name, rgbResources[0].Name)
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		{content: grayContent, images: grayResources},
		{content: rgbContent, images: rgbResources},
	}, 1, 1)
	if err != nil {
		t.Fatalf("build multipage PDF with page-local images: %v", err)
	}
	var imageObjectNumbers []string
	for remaining := string(pdf); ; {
		index := strings.Index(remaining, "/Im1 ")
		if index < 0 {
			break
		}
		fields := strings.Fields(remaining[index+len("/Im1 "):])
		if len(fields) == 0 {
			t.Fatalf("missing image object reference after /Im1 in PDF: %s", pdf)
		}
		if len(fields) >= 3 && fields[1] == "0" && fields[2] == "R" {
			imageObjectNumbers = append(imageObjectNumbers, fields[0])
		}
		remaining = remaining[index+len("/Im1 "):]
	}
	if len(imageObjectNumbers) != 2 || imageObjectNumbers[0] == imageObjectNumbers[1] {
		t.Fatalf("page-local /Im1 object references = %v; want two distinct objects", imageObjectNumbers)
	}
	grayStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(grayStreams) != 1 || !bytes.Equal(grayStreams[0], []byte{0x44}) {
		t.Fatalf("first-page DeviceGray streams = %v; want [[68]]", grayStreams)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0x12, 0x34, 0x56}) {
		t.Fatalf("second-page DeviceRGB streams = %v; want [[18 52 86]]", rgbStreams)
	}
	if !bytes.Contains(pdf, []byte("/Count 2")) {
		t.Fatalf("PDF page tree does not retain both pages: %s", pdf)
	}
}

func TestBuildVectorPagesPDFPreservesMultiPageRGBGrayAndAlphaImages(t *testing.T) {
	rgb := pdfImageResource{
		Name: "ImRGB", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{0x10, 0x20, 0x30},
	}
	gray := pdfImageResource{
		Name: "ImGray", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceGray, Gray: []byte{0x44},
	}
	alpha := pdfImageResource{
		Name: "ImAlphaA", Width: 1, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{0x12, 0x34, 0x56},
		Alpha: []byte{0x80},
	}
	alphaAlias := alpha
	alphaAlias.Name = "ImAlphaB"
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		{content: []byte("/ImRGB Do\n"), images: []pdfImageResource{rgb}},
		{content: []byte("/ImGray Do\n"), images: []pdfImageResource{gray}},
		{content: []byte("/ImAlphaA Do\n"), images: []pdfImageResource{alpha}},
		{content: []byte("/ImAlphaB Do\n"), images: []pdfImageResource{alphaAlias}},
	}, 1, 1)
	if err != nil {
		t.Fatalf("build multi-page PDF with RGB, Gray, and alpha images: %v", err)
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 4 {
		t.Fatalf("image and soft-mask object definitions = %d; want 4", got)
	}
	if got := strings.Count(string(pdf), "/SMask "); got != 1 {
		t.Fatalf("soft-mask references = %d; want one shared alpha-bearing image", got)
	}
	if !bytes.Contains(pdf, []byte("/Count 4")) {
		t.Fatal("PDF page tree does not retain all four image pages")
	}
	for _, name := range []string{"ImRGB", "ImGray", "ImAlphaA", "ImAlphaB"} {
		if !bytes.Contains(pdf, []byte("/"+name+" Do")) {
			t.Errorf("page content does not contain /%s Do", name)
		}
	}
	resourceObject := func(name string) string {
		t.Helper()
		marker := []byte("/" + name + " ")
		index := bytes.Index(pdf, marker)
		if index < 0 {
			t.Fatalf("missing page-local resource %q", name)
		}
		fields := strings.Fields(string(pdf[index+len(marker):]))
		if len(fields) < 3 || fields[1] != "0" || fields[2] != "R" {
			t.Fatalf("invalid indirect reference for %s: %q", name, fields)
		}
		return fields[0]
	}
	if first, second := resourceObject("ImAlphaA"), resourceObject("ImAlphaB"); first != second {
		t.Fatalf("identical alpha-bearing image objects = %s and %s; want shared object", first, second)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 ||
		!bytes.Equal(rgbStreams[0], rgb.RGB) ||
		!bytes.Equal(rgbStreams[1], alpha.RGB) {
		t.Fatalf("decoded RGB image streams = %v; want opaque and alpha-bearing samples", rgbStreams)
	}
	grayStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(grayStreams) != 2 ||
		!bytes.Equal(grayStreams[0], gray.Gray) ||
		!bytes.Equal(grayStreams[1], alpha.Alpha) {
		t.Fatalf("decoded DeviceGray streams = %v; want grayscale image and alpha mask samples", grayStreams)
	}
}

func TestValidatePDFRasterPagesEnforcesImageAndObjectInvariants(t *testing.T) {
	validOpaque := pdfRasterPage{
		width: 2, height: 1, rgb: []byte{1, 2, 3, 4, 5, 6},
		pageObject: 3, contentObject: 4, imageObject: 5,
	}
	validAlpha := pdfRasterPage{
		width: 2, height: 1, rgb: []byte{1, 2, 3, 4, 5, 6},
		alpha: []byte{255, 128},
		pageObject: 3, contentObject: 4, imageObject: 5, maskObject: 6,
	}
	tests := []struct {
		name       string
		pages      []pdfRasterPage
		objectCount int
		wantErr    bool
	}{
		{name: "opaque image", pages: []pdfRasterPage{validOpaque}, objectCount: 5},
		{name: "image with soft mask", pages: []pdfRasterPage{validAlpha}, objectCount: 6},
		{name: "no pages", objectCount: 2, wantErr: true},
		{name: "non-positive dimensions", pages: []pdfRasterPage{{width: 0, height: 1, pageObject: 3, contentObject: 4, imageObject: 5}}, objectCount: 5, wantErr: true},
		{name: "truncated RGB samples", pages: []pdfRasterPage{{width: 1, height: 1, rgb: []byte{1, 2}, pageObject: 3, contentObject: 4, imageObject: 5}}, objectCount: 5, wantErr: true},
		{name: "truncated alpha samples", pages: []pdfRasterPage{{width: 1, height: 1, rgb: []byte{1, 2, 3}, alpha: []byte{255, 128}, pageObject: 3, contentObject: 4, imageObject: 5, maskObject: 6}}, objectCount: 6, wantErr: true},
		{name: "missing soft mask reference", pages: []pdfRasterPage{{width: 1, height: 1, rgb: []byte{1, 2, 3}, alpha: []byte{128}, pageObject: 3, contentObject: 4, imageObject: 5}}, objectCount: 5, wantErr: true},
		{name: "orphan soft mask reference", pages: []pdfRasterPage{{width: 1, height: 1, rgb: []byte{1, 2, 3}, pageObject: 3, contentObject: 4, imageObject: 5, maskObject: 6}}, objectCount: 6, wantErr: true},
		{name: "aliased indirect objects", pages: []pdfRasterPage{{width: 1, height: 1, rgb: []byte{1, 2, 3}, pageObject: 3, contentObject: 4, imageObject: 4}}, objectCount: 4, wantErr: true},
		{name: "unallocated indirect object", pages: []pdfRasterPage{validOpaque}, objectCount: 6, wantErr: true},
		{name: "untrusted oversized object count", pages: []pdfRasterPage{validOpaque}, objectCount: int(^uint(0) >> 1) - 1, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFRasterPages(test.pages, test.objectCount)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidOptions) {
					t.Fatalf("validatePDFRasterPages error = %v; want ErrInvalidOptions", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validatePDFRasterPages returned unexpected error: %v", err)
			}
		})
	}
}


func BenchmarkBuildRasterPagesPDFMultiPage(b *testing.B) {
	const width, height, pageCount = 256, 256, 4
	for _, test := range []struct {
		name        string
		uniquePage  bool
		opaquePages bool
	}{
		{name: "repeated-pages"},
		{name: "unique-pages", uniquePage: true},
		{name: "opaque-repeated-pages", opaquePages: true},
		{name: "opaque-unique-pages", uniquePage: true, opaquePages: true},
	} {
		b.Run(test.name, func(b *testing.B) {
			surfaces := make([]*raster.Surface, pageCount)
			for pageIndex := range surfaces {
				surface, err := raster.NewSurface(width, height)
				if err != nil {
					b.Fatal(err)
				}
				pixels := surface.RGBA().Pix
				variant := 0
				if test.uniquePage {
					variant = pageIndex
				}
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						offset := y*surface.RGBA().Stride + x*4
						alpha := byte(255)
						if !test.opaquePages && (x+y+variant)%3 == 0 {
							alpha = byte(160 + (x+y+variant)%96)
						}
						pixels[offset] = byte((x*17 + variant*13) % (int(alpha) + 1))
						pixels[offset+1] = byte((y*29 + variant*7) % (int(alpha) + 1))
						pixels[offset+2] = byte((x+y*3 + variant*19) % (int(alpha) + 1))
						pixels[offset+3] = alpha
					}
				}
				surfaces[pageIndex] = surface
			}

			b.ReportAllocs()
			b.SetBytes(int64(pageCount * width * height * 4))
			b.ResetTimer()
			var outputBytes int
			for i := 0; i < b.N; i++ {
				pdf, err := buildRasterPagesPDF(surfaces, 612, 792)
				if err != nil {
					b.Fatal(err)
				}
				if len(pdf) == 0 {
					b.Fatal("buildRasterPagesPDF returned an empty document")
				}
				outputBytes = len(pdf)
			}
			b.ReportMetric(float64(outputBytes), "pdf-bytes/op")
		})
	}
}

func BenchmarkBuildRasterPagesPDFLargeOpaquePages(b *testing.B) {
	const width, height, pageCount = 1024, 1024, 4
	for _, uniquePages := range []bool{false, true} {
		name := "repeated-pages"
		if uniquePages {
			name = "unique-pages"
		}
		b.Run(name, func(b *testing.B) {
			surfaces := make([]*raster.Surface, pageCount)
			for pageIndex := range surfaces {
				surface, err := raster.NewSurface(width, height)
				if err != nil {
					b.Fatal(err)
				}
				pixels := surface.RGBA().Pix
				variant := 0
				if uniquePages {
					variant = pageIndex
				}
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						offset := y*surface.RGBA().Stride + x*4
						pixels[offset] = byte((x*17 + variant*13) % 256)
						pixels[offset+1] = byte((y*29 + variant*7) % 256)
						pixels[offset+2] = byte((x+y*3 + variant*19) % 256)
						pixels[offset+3] = 255
					}
				}
				surfaces[pageIndex] = surface
			}

			b.ReportAllocs()
			b.SetBytes(int64(pageCount * width * height * 4))
			b.ResetTimer()
			var outputBytes int
			for i := 0; i < b.N; i++ {
				pdf, err := buildRasterPagesPDF(surfaces, 612, 792)
				if err != nil {
					b.Fatal(err)
				}
				if len(pdf) == 0 {
					b.Fatal("buildRasterPagesPDF returned an empty document")
				}
				outputBytes = len(pdf)
			}
			b.ReportMetric(float64(outputBytes), "pdf-bytes/op")
		})
	}
}

// BenchmarkBuildRasterPagesPDFLargeTranslucentPages measures the extra
// image/soft-mask serialization work for large pages. Repeated pages exercise
// digest-based resource sharing; unique pages exercise independent resources.
// BenchmarkBuildRasterPagesPDFLargeTranslucentPages measures large image and
// soft-mask serialization with repeated and unique page resources.
var pdfRasterConversionBenchmarkSink byte

func BenchmarkPDFRasterRGBAUnpremultiplication(b *testing.B) {
	const combinations = 256 * 256
	type sample struct{ red, green, blue, alpha byte }
	samples := make([]sample, combinations)
	for alpha := 0; alpha < 256; alpha++ {
		for value := 0; value < 256; value++ {
			index := alpha*256 + value
			samples[index] = sample{red: byte(value), green: byte(255-value), blue: byte((value*37)%256), alpha: byte(alpha)}
		}
	}
	b.Run("direct-integer", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(combinations * 4)
		var sink byte
		b.ResetTimer()
		for iteration := 0; iteration < b.N; iteration++ {
			for _, value := range samples {
				red, green, blue := pdfUnpremultiplyRGBA(value.red, value.green, value.blue, value.alpha)
				sink ^= red ^ green ^ blue
			}
		}
		pdfRasterConversionBenchmarkSink = sink
	})
	b.Run("standard-color-model", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(combinations * 4)
		var sink byte
		b.ResetTimer()
		for iteration := 0; iteration < b.N; iteration++ {
			for _, value := range samples {
				converted := color.NRGBAModel.Convert(color.RGBA{R: value.red, G: value.green, B: value.blue, A: value.alpha}).(color.NRGBA)
				sink ^= converted.R ^ converted.G ^ converted.B
			}
		}
		pdfRasterConversionBenchmarkSink = sink
	})
}

func BenchmarkPDFRasterObjectValidation(b *testing.B) {
	const width, height, pageCount = 512, 512, 4
	surfaces := make([]*raster.Surface, pageCount)
	for pageIndex := range surfaces {
		surface, err := raster.NewSurface(width, height)
		if err != nil {
			b.Fatal(err)
		}
		pixels := surface.RGBA().Pix
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				offset := y*surface.RGBA().Stride + x*4
				alpha := byte(96 + (x*13+y*7+pageIndex*19)%160)
				pixels[offset] = byte((x*17 + pageIndex*13) % (int(alpha) + 1))
				pixels[offset+1] = byte((y*29 + pageIndex*7) % (int(alpha) + 1))
				pixels[offset+2] = byte((x+y*3 + pageIndex*19) % (int(alpha) + 1))
				pixels[offset+3] = alpha
			}
		}
		surfaces[pageIndex] = surface
	}
	pdf, err := buildRasterPagesPDF(surfaces, 612, 792)
	if err != nil {
		b.Fatal(err)
	}
	startXRef := bytes.LastIndex(pdf, []byte("startxref\n"))
	if startXRef < 0 {
		b.Fatal("PDF startxref marker is missing")
	}
	var xrefOffset int
	if _, err := fmt.Sscanf(string(pdf[startXRef+len("startxref\n"):]), "%d", &xrefOffset); err != nil {
		b.Fatalf("parse xref offset: %v", err)
	}
	xrefHeader := bytes.Index(pdf[xrefOffset:], []byte("xref\n0 "))
	if xrefHeader != 0 {
		b.Fatal("PDF xref table is missing at startxref offset")
	}
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[xrefOffset+len("xref\n0 "):]), "%d", &objectCount); err != nil || objectCount < 4 {
		b.Fatalf("parse PDF object count %d: %v", objectCount, err)
	}
	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf, header)
		if offset < 0 {
			b.Fatalf("PDF object %d is missing", number)
		}
		offsets[number] = offset
	}
	b.Run("written-objects", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(pdf)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := validatePDFWrittenObjects(pdf[:xrefOffset], offsets); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("object-references", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(pdf)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := validatePDFObjectReferences(pdf, offsets, xrefOffset); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("cross-reference", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(pdf)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := validatePDFCrossReference(pdf, offsets, xrefOffset); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("written-and-reference", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(pdf)))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := validatePDFWrittenObjects(pdf[:xrefOffset], offsets); err != nil {
				b.Fatal(err)
			}
			if err := validatePDFObjectReferences(pdf, offsets, xrefOffset); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkBuildRasterPagesPDFLargeTranslucentPages(b *testing.B) {
	const width, height, pageCount = 1024, 1024, 4
	for _, uniquePages := range []bool{false, true} {
		name := "repeated-pages"
		if uniquePages {
			name = "unique-pages"
		}
		b.Run(name, func(b *testing.B) {
			surfaces := make([]*raster.Surface, pageCount)
			for pageIndex := range surfaces {
				surface, err := raster.NewSurface(width, height)
				if err != nil {
					b.Fatal(err)
				}
				pixels := surface.RGBA().Pix
				variant := 0
				if uniquePages {
					variant = pageIndex
				}
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						offset := y*surface.RGBA().Stride + x*4
						alpha := byte(96 + (x*13+y*7+variant*19)%160)
						pixels[offset] = byte((x*17 + variant*13) % (int(alpha) + 1))
						pixels[offset+1] = byte((y*29 + variant*7) % (int(alpha) + 1))
						pixels[offset+2] = byte((x+y*3 + variant*19) % (int(alpha) + 1))
						pixels[offset+3] = alpha
					}
				}
				surfaces[pageIndex] = surface
			}

			b.ReportAllocs()
			b.SetBytes(int64(pageCount * width * height * 4))
			b.ResetTimer()
			var outputBytes int
			for i := 0; i < b.N; i++ {
				pdf, err := buildRasterPagesPDF(surfaces, 612, 792)
				if err != nil {
					b.Fatal(err)
				}
				if len(pdf) == 0 {
					b.Fatal("buildRasterPagesPDF returned an empty document")
				}
				outputBytes = len(pdf)
			}
			b.ReportMetric(float64(outputBytes), "pdf-bytes/op")
		})
	}
}

func TestBuildVectorPagesPDFSharesFontImageAndSoftMaskAcrossPages(t *testing.T) {
	cmap := []byte("begincmap\nendcmap")
	makePage := func(fontName, imageName string) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("q\nBT /" + fontName + " 12 Tf <0041> Tj ET\n/" + imageName + " Do\nQ\n"),
			fonts: map[string]pdfFontResource{
				fontName: {BaseFont: "Helvetica", ToUnicode: append([]byte(nil), cmap...)},
			},
			images: []pdfImageResource{{
				Name: imageName, Width: 1, Height: 1,
				RGB: []byte{200, 40, 20}, Alpha: []byte{128},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		}
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		makePage("F1", "Im1"),
		makePage("F2", "Im2"),
	}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF with shared font, image, and soft mask: %v", err)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	resourceObject := func(pageObject int, category, name string) int {
		t.Helper()
		body := objectBody(pageObject)
		prefix := "/" + category + " << /" + name + " "
		start := strings.Index(body, prefix)
		if start < 0 {
			t.Fatalf("page object %d has no %s resource %s: %s", pageObject, category, name, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(prefix):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d %s resource %s reference: %v", pageObject, category, name, err)
		}
		return number
	}
	font1, font2 := resourceObject(3, "Font", "F1"), resourceObject(5, "Font", "F2")
	image1, image2 := resourceObject(3, "XObject", "Im1"), resourceObject(5, "XObject", "Im2")
	if font1 != font2 {
		t.Fatalf("identical page fonts reference objects %d and %d; want one shared font object", font1, font2)
	}
	if image1 != image2 {
		t.Fatalf("identical page images reference objects %d and %d; want one shared image object", image1, image2)
	}
	if got := strings.Count(string(pdf), "/Type /Font"); got != 1 {
		t.Fatalf("font object definitions = %d; want 1", got)
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 2 {
		t.Fatalf("image plus soft-mask XObject definitions = %d; want 2", got)
	}
	if got := strings.Count(string(pdf), "begincmap"); got != 1 {
		t.Fatalf("ToUnicode CMap streams = %d; want 1", got)
	}
	imageBody := objectBody(image1)
	softMaskIndex := strings.Index(imageBody, "/SMask ")
	if softMaskIndex < 0 {
		t.Fatalf("shared image object %d has no soft-mask reference: %s", image1, imageBody)
	}
	var softMask int
	if _, err := fmt.Sscanf(imageBody[softMaskIndex:], "/SMask %d 0 R", &softMask); err != nil || softMask <= 0 {
		t.Fatalf("shared image has invalid soft-mask reference: %v; object: %s", err, imageBody)
	}
	if got := objectBody(softMask); !strings.Contains(got, "/ColorSpace /DeviceGray") {
		t.Fatalf("shared soft mask object %d is not a DeviceGray image: %s", softMask, got)
	}
	if !strings.Contains(objectBody(4), "/F1 ") || !strings.Contains(objectBody(4), "/Im1 Do") ||
		!strings.Contains(objectBody(6), "/F2 ") || !strings.Contains(objectBody(6), "/Im2 Do") {
		t.Fatal("page content streams do not retain their page-local resource names")
	}
}

func TestBuildVectorPagesPDFReusesIdenticalFontResourcesAcrossPages(t *testing.T) {
	cmap := []byte("begincmap\nendcmap")
	// Model a real StandardEncoding-derived vector with one customized glyph.
	// A zero-value array means explicit .notdef entries for every other code,
	// which is a different encoding and must be serialized as such.
	var encoding [256]string
	for code := range encoding {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65] = "Aacute"
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		{fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica", Encoding: encoding, EncodingSet: true, ToUnicode: cmap}}},
		{fonts: map[string]pdfFontResource{"F2": {BaseFont: "Helvetica", Encoding: encoding, EncodingSet: true, ToUnicode: append([]byte(nil), cmap...)}}},
	}, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with repeated font resources: %v", err)
	}
	resourceObject := func(name string) string {
		t.Helper()
		needle := []byte("/" + name + " ")
		index := bytes.Index(pdf, needle)
		if index < 0 {
			t.Fatalf("missing page-local font resource %q in PDF", name)
		}
		fields := strings.Fields(string(pdf[index+len(needle):]))
		if len(fields) < 3 || fields[1] != "0" || fields[2] != "R" {
			t.Fatalf("invalid object reference for %s: %q", name, fields)
		}
		return fields[0]
	}
	first, second := resourceObject("F1"), resourceObject("F2")
	if first != second {
		t.Fatalf("identical fonts use objects %s and %s; want shared font object", first, second)
	}
	if got := strings.Count(string(pdf), "/Type /Font"); got != 1 {
		t.Fatalf("font object definitions = %d; want 1", got)
	}
	if !strings.Contains(string(pdf), "/Differences [ 65 /Aacute ]") {
		t.Fatal("shared font object lost its canonical encoding differences")
	}
	if got := strings.Count(string(pdf), "begincmap"); got != 1 {
		t.Fatalf("ToUnicode CMap streams = %d; want 1", got)
	}
	if got := strings.Count(string(pdf), "/F1 "); got != 1 {
		t.Fatalf("page-local F1 resource entries = %d; want 1", got)
	}
	if got := strings.Count(string(pdf), "/F2 "); got != 1 {
		t.Fatalf("page-local F2 resource entries = %d; want 1", got)
	}
}

func TestBuildVectorPagesPDFBindsSharedFontsToPageLocalTextResources(t *testing.T) {
	cmap := []byte("begincmap\nendcmap")
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 1000 Tf 1 0 0 1 10 20 Tm <0041> Tj ET\n"),
			fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica", ToUnicode: cmap}},
		},
		{
			content: []byte("BT /F2 1000 Tf 1 0 0 1 30 40 Tm <0042> Tj ET\n"),
			fonts: map[string]pdfFontResource{"F2": {BaseFont: "Helvetica", ToUnicode: append([]byte(nil), cmap...)}},
		},
	}
	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF with shared font: %v", err)
	}
	output := string(pdf)
	resourceObject := func(name string) string {
		t.Helper()
		needle := []byte("/" + name + " ")
		index := bytes.Index(pdf, needle)
		if index < 0 {
			t.Fatalf("missing page-local font resource %q", name)
		}
		fields := strings.Fields(output[index+len(needle):])
		if len(fields) < 3 || fields[1] != "0" || fields[2] != "R" {
			t.Fatalf("invalid object reference for %s: %q", name, fields)
		}
		return fields[0]
	}
	if first, second := resourceObject("F1"), resourceObject("F2"); first != second {
		t.Fatalf("page-local font resources point to objects %s and %s; want one shared font", first, second)
	}
	if got := strings.Count(output, "/Type /Font"); got != 1 {
		t.Fatalf("font object definitions = %d; want 1", got)
	}
	if !strings.Contains(output, "/F1 1000 Tf") || !strings.Contains(output, "/F2 1000 Tf") {
		t.Fatal("page text operators did not retain their own font resource names")
	}
	if got := strings.Count(output, "begincmap"); got != 1 {
		t.Fatalf("ToUnicode stream definitions = %d; want 1", got)
	}
}

func TestBuildVectorPagesPDFRejectsInvalidFontSizeOperands(t *testing.T) {
	// This operand must exceed float64's finite range; a 54-digit integer is
	// large but still representable and is not a valid overflow regression.
	overflowingNumber := strings.Repeat("9", 400)
	tests := []struct {
		name    string
		content string
	}{
		{name: "missing font size", content: "BT /F1 Tf ET"},
		{name: "non-numeric font size", content: "BT /F1 large Tf ET"},
		{name: "NaN font size", content: "BT /F1 NaN Tf ET"},
		{name: "infinite font size", content: "BT /F1 Inf Tf ET"},
		{name: "exponent notation is not a PDF number", content: "BT /F1 1e3 Tf ET"},
		{name: "trailing numeric characters", content: "BT /F1 12pt Tf ET"},
		{name: "font size overflows float64 range", content: "BT /F1 " + overflowingNumber + " Tf ET"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildVectorPagesPDF([]pdfVectorPage{{
				content: []byte(test.content),
				fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica"}},
			}}, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with font size operand %q: error = %v, want ErrInvalidOptions", test.content, err)
			}
		})
	}
}

func TestBuildVectorPagesPDFRejectsUnboundTextFontResource(t *testing.T) {
	_, err := buildVectorPagesPDF([]pdfVectorPage{{
		content: []byte("BT /Fmissing 1000 Tf <0041> Tj ET\n"),
		fonts: map[string]pdfFontResource{"F1": {BaseFont: "Helvetica"}},
	}}, 100, 100)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("build PDF with unbound text font: error = %v, want ErrInvalidOptions", err)
	}
}

func TestBuildVectorPagesPDFDoesNotMergeDifferentFontSemantics(t *testing.T) {
	base := pdfFontResource{BaseFont: "Helvetica", ToUnicode: []byte("begincmap\nA\nendcmap")}
	encodingA := base
	encodingA.EncodingSet = true
	encodingA.Encoding[65] = "A.alt"
	encodingB := encodingA
	encodingB.Encoding[65] = "B"
	otherBase := base
	otherBase.BaseFont = "Times-Roman"
	otherCMap := base
	otherCMap.ToUnicode = []byte("begincmap\nB\nendcmap")
	ignoredEncodingA := base
	ignoredEncodingA.Encoding[65] = "A"
	ignoredEncodingB := base
	ignoredEncodingB.Encoding[65] = "B"
	mapOnlyA := base
	mapOnlyA.ToUnicodeMap = map[byte]rune{65: 'A'}
	mapOnlyB := base
	mapOnlyB.ToUnicodeMap = map[byte]rune{65: 'B'}
	staleObjectA := base
	staleObjectA.ToUnicodeObjectNumber = 900
	staleObjectB := base
	staleObjectB.ToUnicodeObjectNumber = 901

	tests := []struct {
		name string
		first, second pdfFontResource
		wantShared bool
	}{
		{name: "different BaseFont", first: base, second: otherBase},
		{name: "different Encoding Differences", first: encodingA, second: encodingB},
		{name: "different ToUnicode bytes", first: base, second: otherCMap},
		{name: "unused encoding array when EncodingSet is false", first: ignoredEncodingA, second: ignoredEncodingB, wantShared: true},
		{name: "unserialized ToUnicode lookup maps", first: mapOnlyA, second: mapOnlyB, wantShared: true},
		{name: "caller object numbers are serialization-local", first: staleObjectA, second: staleObjectB, wantShared: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pdf, err := buildVectorPagesPDF([]pdfVectorPage{
				{fonts: map[string]pdfFontResource{"F1": test.first}},
				{fonts: map[string]pdfFontResource{"F2": test.second}},
			}, 100, 100)
			if err != nil {
				t.Fatalf("build PDF: %v", err)
			}
			resourceObject := func(name string) string {
				t.Helper()
				needle := []byte("/" + name + " ")
				index := bytes.Index(pdf, needle)
				if index < 0 {
					t.Fatalf("missing font resource %q", name)
				}
				fields := strings.Fields(string(pdf[index+len(needle):]))
				if len(fields) < 3 || fields[1] != "0" || fields[2] != "R" {
					t.Fatalf("invalid object reference for %s: %q", name, fields)
				}
				return fields[0]
			}
			shared := resourceObject("F1") == resourceObject("F2")
			if shared != test.wantShared {
				t.Fatalf("font sharing = %v; want %v", shared, test.wantShared)
			}
			wantDefinitions := 2
			if test.wantShared {
				wantDefinitions = 1
			}
			if got := strings.Count(string(pdf), "/Type /Font"); got != wantDefinitions {
				t.Fatalf("font object definitions = %d; want %d", got, wantDefinitions)
			}
			if test.first.EncodingSet && bytes.Contains(pdf, []byte("/Differences [ 65 /A.alt ]")) {
				if !bytes.Contains(pdf, []byte("/Differences [ 65 /A.alt ] >> /ToUnicode")) {
					t.Fatal("first font's /Encoding dictionary was not closed before its sibling /ToUnicode key")
				}
			}
			if test.second.EncodingSet && bytes.Contains(pdf, []byte("/Differences [ 65 /B ]")) {
				if !bytes.Contains(pdf, []byte("/Differences [ 65 /B ] >> /ToUnicode")) {
					t.Fatal("second font's /Encoding dictionary was not closed before its sibling /ToUnicode key")
				}
			}
		})
	}
}


func TestBuildVectorPagesPDFFontAllocationIsDeterministicAcrossMapOrder(t *testing.T) {
	pagesA := []pdfVectorPage{{
		fonts: map[string]pdfFontResource{
			"FZ": {BaseFont: "Times-Roman", ToUnicode: []byte("cmap-z")},
			"FA": {BaseFont: "Helvetica", ToUnicode: []byte("cmap-a")},
			"FM": {BaseFont: "Courier", ToUnicode: []byte("cmap-m")},
		}},
	}
	pagesB := []pdfVectorPage{{
		fonts: map[string]pdfFontResource{
			"FM": {BaseFont: "Courier", ToUnicode: []byte("cmap-m")},
			"FA": {BaseFont: "Helvetica", ToUnicode: []byte("cmap-a")},
			"FZ": {BaseFont: "Times-Roman", ToUnicode: []byte("cmap-z")},
		}},
	}
	first, err := buildVectorPagesPDF(pagesA, 100, 100)
	if err != nil {
		t.Fatalf("build first PDF: %v", err)
	}
	second, err := buildVectorPagesPDF(pagesB, 100, 100)
	if err != nil {
		t.Fatalf("build second PDF: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("PDF output differs when equivalent font maps have different insertion order")
	}
}


func TestBuildVectorPagesPDFReusesIdenticalAlphaStatesAcrossPages(t *testing.T) {
	pages := []pdfVectorPage{
		{content: []byte("/GS128 gs\n0 0 m\n1 1 l\nf\n")},
		{content: []byte("/GS128 gs\n2 2 m\n3 3 l\nf\n")},
		{content: []byte("/GS064 gs\n4 4 m\n5 5 l\nf\n")},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("build PDF with shared alpha states: %v", err)
	}
	output := string(pdf)
	if got := strings.Count(output, "/Type /ExtGState /ca 0.501961 /CA 0.501961"); got != 1 {
		t.Fatalf("opaque alpha=128 graphics-state definitions = %d; want 1", got)
	}
	if got := strings.Count(output, "/Type /ExtGState /ca 0.250980 /CA 0.250980"); got != 1 {
		t.Fatalf("alpha=64 graphics-state definitions = %d; want 1", got)
	}
	if got := strings.Count(output, "/GS128 "); got != 4 {
		t.Fatalf("GS128 references = %d; want 4 (two page resources and two content uses)", got)
	}
	if got := strings.Count(output, "/GS064 "); got != 2 {
		t.Fatalf("GS064 references = %d; want 2 (one page resource and one content use)", got)
	}
}



// TestValidatePDFResourceObjectTypesReportsValidationStage keeps the
// diagnostic wrapper observable: callers must be able to distinguish the
// validator's rejection phase from the outer PDF serialization error.
func TestValidatePDFResourceObjectTypesReportsValidationStage(t *testing.T) {
	err := validatePDFResourceObjectTypes(nil, nil, nil, 0)
	if err == nil {
		t.Fatal("expected invalid PDF object table to be rejected")
	}
	if !strings.Contains(err.Error(), `PDF resource validation stage "initial PDF object table validation"`) {
		t.Fatalf("validation error lacks its stage context: %v", err)
	}
}


func TestRenderVectorBackendsPreserveRectStroke(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
1 0 0 setrgbcolor 2 3 12 9 rectstroke
%%EOF
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG rectstroke: %v", err)
	}
	svg := svgOutput.String()
	if !strings.Contains(svg, "<path ") || !strings.Contains(svg, "stroke=") || !strings.Contains(svg, "#ff0000") {
		t.Fatalf("SVG did not preserve rectstroke path and color: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF rectstroke: %v", err)
	}
	pdf := pdfOutput.String()
	pdfTokens := strings.Fields(pdf)
	hasPDFToken := func(want string) bool {
		for _, token := range pdfTokens {
			if token == want {
				return true
			}
		}
		return false
	}
	hasPDFTokenSequence := func(want ...string) bool {
		for start := 0; start+len(want) <= len(pdfTokens); start++ {
			matched := true
			for offset, token := range want {
				if pdfTokens[start+offset] != token {
					matched = false
					break
				}
			}
			if matched {
				return true
			}
		}
		return false
	}
	if !hasPDFToken("re") && !hasPDFToken("l") {
		t.Fatalf("PDF rectstroke path geometry missing: %s", pdf)
	}
	if !hasPDFTokenSequence("1.000000", "0.000000", "0.000000", "RG") || !hasPDFToken("S") {
		t.Fatalf("PDF did not preserve red rectstroke color and stroke paint: %s", pdf)
	}
}


// TestRenderEPSHiResBoundingBoxOffsetsNegativeOriginAcrossBackends verifies
// that the more precise DSC box controls both output dimensions and the
// translation from a non-zero, negative PostScript page origin.
func TestRenderEPSHiResBoundingBoxOffsetsNegativeOriginAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: -11 -21 90 80\n" +
		"%%HiResBoundingBox: -10.5 -20.25 89.5 79.75\n" +
		"newpath -10.5 -20.25 moveto 89.5 79.75 lineto stroke\n%%EOF\n")
	wantBounds := document.Box{LLX: -10.5, LLY: -20.25, URX: 89.5, URY: 79.75}

	surface, info, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render EPS with negative HiResBoundingBox origin: %v", err)
	}
	if got, ok := info.PageBounds(); !ok || got != wantBounds {
		t.Fatalf("PageBounds() = %+v, %v; want %+v, true", got, ok, wantBounds)
	}
	if got := surface.Bounds().Size(); got != (image.Point{X: 100, Y: 100}) {
		t.Fatalf("raster dimensions = %v; want 100x100 from HiResBoundingBox", got)
	}
	// The diagonal spans the complete page after the lower-left origin is
	// translated to device coordinates. Both opposite corners must be painted.
	for _, point := range []image.Point{{X: 0, Y: 99}, {X: 99, Y: 0}} {
		if got := surface.RGBA().RGBAAt(point.X, point.Y); got.A == 0 {
			t.Errorf("diagonal endpoint pixel at %v is transparent; origin translation lost", point)
		}
	}

	var pngOutput bytes.Buffer
	pngInfo, err := RenderPNG(source, &pngOutput, Options{DPI: 144})
	if err != nil {
		t.Fatalf("RenderPNG EPS at 144 DPI: %v", err)
	}
	if got, ok := pngInfo.PageBounds(); !ok || got != wantBounds {
		t.Fatalf("PNG PageBounds() = %+v, %v; want %+v, true", got, ok, wantBounds)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 200, Y: 200}) {
		t.Fatalf("PNG dimensions = %v; want 200x200 at 144 DPI", got)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 90, nil, Options{}); err != nil {
		t.Fatalf("RenderJPEG EPS: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 100, Y: 100}) {
		t.Fatalf("JPEG dimensions = %v; want 100x100", got)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG EPS: %v", err)
	}
	svg := svgOutput.String()
	if !strings.Contains(svg, `width="100" height="100"`) ||
		!strings.Contains(svg, "<path ") || !strings.Contains(svg, "stroke=") {
		t.Fatalf("SVG does not preserve the HiRes page size and diagonal stroke: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF EPS: %v", err)
	}
	pdf := pdfOutput.String()
	hasStrokeOperator := false
	for _, token := range strings.Fields(pdf) {
		if token == "S" {
			hasStrokeOperator = true
			break
		}
	}
	if !strings.Contains(pdf, "/MediaBox [0 0 100.000000 100.000000]") ||
		!hasStrokeOperator {
		t.Fatalf("PDF does not preserve the HiRes page size and diagonal stroke: %s", pdf)
	}
}


// TestRenderEPSAtEndHiResBoundingBoxAcrossBackends verifies that trailer-resolved
// HiResBoundingBox metadata reaches every public conversion backend.
func TestRenderEPSAtEndHiResBoundingBoxAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: (atend)\n" +
		"%%HiResBoundingBox: (atend)\n" +
		"%%EndComments\n" +
		"newpath -5.5 -3.25 moveto 14.5 -3.25 lineto 14.5 16.75 lineto -5.5 16.75 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"%%Trailer\n" +
		"%%BoundingBox: -6 -4 15 17\n" +
		"%%HiResBoundingBox: -5.5 -3.25 14.5 16.75\n" +
		"%%EOF\n")
	wantBounds := document.Box{LLX: -5.5, LLY: -3.25, URX: 14.5, URY: 16.75}

	surface, info, err := Render(source, Options{})
	if err != nil { t.Fatalf("Render EPS with trailer HiResBoundingBox: %v", err) }
	if got, ok := info.PageBounds(); !ok || got != wantBounds { t.Fatalf("PageBounds() = %+v, %v; want %+v", got, ok, wantBounds) }
	if got := surface.Bounds().Size(); got != image.Pt(20, 20) { t.Fatalf("raster dimensions = %v; want 20x20", got) }
	if got := surface.RGBA().RGBAAt(10, 10); got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 { t.Fatalf("raster center = %+v; want opaque red", got) }

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{DPI: 144}); err != nil { t.Fatalf("RenderPNG: %v", err) }
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	if got := pngImage.Bounds().Size(); got != image.Pt(40, 40) { t.Fatalf("PNG dimensions = %v; want 40x40", got) }

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 90, nil, Options{}); err != nil { t.Fatalf("RenderJPEG: %v", err) }
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil { t.Fatalf("decode JPEG: %v", err) }
	if got := jpegImage.Bounds().Size(); got != image.Pt(20, 20) { t.Fatalf("JPEG dimensions = %v; want 20x20", got) }

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
	svg := svgOutput.String()
	if !strings.Contains(svg, `width="20" height="20"`) || !strings.Contains(svg, `fill="#ff0000"`) { t.Fatalf("SVG did not use trailer HiResBoundingBox or preserve red fill: %s", svg) }

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
	pdf := pdfOutput.String()
	operators, err := pdfContentOperators(pdf)
	if err != nil { t.Fatalf("parse PDF content operators: %v", err) }
	if !strings.Contains(pdf, "/MediaBox [0 0 20.000000 20.000000]") || !containsOperatorSequence(operators, "1.000000", "0.000000", "0.000000", "rg") || !containsString(operators, "f") { t.Fatalf("PDF did not use trailer HiResBoundingBox or preserve red fill: %s", pdf) }
}

// TestRenderRepositoryEPSFixtureAcrossBackends exercises a provenance-tracked
// real EPS file through each currently supported output backend.
func TestRenderRepositoryEPSFixtureAcrossBackends(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/test-simple.eps")
	if err != nil {
		t.Fatalf("read repository EPS fixture: %v", err)
	}

	var pngOutput bytes.Buffer
	pngInfo, err := RenderPNG(source, &pngOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPNG repository EPS fixture: %v", err)
	}
	if pngInfo.Format != document.FormatEPS {
		t.Fatalf("PNG source format = %v; want EPS", pngInfo.Format)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG output: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 100, Y: 100}) {
		t.Fatalf("PNG dimensions = %v; want 100x100 from EPS BoundingBox", got)
	}
	paintedPNG := 0
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			_, _, _, alpha := pngImage.At(x, y).RGBA()
			if alpha != 0 {
				paintedPNG++
			}
		}
	}
	if paintedPNG == 0 {
		t.Fatal("PNG contains no painted pixels for the EPS diagonal stroke")
	}

	var jpegOutput bytes.Buffer
	jpegInfo, err := RenderJPEG(source, &jpegOutput, 85, nil, Options{})
	if err != nil {
		t.Fatalf("RenderJPEG repository EPS fixture: %v", err)
	}
	if jpegInfo.Format != document.FormatEPS {
		t.Fatalf("JPEG source format = %v; want EPS", jpegInfo.Format)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG output: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 100, Y: 100}) {
		t.Fatalf("JPEG dimensions = %v; want 100x100 from EPS BoundingBox", got)
	}
	darkJPEG := 0
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			r, g, b, _ := jpegImage.At(x, y).RGBA()
			if r < 0x8000 && g < 0x8000 && b < 0x8000 {
				darkJPEG++
			}
		}
	}
	if darkJPEG == 0 {
		t.Fatal("JPEG contains no dark pixels for the EPS diagonal stroke")
	}

	var svgOutput bytes.Buffer
	svgInfo, err := RenderSVG(source, &svgOutput, Options{})
	if err != nil {
		t.Fatalf("RenderSVG repository EPS fixture: %v", err)
	}
	svg := svgOutput.String()
	if svgInfo.Format != document.FormatEPS ||
		!strings.Contains(svg, `width="100" height="100"`) ||
		!strings.Contains(svg, "<path ") ||
		!strings.Contains(svg, `stroke="#000000"`) {
		t.Fatalf("SVG output lost the EPS page geometry or black vector stroke: %s", svg)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF repository EPS fixture: %v", err)
	}
	pdf := pdfOutput.String()
	hasStrokeOperator := false
	for _, token := range strings.Fields(pdf) {
		if token == "S" {
			hasStrokeOperator = true
			break
		}
	}
	if pdfInfo.Format != document.FormatEPS ||
		!strings.HasPrefix(pdf, "%PDF-") ||
		!strings.Contains(pdf, "/MediaBox [0 0 100.000000 100.000000]") ||
		!hasStrokeOperator {
		t.Fatalf("PDF output lost the EPS page geometry or vector stroke operator: %s", pdf)
	}
}

func TestRenderRepositoryEPSFixtureAtHighResolution(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/test-simple.eps")
	if err != nil {
		t.Fatalf("read repository EPS fixture: %v", err)
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{DPI: 144}); err != nil {
		t.Fatalf("RenderPNG EPS fixture at 144 DPI: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 144-DPI EPS PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 200, Y: 200}) {
		t.Fatalf("144-DPI PNG dimensions = %v; want 200x200", got)
	}
	pngStroke := color.RGBAModel.Convert(pngImage.At(100, 99)).(color.RGBA)
	if pngStroke.A == 0 || pngStroke.R > 32 || pngStroke.G > 32 || pngStroke.B > 32 {
		t.Fatalf("144-DPI PNG diagonal sample = %+v; want opaque black stroke", pngStroke)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 85, nil, Options{DPI: 144}); err != nil {
		t.Fatalf("RenderJPEG EPS fixture at 144 DPI: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 144-DPI EPS JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 200, Y: 200}) {
		t.Fatalf("144-DPI JPEG dimensions = %v; want 200x200", got)
	}
	jpegStroke := color.RGBAModel.Convert(jpegImage.At(100, 99)).(color.RGBA)
	if jpegStroke.R > 160 || jpegStroke.G > 160 || jpegStroke.B > 160 {
		t.Fatalf("144-DPI JPEG diagonal sample = %+v; want dark stroke", jpegStroke)
	}
}


 // TestRenderRepositoryEPSFixturePreservesAspectRatioForSingleDimension checks
 // that a non-square EPS retains its page aspect ratio when only one output
 // dimension is supplied, including translation from a non-zero page origin.
func TestRenderRepositoryEPSFixturePreservesAspectRatioForSingleDimension(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/test-simple.eps")
	if err != nil {
		t.Fatalf("read repository EPS fixture: %v", err)
	}

	eps := strings.Replace(string(source),
		"%%BoundingBox: 0 0 100 100",
		"%%BoundingBox: 10 20 110 70", 1)
	eps = strings.Replace(eps,
		"0 0 moveto\n100 100 lineto",
		"10 20 moveto\n110 70 lineto", 1)
	if eps == string(source) || !strings.Contains(eps, "10 20 moveto\n110 70 lineto") {
		t.Fatal("failed to construct non-square EPS variant from repository fixture")
	}

	tests := []struct {
		name       string
		options    Options
		wantWidth  int
		wantHeight int
	}{
		{name: "width only", options: Options{Width: 200}, wantWidth: 200, wantHeight: 100},
		{name: "height only", options: Options{Height: 80}, wantWidth: 160, wantHeight: 80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPNG([]byte(eps), &output, tt.options)
			if err != nil {
				t.Fatalf("RenderPNG with %s: %v", tt.name, err)
			}
			bounds, ok := info.PageBounds()
			if !ok || bounds != (document.Box{LLX: 10, LLY: 20, URX: 110, URY: 70}) {
				t.Fatalf("EPS page bounds = %+v, present=%v; want non-zero-origin 100x50 bounds", bounds, ok)
			}
			decoded, err := png.Decode(bytes.NewReader(output.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG with %s: %v", tt.name, err)
			}
			if got := decoded.Bounds().Size(); got != (image.Point{X: tt.wantWidth, Y: tt.wantHeight}) {
				t.Fatalf("PNG dimensions with %s = %v; want %dx%d", tt.name, got, tt.wantWidth, tt.wantHeight)
			}
			// The diagonal crosses the geometric center, which can fall on a
			// pixel boundary after non-uniform scaling. Inspect the immediate
			// neighborhood so this regression checks rendered geometry rather
			// than depending on one particular pixel-center convention.
			centerX, centerY := tt.wantWidth/2, tt.wantHeight/2
			foundStroke := false
			for y := centerY - 1; y <= centerY+1 && !foundStroke; y++ {
				for x := centerX - 1; x <= centerX+1; x++ {
					stroke := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
					if stroke.A != 0 && stroke.R <= 32 && stroke.G <= 32 && stroke.B <= 32 {
						foundStroke = true
						break
					}
				}
			}
			if !foundStroke {
				t.Fatalf("no opaque black diagonal stroke near center with %s", tt.name)
			}
		})
	}
}


// TestRenderRepositoryEPSFixturePreservesVectorPageGeometry verifies that SVG
// and PDF use page-local coordinates for an EPS with a non-zero origin.
func TestRenderRepositoryEPSFixturePreservesVectorPageGeometry(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/test-simple.eps")
	if err != nil {
		t.Fatalf("read repository EPS fixture: %v", err)
	}
	eps := strings.Replace(string(source),
		"%%BoundingBox: 0 0 100 100",
		"%%BoundingBox: 10 20 110 70", 1)
	eps = strings.Replace(eps,
		"0 0 moveto\n100 100 lineto",
		"10 20 moveto\n110 70 lineto", 1)
	if eps == string(source) || !strings.Contains(eps, "10 20 moveto\n110 70 lineto") {
		t.Fatal("failed to construct non-square EPS variant from repository fixture")
	}

	wantBounds := document.Box{LLX: 10, LLY: 20, URX: 110, URY: 70}
	var svgOutput bytes.Buffer
	info, err := RenderSVG([]byte(eps), &svgOutput, Options{})
	if err != nil {
		t.Fatalf("RenderSVG non-zero-origin EPS: %v", err)
	}
	if bounds, ok := info.PageBounds(); !ok || bounds != wantBounds {
		t.Fatalf("SVG page bounds = %+v, present=%v; want %+v", bounds, ok, wantBounds)
	}
	svg := svgOutput.String()
	if !strings.Contains(svg, "viewBox=\"0 0 100 50\"") ||
		!strings.Contains(svg, "d=\"M 10.000000000 20.000000000 L 110.000000000 70.000000000\"") ||
		!strings.Contains(svg, "transform=\"matrix(1.000000000 0.000000000 0.000000000 -1.000000000 -10.000000000 70.000000000)\"") ||
		!strings.Contains(svg, "stroke=\"#000000\"") {
		t.Fatalf("SVG does not preserve normalized non-square EPS geometry: %s", svg)
	}

	var pdfOutput bytes.Buffer
	info, err = RenderPDF([]byte(eps), &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF non-zero-origin EPS: %v", err)
	}
	if bounds, ok := info.PageBounds(); !ok || bounds != wantBounds {
		t.Fatalf("PDF page bounds = %+v, present=%v; want %+v", bounds, ok, wantBounds)
	}
	pdf := pdfOutput.String()
	for _, token := range []string{
		"/MediaBox [0 0 100.000000 50.000000]",
		"1.000000 0 0 -1.000000 -10.000000 70.000000 cm",
		"10.000000 20.000000 m",
		"110.000000 70.000000 l",
		"\nS\n",
	} {
		if !strings.Contains(pdf, token) {
			t.Errorf("PDF does not contain expected page-local vector token %q", token)
		}
	}
}

func TestRenderPublicDomainDoreTreeAcrossBackends(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/doretree.ps")
	if err != nil {
		t.Fatalf("read public-domain Dore tree fixture: %v", err)
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG Dore tree fixture: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode Dore tree PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 612, Y: 612}) {
		t.Fatalf("Dore tree PNG dimensions = %v; want 612x612", got)
	}
	// The fixture paints an opaque full-page background, so alpha coverage
	// alone cannot prove that its tree geometry rendered. Sample the raster and
	// require both substantial color variation and pixels outside its dominant
	// background color; this catches a blank-background-only regression.
	colorFrequency := make(map[[3]uint8]int)
	sampledPixels := 0
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y += 4 {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x += 4 {
			r, g, b, _ := pngImage.At(x, y).RGBA()
			key := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
			colorFrequency[key]++
			sampledPixels++
		}
	}
	backgroundSamples := 0
	for _, frequency := range colorFrequency {
		if frequency > backgroundSamples {
			backgroundSamples = frequency
		}
	}
	if len(colorFrequency) < 8 {
		t.Fatalf("Dore tree PNG contains only %d sampled colors; want at least 8", len(colorFrequency))
	}
	if paintedSamples := sampledPixels - backgroundSamples; paintedSamples < 100 {
		t.Fatalf("Dore tree PNG has only %d samples outside its dominant background color; want at least 100", paintedSamples)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 85, nil, Options{}); err != nil {
		t.Fatalf("RenderJPEG Dore tree fixture: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode Dore tree JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 612, Y: 612}) {
		t.Fatalf("Dore tree JPEG dimensions = %v; want 612x612", got)
	}
	// JPEG is lossy, so compare sampled color diversity and dominant-color
	// coverage rather than expecting exact source RGB values. This ensures the
	// complex tree geometry survives JPEG encoding instead of only producing a
	// correctly sized image.
	jpegColorFrequency := make(map[[3]uint8]int)
	jpegSampledPixels := 0
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y += 4 {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x += 4 {
			r, g, b, _ := jpegImage.At(x, y).RGBA()
			key := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
			jpegColorFrequency[key]++
			jpegSampledPixels++
		}
	}
	jpegBackgroundSamples := 0
	for _, frequency := range jpegColorFrequency {
		if frequency > jpegBackgroundSamples {
			jpegBackgroundSamples = frequency
		}
	}
	if len(jpegColorFrequency) < 8 {
		t.Fatalf("Dore tree JPEG contains only %d sampled colors; want at least 8", len(jpegColorFrequency))
	}
	if paintedSamples := jpegSampledPixels - jpegBackgroundSamples; paintedSamples < 100 {
		t.Fatalf("Dore tree JPEG has only %d samples outside its dominant background color; want at least 100", paintedSamples)
	}
	// Both raster backends consume the same rendered page. Compare their
	// decoded samples with a generous per-channel error budget so JPEG's
	// quantization is tolerated while large paint/order or page-content
	// differences between the encoders are caught.
	var totalChannelError uint64
	largeDifferenceSamples := 0
	comparedSamples := 0
	for y := 0; y < 612; y += 4 {
		for x := 0; x < 612; x += 4 {
			pr, pg, pb, _ := pngImage.At(x, y).RGBA()
			jr, jg, jb, _ := jpegImage.At(x, y).RGBA()
			var sampleChannelError uint64
			for _, pair := range [][2]uint32{{pr >> 8, jr >> 8}, {pg >> 8, jg >> 8}, {pb >> 8, jb >> 8}} {
				a, b := int64(pair[0]), int64(pair[1])
				if a > b {
					difference := uint64(a - b)
					totalChannelError += difference
					sampleChannelError += difference
				} else {
					difference := uint64(b - a)
					totalChannelError += difference
					sampleChannelError += difference
				}
			}
			// A global mean can hide a localized backend mismatch. Count
			// conspicuously different samples separately from JPEG edge noise.
			if sampleChannelError > 3*64 {
				largeDifferenceSamples++
			}
			comparedSamples++
		}
	}
	meanChannelError := float64(totalChannelError) / float64(comparedSamples*3)
	if meanChannelError > 20 {
		t.Fatalf("Dore tree PNG/JPEG sampled mean channel error = %.2f; want <= 20", meanChannelError)
	}
	if largeDifferenceSamples > comparedSamples/20 {
		t.Fatalf("Dore tree PNG/JPEG has %d/%d samples with mean channel error > 64; want at most 5%%", largeDifferenceSamples, comparedSamples)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG Dore tree fixture: %v", err)
	}
	svg := svgOutput.String()
	hasSVGRoot := strings.Contains(svg, "<svg ")
	hasVectorPath := strings.Contains(svg, "<path ")
	if !hasSVGRoot || !hasVectorPath {
		t.Fatalf("Dore tree SVG is missing vector geometry (root=%t path=%t)", hasSVGRoot, hasVectorPath)
	}
	if pathCount := strings.Count(svg, "<path "); pathCount < 100 {
		t.Fatalf("Dore tree SVG contains %d vector paths; want at least 100", pathCount)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF Dore tree fixture: %v", err)
	}
	pdf := pdfOutput.String()
	if !strings.HasPrefix(pdf, "%PDF-") || !strings.Contains(pdf, "/Type /Page ") ||
		!strings.Contains(pdf, " f") {
		t.Fatalf("Dore tree PDF is missing a page or vector fill content")
	}
	// PDF stores the page content stream uncompressed; many PostScript
	// subpaths can correctly be painted by a single PDF fill operator. Count
	// actual path-construction operators instead of assuming one fill per path.
	fillCount := strings.Count(pdf, "\nf\n") + strings.Count(pdf, "\nf*\n") +
		strings.Count(pdf, "\nB\n") + strings.Count(pdf, "\nB*\n")
	if fillCount == 0 {
		t.Fatalf("Dore tree PDF contains no vector fill operation")
	}
	pathSegmentCount := strings.Count(pdf, " m\n") +
		strings.Count(pdf, " l\n") + strings.Count(pdf, " c\n")
	if pathSegmentCount < 100 {
		t.Fatalf("Dore tree PDF contains %d vector path construction operators; want at least 100", pathSegmentCount)
	}
}


// TestRenderMultiPagePSAcrossBackends verifies that showpage-delivered pages
// remain isolated and consistently ordered in every output format.
func TestRenderMultiPagePSAcrossBackends(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/multipage.ps")
	if err != nil {
		t.Fatalf("read multi-page PostScript fixture: %v", err)
	}

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if pngInfo.Pages != 2 || len(pngPages) != 2 {
		t.Fatalf("PNG page count = info:%d outputs:%d; want 2", pngInfo.Pages, len(pngPages))
	}
	decodePNG := func(data []byte) image.Image {
		t.Helper()
		decoded, decodeErr := png.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			t.Fatalf("decode PNG page: %v", decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 40, Y: 30}) {
			t.Fatalf("PNG page size = %v; want 40x30", got)
		}
		return decoded
	}
	firstPNG, secondPNG := decodePNG(pngPages[0]), decodePNG(pngPages[1])
	firstRed := color.RGBAModel.Convert(firstPNG.At(8, 20)).(color.RGBA)
	secondBlue := color.RGBAModel.Convert(secondPNG.At(30, 14)).(color.RGBA)
	if firstRed.R < 240 || firstRed.G > 10 || firstRed.B > 10 || firstRed.A < 240 {
		t.Fatalf("first PNG page sample = %+v; want opaque red", firstRed)
	}
	if secondBlue.B < 240 || secondBlue.R > 10 || secondBlue.G > 10 || secondBlue.A < 240 {
		t.Fatalf("second PNG page sample = %+v; want opaque blue", secondBlue)
	}
	if got := color.RGBAModel.Convert(firstPNG.At(30, 14)).(color.RGBA); got.A != 0 {
		t.Fatalf("second-page region leaked into first PNG page: %+v", got)
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 90, nil, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if jpegInfo.Pages != 2 || len(jpegPages) != 2 {
		t.Fatalf("JPEG page count = info:%d outputs:%d; want 2", jpegInfo.Pages, len(jpegPages))
	}
	decodeJPEG := func(data []byte) image.Image {
		t.Helper()
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page: %v", decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 40, Y: 30}) {
			t.Fatalf("JPEG page size = %v; want 40x30", got)
		}
		return decoded
	}
	firstJPEG, secondJPEG := decodeJPEG(jpegPages[0]), decodeJPEG(jpegPages[1])
	jpegRed := color.RGBAModel.Convert(firstJPEG.At(8, 20)).(color.RGBA)
	jpegBlue := color.RGBAModel.Convert(secondJPEG.At(30, 14)).(color.RGBA)
	if jpegRed.R <= jpegRed.G || jpegRed.R <= jpegRed.B {
		t.Fatalf("first JPEG page sample = %+v; want red-dominant", jpegRed)
	}
	if jpegBlue.B <= jpegBlue.R || jpegBlue.B <= jpegBlue.G {
		t.Fatalf("second JPEG page sample = %+v; want blue-dominant", jpegBlue)
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG page count = info:%d outputs:%d; want 2", svgInfo.Pages, len(svgPages))
	}
	firstSVG, secondSVG := string(svgPages[0]), string(svgPages[1])
	if !strings.Contains(firstSVG, "width=\"40\"") || !strings.Contains(firstSVG, "height=\"30\"") ||
		!strings.Contains(firstSVG, "fill=\"#ff0000\"") || strings.Contains(firstSVG, "#0000ff") {
		t.Fatalf("first SVG page has incorrect geometry or paint isolation: %s", firstSVG)
	}
	if !strings.Contains(secondSVG, "width=\"40\"") || !strings.Contains(secondSVG, "height=\"30\"") ||
		!strings.Contains(secondSVG, "fill=\"#0000ff\"") || strings.Contains(secondSVG, "#ff0000") {
		t.Fatalf("second SVG page has incorrect geometry or paint isolation: %s", secondSVG)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if pdfInfo.Pages != 2 || strings.Count(pdf, "/Type /Page ") != 2 || !strings.Contains(pdf, "/Count 2") {
		t.Fatalf("PDF page tree does not contain exactly two pages (info=%d): %s", pdfInfo.Pages, pdf)
	}
	// Validate each page's own content stream, not merely the aggregate
	// number of color operators in the complete PDF. This catches a broken
	// page-to-content reference or paint leaking between page streams.
	pdfObjectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdfOutput.Bytes(), header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdfOutput.Bytes()[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdfOutput.Bytes()[start : start+end])
	}
	pageContent := func(pageObject int) string {
		t.Helper()
		body := pdfObjectBody(pageObject)
		if !strings.Contains(body, "/Type /Page ") {
			t.Fatalf("PDF object %d is not a page: %s", pageObject, body)
		}
		contentIndex := strings.Index(body, "/Contents ")
		if contentIndex < 0 {
			t.Fatalf("PDF page object %d has no content reference: %s", pageObject, body)
		}
		var contentObject int
		if _, scanErr := fmt.Sscanf(body[contentIndex:], "/Contents %d 0 R", &contentObject); scanErr != nil {
			t.Fatalf("parse PDF page %d content reference: %v", pageObject, scanErr)
		}
		stream := pdfObjectBody(contentObject)
		streamIndex := strings.Index(stream, "\nstream\n")
		if streamIndex < 0 {
			t.Fatalf("PDF content object %d has no stream", contentObject)
		}
		stream = stream[streamIndex+len("\nstream\n"):]
		if end := strings.Index(stream, "\nendstream"); end >= 0 {
			stream = stream[:end]
		} else {
			t.Fatalf("PDF content object %d has no endstream", contentObject)
		}
		return stream
	}
	firstPageContent := pageContent(3)
	secondPageContent := pageContent(5)
	redPDFColor := "1.000000 0.000000 0.000000 rg"
	bluePDFColor := "0.000000 0.000000 1.000000 rg"
	if !strings.Contains(firstPageContent, redPDFColor) || strings.Contains(firstPageContent, bluePDFColor) {
		t.Fatalf("first PDF page content does not isolate red paint: %s", firstPageContent)
	}
	if !strings.Contains(secondPageContent, bluePDFColor) || strings.Contains(secondPageContent, redPDFColor) {
		t.Fatalf("second PDF page content does not isolate blue paint: %s", secondPageContent)
	}
}



func TestRenderPDFPagesUsePageLocalBoundingBoxes(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 130 100\n" +
		"%%EndComments\n" +
		"%%Page: 1 1\n" +
		"%%PageBoundingBox: 10 20 40 60\n" +
		"newpath 10 20 moveto 40 20 lineto stroke\n" +
		"showpage\n" +
		"%%Page: 2 2\n" +
		"%%PageBoundingBox: 50 10 130 30\n" +
		"newpath 50 10 moveto 130 10 lineto stroke\n" +
		"showpage\n" +
		"%%EOF\n")
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.String()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(output.Bytes(), header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(output.Bytes()[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(output.Bytes()[start : start+end])
	}
	firstPage, secondPage := objectBody(3), objectBody(5)
	if !strings.Contains(firstPage, "/MediaBox [0 0 30.000000 40.000000]") {
		t.Errorf("first page MediaBox does not use its local bounds: %s", firstPage)
	}
	if !strings.Contains(secondPage, "/MediaBox [0 0 80.000000 20.000000]") {
		t.Errorf("second page MediaBox does not use its local bounds: %s", secondPage)
	}
	contentForPage := func(page string) string {
		t.Helper()
		at := strings.Index(page, "/Contents ")
		if at < 0 {
			t.Fatal("page has no content reference")
		}
		var number int
		if _, scanErr := fmt.Sscanf(page[at:], "/Contents %d 0 R", &number); scanErr != nil {
			t.Fatalf("parse page content reference: %v", scanErr)
		}
		stream := objectBody(number)
		at = strings.Index(stream, "\nstream\n")
		if at < 0 {
			t.Fatalf("content object %d has no stream", number)
		}
		stream = stream[at+len("\nstream\n"):]
		if end := strings.Index(stream, "\nendstream"); end >= 0 {
			stream = stream[:end]
		}
		return stream
	}
	firstContent, secondContent := contentForPage(firstPage), contentForPage(secondPage)
	if !strings.Contains(firstContent, "-10.000000 80.000000 cm") ||
		!strings.Contains(firstContent, "10.000000 20.000000 m") {
		t.Errorf("first page content did not retain document-space path under the page-local transform: %s", firstContent)
	}
	if !strings.Contains(secondContent, "-50.000000 90.000000 cm") ||
		!strings.Contains(secondContent, "50.000000 10.000000 m") {
		t.Errorf("second page content did not retain document-space path under the page-local transform: %s", secondContent)
	}
	if !strings.Contains(pdf, "/Count 2") {
		t.Fatal("PDF page tree does not report two pages")
	}
}

func TestRenderResolvesSaveAndRestoreFromSystemDictionary(t *testing.T) {
	// Match the Dore Tree fixture's dictionary lifetime: define the save token
	// in systemdict, discard temporary dictionary scopes, then resolve it.
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
systemdict begin /doretreesave save def end
1 0 0 setrgbcolor
newpath 2 2 moveto 18 2 lineto 18 18 lineto 2 18 lineto closepath fill
clear cleardictstack
doretreesave type pop
doretreesave restore
%%EOF
`)
	var output bytes.Buffer
	if _, err := RenderPNG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPNG with systemdict save/restore after cleardictstack: %v", err)
	}
	if output.Len() == 0 {
		t.Fatal("RenderPNG with save/restore produced no output")
	}
	if _, err := png.Decode(bytes.NewReader(output.Bytes())); err != nil {
		t.Fatalf("decode save/restore PNG: %v", err)
	}
}


// TestRenderFinalUndeliveredPageAcrossBackends verifies that a final page
// containing paint operations is delivered even when it has no showpage.
func TestRenderFinalUndeliveredPageAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n%%Pages: 2\n%%BoundingBox: 0 0 40 30\n%%EndComments\n" +
		"1 0 0 setrgbcolor\n" +
		"newpath 4 4 moveto 16 4 lineto 16 16 lineto 4 16 lineto closepath fill\n" +
		"showpage\n" +
		"0 0 1 setrgbcolor\n" +
		"newpath 22 8 moveto 36 8 lineto 36 24 lineto 22 24 lineto closepath fill\n" +
		"%%EOF\n")

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if pngInfo.Pages != 2 || len(pngPages) != 2 {
		t.Fatalf("PNG page count = info:%d outputs:%d; want 2", pngInfo.Pages, len(pngPages))
	}
	firstPNG, err := png.Decode(bytes.NewReader(pngPages[0]))
	if err != nil {
		t.Fatalf("decode first PNG page: %v", err)
	}
	secondPNG, err := png.Decode(bytes.NewReader(pngPages[1]))
	if err != nil {
		t.Fatalf("decode final PNG page: %v", err)
	}
	if got := color.RGBAModel.Convert(firstPNG.At(8, 20)).(color.RGBA); got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
		t.Fatalf("first PNG page sample = %+v; want opaque red", got)
	}
	if got := color.RGBAModel.Convert(firstPNG.At(30, 14)).(color.RGBA); got.A != 0 {
		t.Fatalf("final-page paint leaked into first PNG page: %+v", got)
	}
	if got := color.RGBAModel.Convert(secondPNG.At(30, 14)).(color.RGBA); got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
		t.Fatalf("final PNG page sample = %+v; want opaque blue", got)
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 90, nil, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if jpegInfo.Pages != 2 || len(jpegPages) != 2 {
		t.Fatalf("JPEG page count = info:%d outputs:%d; want 2", jpegInfo.Pages, len(jpegPages))
	}
	firstJPEG, err := jpeg.Decode(bytes.NewReader(jpegPages[0]))
	if err != nil {
		t.Fatalf("decode first JPEG page: %v", err)
	}
	finalJPEG, err := jpeg.Decode(bytes.NewReader(jpegPages[1]))
	if err != nil {
		t.Fatalf("decode final JPEG page: %v", err)
	}
	if got := color.RGBAModel.Convert(firstJPEG.At(8, 20)).(color.RGBA); got.R <= got.G || got.R <= got.B {
		t.Fatalf("first JPEG page sample = %+v; want red-dominant", got)
	}
	if got := color.RGBAModel.Convert(finalJPEG.At(30, 14)).(color.RGBA); got.B <= got.R || got.B <= got.G {
		t.Fatalf("final JPEG page sample = %+v; want blue-dominant", got)
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG page count = info:%d outputs:%d; want 2", svgInfo.Pages, len(svgPages))
	}
	firstSVG, finalSVG := string(svgPages[0]), string(svgPages[1])
	if !strings.Contains(firstSVG, "fill=\"#ff0000\"") || strings.Contains(firstSVG, "#0000ff") {
		t.Fatalf("first SVG page has incorrect paint isolation: %s", firstSVG)
	}
	if !strings.Contains(finalSVG, "fill=\"#0000ff\"") || strings.Contains(finalSVG, "#ff0000") {
		t.Fatalf("final SVG page has incorrect paint isolation: %s", finalSVG)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if pdfInfo.Pages != 2 || strings.Count(pdf, "/Type /Page ") != 2 || !strings.Contains(pdf, "/Count 2") {
		t.Fatalf("PDF page tree does not contain exactly two pages (info=%d): %s", pdfInfo.Pages, pdf)
	}
	if strings.Count(pdf, " rg") < 2 {
		t.Fatalf("PDF does not preserve both delivered and final-page colors: %s", pdf)
	}
}


// TestBuildVectorPagesPDFKeepsDifferentSoftMasksSeparate verifies that
// image deduplication includes alpha samples, not only dimensions and color.
func TestBuildVectorPagesPDFKeepsDifferentSoftMasksSeparate(t *testing.T) {
	makePage := func(imageName string, alpha byte) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("q\n/" + imageName + " Do\nQ\n"),
			images: []pdfImageResource{{
				Name: imageName, Width: 1, Height: 1,
				RGB: []byte{200, 40, 20}, Alpha: []byte{alpha},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		}
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		makePage("Im1", 64),
		makePage("Im2", 192),
	}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF with distinct image alpha samples: %v", err)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	imageReference := func(pageObject int, name string) int {
		t.Helper()
		body := objectBody(pageObject)
		prefix := "/XObject << /" + name + " "
		start := strings.Index(body, prefix)
		if start < 0 {
			t.Fatalf("page object %d has no image resource %s: %s", pageObject, name, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(prefix):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d image resource %s: %v", pageObject, name, err)
		}
		return number
	}
	image1, image2 := imageReference(3, "Im1"), imageReference(5, "Im2")
	if image1 == image2 {
		t.Fatalf("images with different alpha samples share object %d", image1)
	}
	softMaskReference := func(imageObject int) int {
		t.Helper()
		body := objectBody(imageObject)
		start := strings.Index(body, "/SMask ")
		if start < 0 {
			t.Fatalf("image object %d has no soft-mask reference: %s", imageObject, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start:], "/SMask %d 0 R", &number); err != nil || number <= 0 {
			t.Fatalf("parse image object %d soft-mask reference: %v", imageObject, err)
		}
		return number
	}
	mask1, mask2 := softMaskReference(image1), softMaskReference(image2)
	if mask1 == mask2 {
		t.Fatalf("images with different alpha samples share soft-mask object %d", mask1)
	}
	for _, mask := range []int{mask1, mask2} {
		if body := objectBody(mask); !strings.Contains(body, "/ColorSpace /DeviceGray") {
			t.Fatalf("soft-mask object %d is not DeviceGray: %s", mask, body)
		}
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 4 {
		t.Fatalf("image and soft-mask object definitions = %d; want 4", got)
	}
}


// TestRenderMultiPageBackendsIncludePageBoundsOutsideDocumentBox verifies
// that page-local DSC boxes outside the document BoundingBox are not clipped
// before raster, SVG, or PDF page serialization.
func TestRenderMultiPageBackendsIncludePageBoundsOutsideDocumentBox(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 20 20\n" +
		"%%EndComments\n" +
		"%%Page: negative 1\n" +
		"%%PageHiResBoundingBox: -20.5 -10.25 -0.5 9.75\n" +
		"newpath -20.5 -10.25 moveto -0.5 -10.25 lineto -0.5 9.75 lineto -20.5 9.75 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"showpage\n" +
		"%%Page: positive 2\n" +
		"%%PageHiResBoundingBox: 30.25 30.5 50.25 50.5\n" +
		"newpath 30.25 30.5 moveto 50.25 30.5 lineto 50.25 50.5 lineto 30.25 50.5 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	wantSize := image.Point{X: 20, Y: 20}
	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages: %v", err)
	}
	if info.Pages != 2 || len(pages) != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	for index, want := range []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
		if got := pages[index].Bounds().Size(); got != wantSize {
			t.Errorf("raster page %d size = %v; want %v", index+1, got, wantSize)
		}
		if got := pages[index].RGBA().RGBAAt(10, 10); got != want {
			t.Errorf("raster page %d center = %+v; want %+v", index+1, got, want)
		}
	}

	// Fractional page origins add pixels to the shared outward-rounded crop.
	// The public raster contract must nevertheless return each page's exact
	// requested dimensions at both higher DPI and explicit output sizing.
	for _, testCase := range []struct {
		name    string
		options Options
		want    image.Point
	}{
		{name: "higher DPI", options: Options{DPI: 144}, want: image.Pt(40, 40)},
		{name: "explicit dimensions", options: Options{Width: 40, Height: 40}, want: image.Pt(40, 40)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			gotPages, gotInfo, renderErr := RenderPages(source, testCase.options)
			if renderErr != nil {
				t.Fatalf("RenderPages: %v", renderErr)
			}
			if gotInfo.Pages != 2 || len(gotPages) != 2 {
				t.Fatalf("pages = %d, info.Pages = %d; want 2", len(gotPages), gotInfo.Pages)
			}
			for index, page := range gotPages {
				if got := page.Bounds().Size(); got != testCase.want {
					t.Errorf("raster page %d size = %v; want %v", index+1, got, testCase.want)
				}
			}
		})
	}

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if pngInfo.Pages != 2 || len(pngPages) != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != wantSize {
			t.Errorf("PNG page %d size = %v; want %v", index+1, got, wantSize)
		}
		got := color.RGBAModel.Convert(decoded.At(10, 10)).(color.RGBA)
		if index == 0 && (got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240) {
			t.Errorf("negative-origin PNG page center = %+v; want red", got)
		}
		if index == 1 && (got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240) {
			t.Errorf("positive-origin PNG page center = %+v; want blue", got)
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	firstSVG, secondSVG := string(svgPages[0]), string(svgPages[1])
	for index, output := range []string{firstSVG, secondSVG} {
		if !strings.Contains(output, "width=\"20\" height=\"20\" viewBox=\"0 0 20 20\"") {
			t.Errorf("SVG page %d has incorrect local viewport: %s", index+1, output)
		}
	}
	if !strings.Contains(firstSVG, "M 0.000000000 60.750000000") ||
		!strings.Contains(firstSVG, "fill=\"#ff0000\"") ||
		strings.Contains(firstSVG, "#0000ff") {
		t.Errorf("negative-origin SVG page lost its local geometry or paint: %s", firstSVG)
	}
	if !strings.Contains(secondSVG, "M 50.750000000 20.000000000") ||
		!strings.Contains(secondSVG, "fill=\"#0000ff\"") ||
		strings.Contains(secondSVG, "#ff0000") {
		t.Errorf("positive-origin SVG page lost its local geometry or paint: %s", secondSVG)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdf := pdfOutput.String()
	if pdfInfo.Pages != 2 || strings.Count(pdf, "/Type /Page ") != 2 {
		t.Fatalf("PDF page count = %d; want two page objects: %s", pdfInfo.Pages, pdf)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdfOutput.Bytes(), header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdfOutput.Bytes()[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdfOutput.Bytes()[start : start+end])
	}
	pageContent := func(pageNumber int) string {
		t.Helper()
		page := objectBody(pageNumber)
		if !strings.Contains(page, "/MediaBox [0 0 20.000000 20.000000]") {
			t.Fatalf("PDF page %d MediaBox does not use its fractional page-local box: %s", pageNumber, page)
		}
		at := strings.Index(page, "/Contents ")
		if at < 0 {
			t.Fatalf("PDF page %d has no content reference: %s", pageNumber, page)
		}
		var contentNumber int
		if _, scanErr := fmt.Sscanf(page[at:], "/Contents %d 0 R", &contentNumber); scanErr != nil {
			t.Fatalf("parse PDF page %d content reference: %v", pageNumber, scanErr)
		}
		stream := objectBody(contentNumber)
		at = strings.Index(stream, "\nstream\n")
		if at < 0 {
			t.Fatalf("PDF content object %d has no stream", contentNumber)
		}
		stream = stream[at+len("\nstream\n"):]
		if end := strings.Index(stream, "\nendstream"); end >= 0 {
			stream = stream[:end]
		}
		return stream
	}
	firstPDF, secondPDF := pageContent(3), pageContent(5)
	if !strings.Contains(firstPDF, "0.000000 60.750000 m") ||
		!strings.Contains(firstPDF, "1.000000 0.000000 0.000000 rg") {
		t.Errorf("PDF page 1 lost negative-origin geometry or red paint: %s", firstPDF)
	}
	if !strings.Contains(secondPDF, "50.750000 20.000000 m") ||
		!strings.Contains(secondPDF, "0.000000 0.000000 1.000000 rg") {
		t.Errorf("PDF page 2 lost positive-origin geometry or blue paint: %s", secondPDF)
	}

	// Selection must compute the canvas from the selected page, not require
	// allocating the distant, unselected page box.
	var selectedPDF bytes.Buffer
	selectedInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{MaxPixels: 500}, "2")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection for out-of-document page 2: %v", err)
	}
	if selectedInfo.Pages != 1 || strings.Count(selectedPDF.String(), "/Type /Page ") != 1 ||
		!strings.Contains(selectedPDF.String(), "/MediaBox [0 0 20.000000 20.000000]") {
		t.Fatalf("selected PDF did not isolate page 2 with its local bounds: %s", selectedPDF.String())
	}
}

// TestRenderMultiPageVectorImagesOutsideDocumentBounds preserves image
// resources and page-local clipping when selected page boxes extend beyond
// the document BoundingBox.
func TestRenderMultiPageVectorImagesOutsideDocumentBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 20 20\n" +
		"%%EndComments\n" +
		"%%Page: negative 1\n" +
		"%%PageHiResBoundingBox: -20.5 -10.25 -0.5 9.75\n" +
		"newpath -19.5 -9.25 moveto -15.5 -9.25 lineto -15.5 -5.25 lineto -19.5 -5.25 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 -18.5 -6.25] <ff000080> image\n" +
		"showpage\n" +
		"%%Page: positive 2\n" +
		"%%PageHiResBoundingBox: 30.25 30.5 50.25 50.5\n" +
		"newpath 31.25 31.5 moveto 35.25 31.5 lineto 35.25 35.5 lineto 31.25 35.5 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 32.25 34.5] <0080ff40> image\n" +
		"showpage\n%%EOF\n")

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for index, page := range svgPages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Fatalf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
		output := string(page)
		if !strings.Contains(output, "data:image/png;base64,") ||
			!strings.Contains(output, "image-clip-0-0") ||
			!strings.Contains(output, "clip-path=\"url(#image-clip-0-0)\"") {
			t.Errorf("SVG page %d lost its clipped image resource: %s", index+1, output)
		}
	}
	firstSVG, secondSVG := string(svgPages[0]), string(svgPages[1])
	if !strings.Contains(firstSVG, "width=\"20\" height=\"20\" viewBox=\"0 0 20 20\"") ||
		!strings.Contains(firstSVG, "transform=\"translate(0.000000000 -40.750000000)\"") {
		t.Errorf("negative-origin SVG page has incorrect viewport or offset: %s", firstSVG)
	}
	if !strings.Contains(secondSVG, "width=\"20\" height=\"20\" viewBox=\"0 0 20 20\"") ||
		!strings.Contains(secondSVG, "transform=\"translate(-50.750000000 0.000000000)\"") {
		t.Errorf("positive-origin SVG page has incorrect viewport or offset: %s", secondSVG)
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	if strings.Count(pdf, "/Subtype /Image") != 2 {
		t.Fatalf("PDF image XObject count = %d; want two page-local images", strings.Count(pdf, "/Subtype /Image"))
	}
	if strings.Count(pdf, "/Im1 Do") != 2 {
		t.Fatalf("PDF image paint count = %d; want one image per page", strings.Count(pdf, "/Im1 Do"))
	}
	// Page two inherits page one's clipping path because showpage does not
	// reset the PostScript graphics state; its image therefore carries the
	// inherited clip plus its own page-local clip.
	if strings.Count(pdf, "W\nn\n") != 3 {
		t.Fatalf("PDF clip application count = %d; want inherited clip plus two page clips", strings.Count(pdf, "W\nn\n"))
	}
	if !strings.Contains(pdf, "/MediaBox [0 0 20.000000 20.000000]") {
		t.Fatalf("PDF page-local MediaBox was not preserved: %s", pdf)
	}
}

func TestRenderSVGPagesUsePageLocalBoundingBoxes(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 130 100\n" +
		"%%EndComments\n" +
		"%%Page: 1 1\n" +
		"%%PageBoundingBox: 10 20 40 60\n" +
		"newpath 10 20 moveto 40 20 lineto stroke\n" +
		"showpage\n" +
		"%%Page: 2 2\n" +
		"%%PageBoundingBox: 50 10 130 30\n" +
		"newpath 50 10 moveto 130 10 lineto stroke\n" +
		"showpage\n" +
		"%%EOF\n")
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	want := []struct {
		viewport string
		transform string
	}{
		{viewport: `width="30" height="40" viewBox="0 0 30 40"`, transform: `translate(-10.000000000 -40.000000000)`},
		{viewport: `width="80" height="20" viewBox="0 0 80 20"`, transform: `translate(-50.000000000 -70.000000000)`},
	}
	for index, page := range pages {
		output := string(page)
		if !strings.Contains(output, want[index].viewport) {
			t.Errorf("SVG page %d does not use its local viewport %q: %s", index, want[index].viewport, output)
		}
		if !strings.Contains(output, `<g transform="`+want[index].transform+`">`) {
			t.Errorf("SVG page %d does not translate into local coordinates %q: %s", index, want[index].transform, output)
		}
		if !strings.Contains(output, "d=\"M 10.000000000 20.000000000 L 40.000000000 20.000000000\"") && index == 0 {
			t.Errorf("first page is missing the user-space stroke path under its affine transform: %s", output)
		}
		if !strings.Contains(output, "d=\"M 50.000000000 10.000000000 L 130.000000000 10.000000000\"") && index == 1 {
			t.Errorf("second page is missing the user-space stroke path under its affine transform: %s", output)
		}
		if !strings.Contains(output, `transform="matrix(1.000000000 0.000000000 0.000000000 -1.000000000 -0.000000000 100.000000000)"`) {
			t.Errorf("SVG page %d is missing the document-to-device stroke transform: %s", index, output)
		}
	}
}

func TestValidatePDFResourceObjectTypesReportsSoftMaskDiagnostics(t *testing.T) {
	compressSamples := func(samples []byte) []byte {
		t.Helper()
		var compressed bytes.Buffer
		writer := zlib.NewWriter(&compressed)
		if _, err := writer.Write(samples); err != nil {
			t.Fatalf("compress diagnostic fixture samples: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("finish diagnostic fixture samples: %v", err)
		}
		return compressed.Bytes()
	}
	rgbSamples := compressSamples([]byte{0, 0, 0})
	alphaSamples := compressSamples([]byte{128})
	var output bytes.Buffer
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R /Resources << /XObject << /Im1 7 0 R >> >> >>",
		"<< /Length 7 >>\nstream\ncontent\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /ExtGState /ca 0.501961 /CA 0.501961 >>",
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d /SMask 8 0 R >>\nstream\n%s\nendstream", len(rgbSamples), string(rgbSamples)),
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", len(alphaSamples), string(alphaSamples)),
		"<< /Length 4 >>\nstream\ncmap\nendstream",
	}
	for index, body := range objects {
		number := index + 1
		fmt.Fprintf(&output, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	resources := []pdfVectorPageResources{{
		pageObject: 3, contentObject: 4,
		images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{0, 0, 0}, Alpha: []byte{128}, ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 7, SoftMaskObjectNumber: 8}},
	}}
	validateFixture := func(pdf []byte) error {
		// Mutations may change serialized object lengths. Rebuild the xref-like
		// offset table from each fixture instead of reusing offsets from the
		// original PDF, so diagnostics reach the intended object validation.
		fixtureOffsets := make([]int, len(objects)+1)
		for number := 1; number < len(fixtureOffsets); number++ {
			header := []byte(fmt.Sprintf("%d 0 obj\n", number))
			position := -1
			if number == 1 {
				position = bytes.Index(pdf, header)
			} else {
				search := append([]byte{'\n'}, header...)
				if index := bytes.Index(pdf, search); index >= 0 {
					position = index + 1
				}
			}
			if position < 0 {
				return fmt.Errorf("fixture object %d header not found", number)
			}
			fixtureOffsets[number] = position
		}
		return validatePDFResourceObjectTypes(pdf, fixtureOffsets, resources, len(pdf))
	}
	assertDiagnostic := func(name string, pdf []byte, want string) {
		t.Helper()
		err := validateFixture(pdf)
		if !errors.Is(err, ErrInvalidOptions) {
			t.Fatalf("%s: error = %v; want ErrInvalidOptions", name, err)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: error %q does not contain %q", name, err, want)
		}
	}
	wrongReference := bytes.Replace(output.Bytes(), []byte("/SMask 8 0 R"), []byte("/SMask 9 0 R"), 1)
	assertDiagnostic("wrong soft-mask reference", wrongReference, "image object 7 has 1 top-level /SMask keys")
	if err := validateFixture(wrongReference); err == nil || !strings.Contains(err.Error(), "expected reference to object 8 present=false") {
		t.Fatalf("wrong soft-mask reference diagnostic = %v; want expected object and missing-reference context", err)
	}
	wrongColorSpace := bytes.Replace(output.Bytes(), []byte("/ColorSpace /DeviceGray"), []byte("/ColorSpace /DeviceCMYK"), 1)
	if bytes.Equal(wrongColorSpace, output.Bytes()) || len(wrongColorSpace) != len(output.Bytes()) {
		t.Fatal("soft-mask color-space mutation must change the fixture without shifting object offsets")
	}
	assertDiagnostic("wrong soft-mask color space", wrongColorSpace, "image object 7 soft-mask object 8 is invalid")
	if err := validateFixture(wrongColorSpace); err == nil || !strings.Contains(err.Error(), "DeviceGray=false") {
		t.Fatalf("wrong soft-mask color-space diagnostic = %v; want DeviceGray=false", err)
	}
	validMaskObject := fmt.Sprintf("/Length %d >>\nstream\n%s\nendstream", len(alphaSamples), string(alphaSamples))
	invalidMaskObject := fmt.Sprintf("/Length %d >>\nstream\n%s\nendstream", len(alphaSamples)+1, string(alphaSamples))
	maskObjectStart := bytes.Index(output.Bytes(), []byte("8 0 obj\n"))
	if maskObjectStart < 0 {
		t.Fatal("soft-mask object 8 header not found")
	}
	maskObjectEnd := bytes.Index(output.Bytes()[maskObjectStart:], []byte("endobj"))
	if maskObjectEnd < 0 {
		t.Fatal("soft-mask object 8 terminator not found")
	}
	maskObjectEnd += maskObjectStart
	maskObject := output.Bytes()[maskObjectStart:maskObjectEnd]
	wrongMaskObject := bytes.Replace(maskObject, []byte(validMaskObject), []byte(invalidMaskObject), 1)
	if bytes.Equal(wrongMaskObject, maskObject) {
		t.Fatalf("soft-mask object 8 does not contain expected stream fixture %q", validMaskObject)
	}
	wrongStreamLength := append([]byte(nil), output.Bytes()...)
	copy(wrongStreamLength[maskObjectStart:maskObjectEnd], wrongMaskObject)
	assertDiagnostic("wrong soft-mask stream length", wrongStreamLength, "image object 7 soft-mask object 8 is invalid")
	if err := validateFixture(wrongStreamLength); err == nil || !strings.Contains(err.Error(), "stream error=") {
		t.Fatalf("wrong soft-mask stream-length diagnostic = %v; want stream validation context", err)
	}

	wrongXObjectReference := bytes.Replace(output.Bytes(), []byte("/Im1 7 0 R"), []byte("/Im1 8 0 R"), 1)
	if err := validateFixture(wrongXObjectReference); err == nil ||
		!strings.Contains(err.Error(), "page 3 /XObject entry /Im1 resolves to object 8 (present=true), expected object 7") {
		t.Fatalf("wrong page XObject diagnostic = %v; want exact page, resource, actual, and expected object context", err)
	}
}




func TestSVGClipRuleRejectsUnknownValues(t *testing.T) {
	for _, rule := range []graphics.ClipRule{graphics.ClipNonZero, graphics.ClipEvenOdd} {
		got, err := svgClipRule(rule)
		if err != nil {
			t.Errorf("svgClipRule(%d): %v", rule, err)
		}
		want := "nonzero"
		if rule == graphics.ClipEvenOdd {
			want = "evenodd"
		}
		if got != want {
			t.Errorf("svgClipRule(%d) = %q, want %q", rule, got, want)
		}
	}
	if _, err := svgClipRule(graphics.ClipRule(255)); err != ErrInvalidOptions {
		t.Fatalf("svgClipRule(255) error = %v, want %v", err, ErrInvalidOptions)
	}

	path := []graphics.Subpath{{Points: []graphics.Point{
		{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8},
	}, Closed: true}}
	tests := []struct {
		name string
		op   graphics.PaintOperation
	}{
		{
			name: "fill rule",
			op: graphics.PaintOperation{Path: path, Fill: true, FillRule: graphics.ClipRule(255)},
		},
		{
			name: "clip rule",
			op: graphics.PaintOperation{
				Path: path, Fill: true, FillRule: graphics.ClipNonZero,
				ClipPaths: []graphics.ClipRegion{{Path: path, Rule: graphics.ClipRule(255)}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output strings.Builder
			if err := writeSVGPaintOperation(&output, tt.op, 0); err != ErrInvalidOptions {
				t.Fatalf("writeSVGPaintOperation error = %v, want %v", err, ErrInvalidOptions)
			}
		})
	}

	invalidClip := []graphics.ClipRegion{{Path: path, Rule: graphics.ClipRule(255)}}
	validImage := &graphics.ImageOperation{
		Pixels: image.NewRGBA(image.Rect(0, 0, 1, 1)),
		Matrix: graphics.Identity(),
		ClipPaths: invalidClip,
	}
	validText := &graphics.TextOperation{
		Text: "A", FontName: "Helvetica",
		Matrix: graphics.Identity(),
		ClipPaths: invalidClip,
	}
	for _, tt := range []struct {
		name  string
		event paintEvent
	}{
		{name: "image clip rule", event: paintEvent{image: validImage}},
		{name: "text clip rule", event: paintEvent{text: validText}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := renderSVGDocumentWithViewport([]paintEvent{tt.event}, 2, 2, "", 2); err != ErrInvalidOptions {
				t.Fatalf("renderSVGDocumentWithViewport error = %v, want %v", err, ErrInvalidOptions)
			}
		})
	}
}

func TestSVGImageClipTransformPreservesSubMicroUnitHeight(t *testing.T) {
	path := []graphics.Subpath{{Points: []graphics.Point{
		{X: 1, Y: 1}, {X: 8, Y: 1}, {X: 8, Y: 8}, {X: 1, Y: 8},
	}, Closed: true}}
	operation := &graphics.ImageOperation{
		Pixels: image.NewRGBA(image.Rect(0, 0, 1, 1)),
		Matrix: graphics.Identity(),
		ClipPaths: []graphics.ClipRegion{{Path: path, Rule: graphics.ClipNonZero}},
	}
	const clipHeight = 10.123456789
	svg, err := renderSVGDocumentWithViewport([]paintEvent{{image: operation}}, 2, 2, "", clipHeight)
	if err != nil {
		t.Fatalf("renderSVGDocumentWithViewport: %v", err)
	}
	const want = `transform="matrix(1 0 0 -1 0 10.123456789)"`
	if !strings.Contains(string(svg), want) {
		t.Fatalf("SVG image clip transform lost sub-micro-unit precision; missing %q in %s", want, svg)
	}
}

func TestSVGImageClipPathDataPreservesCurveGeometryAndInput(t *testing.T) {
	points := []graphics.Point{{X: 1, Y: 2}, {X: 7, Y: 8}}
	segments := []graphics.PathSegment{{
		Command: graphics.PathSegmentCubic,
		Control1: graphics.Point{X: 3, Y: 4},
		Control2: graphics.Point{X: 5, Y: 6},
		End: graphics.Point{X: 7, Y: 8},
	}}
	path := []graphics.Subpath{{Points: points, Segments: segments, Closed: true}}

	got, err := svgImageClipPathData(path, 10)
	if err != nil {
		t.Fatalf("svgImageClipPathData: %v", err)
	}
	want := "M 1.000000000 8.000000000 C 3.000000000 6.000000000 5.000000000 4.000000000 7.000000000 2.000000000 Z"
	if got != want {
		t.Fatalf("svgImageClipPathData = %q, want %q", got, want)
	}

	if points[0] != (graphics.Point{X: 1, Y: 2}) ||
		points[1] != (graphics.Point{X: 7, Y: 8}) {
		t.Fatalf("image clip conversion mutated source points: %+v", points)
	}
	if segments[0].Control1 != (graphics.Point{X: 3, Y: 4}) ||
		segments[0].Control2 != (graphics.Point{X: 5, Y: 6}) ||
		segments[0].End != (graphics.Point{X: 7, Y: 8}) {
		t.Fatalf("image clip conversion mutated source curve: %+v", segments[0])
	}
}

func TestRenderSVGRejectsInvalidImagePixelBuffers(t *testing.T) {
	tests := []struct {
		name   string
		pixels *image.RGBA
	}{
		{
			name: "stride shorter than row",
			pixels: &image.RGBA{
				Pix:    make([]byte, 8),
				Stride: 4,
				Rect:   image.Rect(0, 0, 2, 1),
			},
		},
		{
			name: "pixel storage truncated",
			pixels: &image.RGBA{
				Pix:    make([]byte, 12),
				Stride: 8,
				Rect:   image.Rect(0, 0, 2, 2),
			},
		},
		{
			name: "negative stride",
			pixels: &image.RGBA{
				Pix:    make([]byte, 8),
				Stride: -8,
				Rect:   image.Rect(0, 0, 2, 1),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operation := graphics.ImageOperation{
				Pixels: tt.pixels,
				Matrix: graphics.Matrix{A: 1, D: 1},
			}
			if _, err := renderSVGDocumentWithViewport(
				[]paintEvent{{image: &operation}}, 2, 2, "", 2,
			); err != ErrInvalidOptions {
				t.Fatalf("renderSVGDocumentWithViewport error = %v; want %v", err, ErrInvalidOptions)
			}
		})
	}
}

func TestSVGImageClipPathDataRejectsInvalidGeometry(t *testing.T) {
	for _, height := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := svgImageClipPathData(nil, height); err == nil {
			t.Errorf("svgImageClipPathData(nil, %v) succeeded; want invalid-height error", height)
		}
	}

	path := []graphics.Subpath{{Points: []graphics.Point{{X: 1, Y: math.NaN()}}}}
	if _, err := svgImageClipPathData(path, 10); err == nil {
		t.Fatal("svgImageClipPathData accepted a non-finite path coordinate")
	}
}


func TestRenderVectorBackendsPreserveAsymmetricCurvedNestedImageClips(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
newpath 2 3 moveto 4 3 8 15 10 15 curveto 3 17 lineto closepath clip
newpath 4 4 moveto 5 4 11 12 13 12 curveto 5 14 lineto closepath eoclip
1 1 8 [1 0 0 -1 4 12] <ff000080> image
`)

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(asymmetric curved nested image clips): %v", err)
	}
	svg := svgOutput.String()
	if err := xml.Unmarshal(svgOutput.Bytes(), new(struct{})); err != nil {
		t.Fatalf("curved nested-clip SVG is not well-formed XML: %v; SVG: %s", err, svg)
	}
	for _, fragment := range []string{
		`<clipPath id="image-clip-0-0"`,
		`<clipPath id="image-clip-0-1"`,
		`transform="matrix(1 0 0 -1 0 20.000000000)"`,
		`clip-path="url(#image-clip-0-0)"`,
		`clip-path="url(#image-clip-0-1)"/>`,
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("curved nested image clipping is missing %q: %s", fragment, svg)
		}
	}
	if got := strings.Count(svg, " C "); got < 2 {
		t.Errorf("SVG preserved %d cubic clip segments; want both native curves: %s", got, svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(asymmetric curved nested image clips): %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("PDF image paint operation is missing: %s", pdf)
	}
	clipOperations := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n")
	if clipOperations < 2 {
		t.Errorf("PDF image has %d clipping operations before paint; want both nested clips: %s", clipOperations, pdf)
	}
	if got := strings.Count(pdf[:paint], " c\n"); got < 2 {
		t.Errorf("PDF preserved %d cubic clip segments before image paint; want both native curves: %s", got, pdf)
	}
}

func TestRenderVectorBackendsPreserveNestedImageClips(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath clip
newpath 2 2 moveto 8 2 lineto 8 8 lineto 2 8 lineto closepath clip
2 2 8 [1 0 0 -1 3 7] <ff000080> image
`)
	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF nested image clips: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("PDF image paint operation is missing: %s", pdf)
	}
	if got := strings.Count(pdf[:paint], "W\nn\n"); got < 2 {
		t.Fatalf("PDF image has %d clipping operations before paint; want both nested clips: %s", got, pdf)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG nested image clips: %v", err)
	}
	svg := svgOutput.String()
	if err := xml.Unmarshal(svgOutput.Bytes(), new(struct{})); err != nil {
		t.Fatalf("nested-clip SVG is not well-formed XML: %v; SVG: %s", err, svg)
	}
	for _, fragment := range []string{
		`<clipPath id="image-clip-0-0"`,
		`<clipPath id="image-clip-0-1"`,
		`d="M 1.000000000 1.000000000 L 9.000000000 1.000000000 L 9.000000000 9.000000000 L 1.000000000 9.000000000 Z"`,
		`d="M 2.000000000 2.000000000 L 8.000000000 2.000000000 L 8.000000000 8.000000000 L 2.000000000 8.000000000 Z"`,
		`transform="matrix(1 0 0 -1 0 10.000000000)"`,
		`clip-path="url(#image-clip-0-0)"`,
		`clip-path="url(#image-clip-0-1)"/>`,
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG nested image clipping is missing %q: %s", fragment, svg)
		}
	}
}


func TestRenderSVGPagesKeepImageClipTransformInDocumentSurfaceCoordinates(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 1
%%BoundingBox: -10 -5 40 35
%%EndComments
%%Page: 1 1
%%PageBoundingBox: 5 7 25 27
newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip
1 1 8 [1 0 0 -1 7 16] <ff000080> image
showpage
%%EOF
`)
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages(nonzero document and page bounds): %v", err)
	}
	if info.Pages != 1 || len(pages) != 1 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want one page", len(pages), info.Pages)
	}
	output := string(pages[0])
	if err := xml.Unmarshal(pages[0], new(struct{})); err != nil {
		t.Fatalf("page-local image-clip SVG is not well-formed XML: %v; SVG: %s", err, output)
	}
	for _, fragment := range []string{
		`width="20" height="20" viewBox="0 0 20 20"`,
		`<g transform="translate(-15.000000000 -8.000000000)"`,
			`<clipPath id="image-clip-0-0"`,
				`transform="matrix(1 0 0 -1 0 40.000000000)"`,
					`href="data:image/png;base64,`,
	} {
		if !strings.Contains(output, fragment) {
			t.Errorf("page-local image clipping is missing %q: %s", fragment, output)
		}
	}
}


func TestRenderSVGPagesKeepClippedImagesPageLocalAcrossOffsetPageBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: -10 -5 40 35\n" +
		"%%EndComments\n" +
		"%%Page: 1 1\n" +
		"%%PageBoundingBox: 5 7 25 27\n" +
		"newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 7 16] <ff000080> image\n" +
		"showpage\n" +
		"%%Page: 2 2\n" +
		"%%PageBoundingBox: -5 -2 15 18\n" +
		"newpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 -3 7] <0080ff40> image\n" +
		"showpage\n%%EOF\n")
	pages, info, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages with page-local clipped images: %v", err)
	}
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}

	wantGeometry := []struct {
		viewport  string
		translate string
	}{
		{viewport: "width=\"20\" height=\"20\" viewBox=\"0 0 20 20\"", translate: "<g transform=\"translate(-15.000000000 -8.000000000)\">"},
		{viewport: "width=\"20\" height=\"20\" viewBox=\"0 0 20 20\"", translate: "<g transform=\"translate(-5.000000000 -17.000000000)\">"},
	}
	const prefix = "data:image/png;base64,"
	var decoded [2]image.Image
	for index, page := range pages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Fatalf("SVG page %d is not well-formed XML: %v", index, err)
		}
		output := string(page)
		for _, fragment := range []string{
			wantGeometry[index].viewport,
			wantGeometry[index].translate,
			"<clipPath id=\"image-clip-0-0\"",
			"transform=\"matrix(1 0 0 -1 0 40.000000000)\"",
			"clip-path=\"url(#image-clip-0-0)\"",
		} {
			if !strings.Contains(output, fragment) {
				t.Errorf("SVG page %d is missing page-local image clip fragment %q: %s", index, fragment, output)
			}
		}
		start := strings.Index(output, prefix)
		if start < 0 {
			t.Fatalf("SVG page %d has no embedded image", index)
		}
		end := strings.Index(output[start:], "\"")
		if end < 0 {
			t.Fatalf("SVG page %d has unterminated image data URI", index)
		}
		payload, err := base64.StdEncoding.DecodeString(output[start+len(prefix) : start+end])
		if err != nil {
			t.Fatalf("decode SVG page %d image: %v", index, err)
		}
		decoded[index], err = png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG page %d PNG: %v", index, err)
		}
	}
	firstPixel := color.RGBAModel.Convert(decoded[0].At(0, 0)).(color.RGBA)
	secondPixel := color.RGBAModel.Convert(decoded[1].At(0, 0)).(color.RGBA)
	if firstPixel == secondPixel {
		t.Errorf("page-local image resources have identical first pixels %+v; want page-specific image content", firstPixel)
	}
}


func TestRenderPDFKeepsClippedImagesPageLocalAcrossOffsetPageBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: -10 -5 40 35\n" +
		"%%EndComments\n" +
		"%%Page: 1 1\n" +
		"%%PageBoundingBox: 5 7 25 27\n" +
		"newpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 7 16] <ff000080> image\n" +
		"showpage\n" +
		"%%Page: 2 2\n" +
		"%%PageBoundingBox: -5 -2 15 18\n" +
		"newpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"2 2 8 [1 0 0 -1 -3 7] <0080ff40> image\n" +
		"showpage\n%%EOF\n")
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local clipped images: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	pageData := func(pageNumber int) (page, content string, imageObject int) {
		t.Helper()
		page = objectBody(pageNumber)
		if !strings.Contains(page, "/MediaBox [0 0 20.000000 20.000000]") {
			t.Errorf("page object %d does not use its local 20x20 MediaBox: %s", pageNumber, page)
		}
		var contentObject int
		contentAt := strings.Index(page, "/Contents ")
		if contentAt < 0 {
			t.Fatalf("page object %d has no content reference: %s", pageNumber, page)
		}
		if _, err := fmt.Sscanf(page[contentAt:], "/Contents %d 0 R", &contentObject); err != nil {
			t.Fatalf("parse page %d content reference: %v", pageNumber, err)
		}
		const imageMarker = "/XObject << /Im1 "
		imageAt := strings.Index(page, imageMarker)
		if imageAt < 0 {
			t.Fatalf("page object %d has no Im1 image resource: %s", pageNumber, page)
		}
		if _, err := fmt.Sscanf(page[imageAt:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageNumber, err)
		}
		contentObjectBody := objectBody(contentObject)
		streamAt := strings.Index(contentObjectBody, "\nstream\n")
		if streamAt < 0 {
			t.Fatalf("page %d content object %d has no stream: %s", pageNumber, contentObject, contentObjectBody)
		}
		content = contentObjectBody[streamAt+len("\nstream\n"):]
		if end := strings.Index(content, "\nendstream"); end >= 0 {
			content = content[:end]
		}
		return page, content, imageObject
	}
	_, firstContent, firstImage := pageData(3)
	_, secondContent, secondImage := pageData(5)
	if firstImage == secondImage {
		t.Fatalf("both pages reference image object %d; want page-local image XObjects", firstImage)
	}
	for index, content := range []string{firstContent, secondContent} {
		if !strings.Contains(content, "/Im1 Do") {
			t.Errorf("page %d content does not paint its image resource: %s", index+1, content)
		}
		clipAt := strings.Index(content, "W\nn\n")
		if clipAt < 0 {
			clipAt = strings.Index(content, "W*\nn\n")
		}
		paintAt := strings.Index(content, "/Im1 Do")
		if clipAt < 0 || paintAt <= clipAt {
			t.Errorf("page %d content does not apply its clipping path before painting: %s", index+1, content)
		}
	}
	if firstContent == secondContent {
		t.Errorf("both page content streams are identical; want page-specific clipping and placement")
	}
	if !strings.Contains(objectBody(firstImage), "/Subtype /Image") ||
		!strings.Contains(objectBody(secondImage), "/Subtype /Image") {
		t.Errorf("page image references do not resolve to image XObjects: first=%s second=%s", objectBody(firstImage), objectBody(secondImage))
	}
	grayStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(grayStreams) != 2 {
		t.Fatalf("PDF grayscale image streams = %d; want 2", len(grayStreams))
	}
	if bytes.Equal(grayStreams[0], grayStreams[1]) {
		t.Errorf("page-local grayscale image streams are identical (%v); want distinct page image samples", grayStreams[0])
	}
}


func TestRenderPagesUsePageLocalBoundsAndIncludeOutOfDocumentContent(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 50 50\n" +
		"%%EndComments\n" +
		"%%Page: first 1\n" +
		"%%PageBoundingBox: 10 10 30 30\n" +
		"newpath 10 10 moveto 30 10 lineto 30 30 lineto 10 30 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"showpage\n" +
		"%%Page: second 2\n" +
		"%%PageBoundingBox: 60 60 90 90\n" +
		"newpath 60 60 moveto 90 60 lineto 90 90 lineto 60 90 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	pages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages with page-local bounds: %v", err)
	}
	if info.Pages != 2 || len(pages) != 2 {
		t.Fatalf("rendered pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
	}
	wantSizes := []image.Point{{X: 20, Y: 20}, {X: 30, Y: 30}}
	wantColors := []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}}
	for index, page := range pages {
		if got := page.Bounds().Size(); got != wantSizes[index] {
			t.Errorf("page %d size = %v; want %v", index+1, got, wantSizes[index])
			continue
		}
		got := page.RGBA().RGBAAt(wantSizes[index].X/2, wantSizes[index].Y/2)
		if got != wantColors[index] {
			t.Errorf("page %d center pixel = %+v; want %+v", index+1, got, wantColors[index])
		}
	}
}

func TestRenderEncodedPagesPreservePageLocalDimensions(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 50 50\n" +
		"%%EndComments\n" +
		"%%Page: first 1\n" +
		"%%PageBoundingBox: 10 10 30 30\n" +
		"newpath 10 10 moveto 30 10 lineto 30 30 lineto 10 30 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"showpage\n" +
		"%%Page: second 2\n" +
		"%%PageBoundingBox: 60 60 90 90\n" +
		"newpath 60 60 moveto 90 60 lineto 90 90 lineto 60 90 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	if pngInfo.Pages != 2 || len(pngPages) != 2 {
		t.Fatalf("PNG pages = %d, info.Pages = %d; want 2", len(pngPages), pngInfo.Pages)
	}
	wantSizes := []image.Point{{X: 20, Y: 20}, {X: 30, Y: 30}}
	for index, encoded := range pngPages {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != wantSizes[index] {
			t.Errorf("PNG page %d size = %v; want %v", index+1, got, wantSizes[index])
		}
		wantColor := color.RGBA{R: 255, A: 255}
		if index == 1 {
			wantColor = color.RGBA{B: 255, A: 255}
		}
		gotColor := color.RGBAModel.Convert(decoded.At(wantSizes[index].X/2, wantSizes[index].Y/2)).(color.RGBA)
		if gotColor != wantColor {
			t.Errorf("PNG page %d center pixel = %+v; want page-local paint %+v", index+1, gotColor, wantColor)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPages(source, 95, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if jpegInfo.Pages != 2 || len(jpegPages) != 2 {
		t.Fatalf("JPEG pages = %d, info.Pages = %d; want 2", len(jpegPages), jpegInfo.Pages)
	}
	for index, encoded := range jpegPages {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", index+1, decodeErr)
		}
		if got := decoded.Bounds().Size(); got != wantSizes[index] {
			t.Errorf("JPEG page %d size = %v; want %v", index+1, got, wantSizes[index])
		}
		gotColor := color.RGBAModel.Convert(decoded.At(wantSizes[index].X/2, wantSizes[index].Y/2)).(color.RGBA)
		if index == 0 && (gotColor.R <= gotColor.G || gotColor.R <= gotColor.B) {
			t.Errorf("JPEG page 1 center pixel = %+v; want red-dominant page-local paint", gotColor)
		}
		if index == 1 && (gotColor.B <= gotColor.R || gotColor.B <= gotColor.G) {
			t.Errorf("JPEG page 2 center pixel = %+v; want blue-dominant page-local paint", gotColor)
		}
	}
}

func TestRenderPagesCropNegativeAndFractionalPageOriginsToExactDimensions(t *testing.T) {
	tests := []struct {
		name string
		documentBounds string
		pageBounds string
		path string
		wantSize image.Point
	}{
		{
			name: "negative integer origin",
			documentBounds: "%%BoundingBox: 0 0 10 10\n",
			pageBounds: "%%PageBoundingBox: -20 -10 0 10\n",
			path: "newpath -20 -10 moveto 0 -10 lineto 0 10 lineto -20 10 lineto closepath 1 0 0 setrgbcolor fill\n",
			wantSize: image.Point{X: 20, Y: 20},
		},
		{
			name: "fractional negative origin",
			documentBounds: "%%HiResBoundingBox: 0 0 10 10\n",
			pageBounds: "%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5\n",
			path: "newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath 0 0 1 setrgbcolor fill\n",
			wantSize: image.Point{X: 10, Y: 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0\n" +
				"%%Pages: 1\n" +
				tt.documentBounds +
				"%%EndComments\n" +
				"%%Page: geometry 1\n" +
				tt.pageBounds +
				tt.path +
				"showpage\n%%EOF\n")
			pages, info, err := RenderPages(source, Options{})
			if err != nil {
				t.Fatalf("RenderPages: %v", err)
			}
			if len(pages) != 1 || info.Pages != 1 {
				t.Fatalf("pages = %d, info.Pages = %d; want one page", len(pages), info.Pages)
			}
			if got := pages[0].Bounds().Size(); got != tt.wantSize {
				t.Fatalf("page size = %v; want page-local raster dimensions %v", got, tt.wantSize)
			}
			if got := pages[0].RGBA().RGBAAt(tt.wantSize.X/2, tt.wantSize.Y/2).A; got != 255 {
				t.Fatalf("page center alpha = %d; want fully covered pixel", got)
			}
		})
	}
}

func TestRenderPagesFractionalOriginWithExplicitRasterSizing(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 1\n" +
		"%%HiResBoundingBox: 0 0 10 10\n" +
		"%%EndComments\n" +
		"%%Page: fractional 1\n" +
		"%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5\n" +
		"newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	tests := []struct {
		name string
		options Options
		want image.Point
	}{
		{name: "explicit DPI", options: Options{DPI: 144}, want: image.Point{X: 19, Y: 20}},
		{name: "explicit width", options: Options{Width: 20}, want: image.Point{X: 20, Y: 22}},
		{name: "explicit height", options: Options{Height: 11}, want: image.Point{X: 11, Y: 11}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pages, _, err := RenderPages(source, tt.options)
			if err != nil {
				t.Fatalf("RenderPages: %v", err)
			}
			if len(pages) != 1 {
				t.Fatalf("pages = %d; want one page", len(pages))
			}
			if got := pages[0].Bounds().Size(); got != tt.want {
				t.Fatalf("page size = %v; want %v", got, tt.want)
			}
			if got := pages[0].RGBA().RGBAAt(tt.want.X/2, tt.want.Y/2).A; got != 255 {
				t.Fatalf("page center alpha = %d; want fully covered pixel", got)
			}
		})
	}
}

func TestRenderPagesUsePageLocalRasterDimensions(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 100 100\n" +
		"%%EndComments\n" +
		"%%Page: portrait 1\n" +
		"%%PageBoundingBox: 0 0 20 40\n" +
		"newpath 0 0 moveto 20 0 lineto 20 40 lineto 0 40 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"showpage\n" +
		"%%Page: landscape 2\n" +
		"%%PageBoundingBox: 0 0 40 20\n" +
		"newpath 0 0 moveto 40 0 lineto 40 20 lineto 0 20 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	tests := []struct {
		name string
		options Options
		want []image.Point
	}{
		{name: "page-local dpi", options: Options{DPI: 144}, want: []image.Point{{X: 40, Y: 80}, {X: 80, Y: 40}}},
		{name: "width only preserves each page ratio", options: Options{Width: 100}, want: []image.Point{{X: 100, Y: 200}, {X: 100, Y: 50}}},
		{name: "height only preserves each page ratio", options: Options{Height: 60}, want: []image.Point{{X: 30, Y: 60}, {X: 120, Y: 60}}},
		{name: "explicit dimensions apply to each page", options: Options{Width: 64, Height: 48}, want: []image.Point{{X: 64, Y: 48}, {X: 64, Y: 48}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pages, info, err := RenderPages(source, tt.options)
			if err != nil {
				t.Fatalf("RenderPages: %v", err)
			}
			if len(pages) != 2 || info.Pages != 2 {
				t.Fatalf("pages = %d, info.Pages = %d; want 2", len(pages), info.Pages)
			}
			for index, page := range pages {
				if got := page.Bounds().Size(); got != tt.want[index] {
					t.Errorf("page %d size = %v; want %v", index+1, got, tt.want[index])
				}
				if got := page.RGBA().RGBAAt(tt.want[index].X/2, tt.want[index].Y/2).A; got != 255 {
					t.Errorf("page %d center alpha = %d; want 255", index+1, got)
				}
			}
		})
	}
}


func TestResizePageRegionPrecomputedSamplingMatchesReference(t *testing.T) {
	source, err := raster.NewSurface(13, 11)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 11; y++ {
		for x := 0; x < 13; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{
				R: uint8(x*17 + y*3), G: uint8(y*19 + x*5),
				B: uint8(x*7 + y*11), A: uint8(40 + (x*13+y*9)%216),
			})
		}
	}

	cases := []struct {
		name   string
		region image.Rectangle
		target image.Point
	}{
		{name: "offset_fractional_downsample", region: image.Rect(2, 1, 12, 10), target: image.Pt(7, 6)},
		{name: "offset_fractional_upscale", region: image.Rect(1, 2, 11, 9), target: image.Pt(17, 13)},
		{name: "single_row", region: image.Rect(3, 4, 12, 5), target: image.Pt(19, 3)},
		{name: "single_column", region: image.Rect(6, 1, 7, 10), target: image.Pt(4, 15)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cropped, err := raster.NewSurface(tc.region.Dx(), tc.region.Dy())
			if err != nil {
				t.Fatal(err)
			}
			for y := tc.region.Min.Y; y < tc.region.Max.Y; y++ {
				for x := tc.region.Min.X; x < tc.region.Max.X; x++ {
					cropped.RGBA().SetRGBA(x-tc.region.Min.X, y-tc.region.Min.Y, source.RGBA().RGBAAt(x, y))
				}
			}
			want, err := resizePageSurface(cropped, tc.target, int64(tc.target.X)*int64(tc.target.Y))
			if err != nil {
				t.Fatal(err)
			}
			got, err := resizePageRegion(source, tc.region, tc.target, int64(tc.target.X)*int64(tc.target.Y))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.RGBA().Pix, want.RGBA().Pix) {
				t.Fatal("precomputed region resampling differs from crop-then-resize reference")
			}
		})
	}
}

func BenchmarkResizePageSurfaceScenarios(b *testing.B) {
	source, err := raster.NewSurface(2048, 2048)
	if err != nil {
		b.Fatalf("NewSurface: %v", err)
	}
	pixels := source.RGBA().Pix
	for i := 0; i < len(pixels); i += 4 {
		pixels[i] = uint8(i)
		pixels[i+1] = uint8(i >> 3)
		pixels[i+2] = uint8(i >> 5)
		pixels[i+3] = 255
	}

	for _, benchmark := range []struct {
		name   string
		target image.Point
	}{
		{name: "same_size_copy", target: image.Pt(2048, 2048)},
		{name: "half_size_downsample", target: image.Pt(1024, 1024)},
		{name: "fractional_upscale", target: image.Pt(3072, 3072)},
	} {
		b.Run(benchmark.name, func(b *testing.B) {
			b.SetBytes(int64(benchmark.target.X) * int64(benchmark.target.Y) * 4)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := resizePageSurface(source, benchmark.target, raster.DefaultMaxPixels); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkResizePageRegionSameSizeCopy(b *testing.B) {
	source, err := raster.NewSurface(2048, 2048)
	if err != nil {
		b.Fatalf("NewSurface: %v", err)
	}
	region := image.Rect(256, 192, 1792, 1728)
	for i := 0; i < len(source.RGBA().Pix); i += 4 {
		source.RGBA().Pix[i+3] = 255
	}

	b.SetBytes(int64(region.Dx()) * int64(region.Dy()) * 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := resizePageRegion(source, region, region.Size(), raster.DefaultMaxPixels); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResizePageRegionDirectVsCrop(b *testing.B) {
	source, err := raster.NewSurface(1024, 1024)
	if err != nil {
		b.Fatalf("NewSurface: %v", err)
	}
	for y := 0; y < 1024; y++ {
		for x := 0; x < 1024; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{R: 80, G: 120, B: 200, A: 255})
		}
	}
	region := image.Rect(128, 96, 896, 928)
	target := image.Pt(512, 554)

	b.Run("direct-region", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(target.X * target.Y * 4))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := resizePageRegion(source, region, target, raster.DefaultMaxPixels); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("crop-then-resize", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(target.X * target.Y * 4))
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cropped, err := raster.NewSurface(region.Dx(), region.Dy())
			if err != nil {
				b.Fatal(err)
			}
			for y := region.Min.Y; y < region.Max.Y; y++ {
				for x := region.Min.X; x < region.Max.X; x++ {
					cropped.RGBA().SetRGBA(x-region.Min.X, y-region.Min.Y, source.RGBA().RGBAAt(x, y))
				}
			}
			if _, err := resizePageSurface(cropped, target, raster.DefaultMaxPixels); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestResizePageRegionMatchesCropThenResize(t *testing.T) {
	source, err := raster.NewSurface(5, 4)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 5; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{
				R: uint8(20 + x*31), G: uint8(10 + y*47),
				B: uint8(5 + x*13 + y*17), A: uint8(80 + x*20 + y*9),
			})
		}
	}
	region := image.Rect(1, 1, 5, 4)
	cropped, err := raster.NewSurface(region.Dx(), region.Dy())
	if err != nil {
		t.Fatalf("NewSurface crop: %v", err)
	}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			cropped.RGBA().SetRGBA(x-region.Min.X, y-region.Min.Y, source.RGBA().RGBAAt(x, y))
		}
	}
	want, err := resizePageSurface(cropped, image.Pt(7, 6), 42)
	if err != nil {
		t.Fatalf("resizePageSurface reference: %v", err)
	}
	got, err := resizePageRegion(source, region, image.Pt(7, 6), 42)
	if err != nil {
		t.Fatalf("resizePageRegion: %v", err)
	}
	if !bytes.Equal(got.RGBA().Pix, want.RGBA().Pix) {
		t.Fatalf("direct region resampling differs from crop-then-resize")
	}
}

func TestResizePageRegionAcceptsSinglePixelRegion(t *testing.T) {
	source, err := raster.NewSurface(3, 2)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	source.RGBA().SetRGBA(1, 1, color.RGBA{R: 40, G: 80, B: 120, A: 255})

	got, err := resizePageRegion(source, image.Rect(1, 1, 2, 2), image.Pt(1, 1), 1)
	if err != nil {
		t.Fatalf("resizePageRegion single-pixel region: %v", err)
	}
	if size := got.Bounds().Size(); size != (image.Point{X: 1, Y: 1}) {
		t.Fatalf("single-pixel output size = %v; want 1x1", size)
	}
	if pixel := got.RGBA().RGBAAt(0, 0); pixel != (color.RGBA{R: 40, G: 80, B: 120, A: 255}) {
		t.Fatalf("single-pixel output = %+v; want source pixel", pixel)
	}
}

func TestResizePageRegionRejectsInvalidRegionsAndLimits(t *testing.T) {
	source, err := raster.NewSurface(3, 2)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	for _, region := range []image.Rectangle{
		image.Rectangle{},
		image.Rect(-1, 0, 2, 2),
		image.Rect(1, 0, 4, 2),
		{Min: image.Pt(2, 1), Max: image.Pt(1, 2)},
	} {
		if _, err := resizePageRegion(source, region, image.Pt(2, 2), 4); !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("resizePageRegion(%v) error = %v; want ErrInvalidOptions", region, err)
		}
	}
	if _, err := resizePageRegion(source, image.Rect(0, 0, 3, 2), image.Pt(3, 2), 6); err != nil {
		t.Errorf("same-size region resize at exact pixel limit: %v", err)
	}
	if _, err := resizePageRegion(source, image.Rect(0, 0, 3, 2), image.Pt(3, 2), 5); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Errorf("same-size region resize above pixel limit error = %v; want raster.ErrImageTooLarge", err)
	}
}


func TestResizePageSurfaceSameSizeCopiesPixelsExactly(t *testing.T) {
	source, err := raster.NewSurface(7, 5)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 7; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{
				R: uint8(x*23 + y*7), G: uint8(y*31 + x*3),
				B: uint8(x*11 + y*13), A: uint8(30 + (x*17+y*9)%226),
			})
		}
	}
	got, err := resizePageSurface(source, image.Pt(7, 5), 35)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.RGBA().Pix, source.RGBA().Pix) {
		t.Fatal("same-size resize changed source pixels")
	}
	got.RGBA().Pix[0] ^= 0xff
	if got.RGBA().Pix[0] == source.RGBA().Pix[0] {
		t.Fatal("same-size resize aliases source pixel storage")
	}
}

func TestResizePageRegionSameSizeCopiesOffsetCropExactly(t *testing.T) {
	source, err := raster.NewSurface(9, 7)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 7; y++ {
		for x := 0; x < 9; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{
				R: uint8(x*19 + y*5), G: uint8(y*29 + x*7),
				B: uint8(x*13 + y*17), A: uint8(40 + (x*11+y*15)%216),
			})
		}
	}
	region := image.Rect(2, 1, 8, 6)
	got, err := resizePageRegion(source, region, region.Size(), int64(region.Dx()*region.Dy()))
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < region.Dy(); y++ {
		for x := 0; x < region.Dx(); x++ {
			want := source.RGBA().RGBAAt(region.Min.X+x, region.Min.Y+y)
			if pixel := got.RGBA().RGBAAt(x, y); pixel != want {
				t.Fatalf("pixel (%d,%d) = %+v; want exact source pixel %+v", x, y, pixel, want)
			}
		}
	}
	got.RGBA().Pix[0] ^= 0xff
	if got.RGBA().Pix[0] == source.RGBA().Pix[source.RGBA().PixOffset(region.Min.X, region.Min.Y)] {
		t.Fatal("same-size crop aliases source pixel storage")
	}
}

func TestResizePageSurfacePrecomputedSamplingMatchesReference(t *testing.T) {
	source, err := raster.NewSurface(13, 11)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 11; y++ {
		for x := 0; x < 13; x++ {
			source.RGBA().SetRGBA(x, y, color.RGBA{
				R: uint8(x*17 + y*3), G: uint8(y*19 + x*5),
				B: uint8(x*7 + y*11), A: uint8(40 + (x*13+y*9)%216),
			})
		}
	}

	reference := func(target image.Point) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, target.X, target.Y))
		src := source.RGBA()
		sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
		dw, dh := target.X, target.Y
		for y := 0; y < dh; y++ {
			sy := (float64(y)+0.5)*float64(sh)/float64(dh) - 0.5
			if sy < 0 {
				sy = 0
			}
			if sy > float64(sh-1) {
				sy = float64(sh - 1)
			}
			y0 := int(math.Floor(sy))
			y1 := minRenderInt(y0+1, sh-1)
			fy := sy - float64(y0)
			for x := 0; x < dw; x++ {
				sx := (float64(x)+0.5)*float64(sw)/float64(dw) - 0.5
				if sx < 0 {
					sx = 0
				}
				if sx > float64(sw-1) {
					sx = float64(sw - 1)
				}
				x0 := int(math.Floor(sx))
				x1 := minRenderInt(x0+1, sw-1)
				fx := sx - float64(x0)
				p00 := src.PixOffset(x0, y0)
				p10 := src.PixOffset(x1, y0)
				p01 := src.PixOffset(x0, y1)
				p11 := src.PixOffset(x1, y1)
				out := dst.PixOffset(x, y)
				for channel := 0; channel < 4; channel++ {
					top := float64(src.Pix[p00+channel])*(1-fx) + float64(src.Pix[p10+channel])*fx
					bottom := float64(src.Pix[p01+channel])*(1-fx) + float64(src.Pix[p11+channel])*fx
					value := top*(1-fy) + bottom*fy
					if value < 0 {
						value = 0
					}
					if value > 255 {
						value = 255
					}
					dst.Pix[out+channel] = uint8(math.Round(value))
				}
			}
		}
		return dst
	}

	for _, target := range []image.Point{
		image.Pt(1, 1),
		image.Pt(7, 6),
		image.Pt(17, 13),
		image.Pt(19, 3),
		image.Pt(4, 15),
	} {
		t.Run(fmt.Sprintf("%dx%d", target.X, target.Y), func(t *testing.T) {
			got, err := resizePageSurface(source, target, int64(target.X)*int64(target.Y))
			if err != nil {
				t.Fatal(err)
			}
			want := reference(target)
			if !bytes.Equal(got.RGBA().Pix, want.Pix) {
				t.Fatalf("precomputed surface resampling differs from reference for target %v", target)
			}
		})
	}
}

func TestResizePageSurfacePreservesPremultipliedAlphaEdges(t *testing.T) {
	source, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	source.RGBA().SetRGBA(0, 0, color.RGBA{R: 200, G: 40, B: 20, A: 255})
	// A transparent pixel must contain zero premultiplied color channels.
	source.RGBA().SetRGBA(1, 0, color.RGBA{})

	resized, err := resizePageSurface(source, image.Pt(4, 1), 4)
	if err != nil {
		t.Fatalf("resizePageSurface: %v", err)
	}
	if got := resized.Bounds().Size(); got != (image.Point{X: 4, Y: 1}) {
		t.Fatalf("resized dimensions = %v; want 4x1", got)
	}

	for _, x := range []int{1, 2} {
		got := resized.RGBA().RGBAAt(x, 0)
		if got.A == 0 {
			t.Fatalf("pixel %d unexpectedly became fully transparent", x)
		}
		if got.R == 0 || got.G == 0 || got.B == 0 {
			t.Errorf("pixel %d lost premultiplied source color: %+v", x, got)
		}
		if got.R != uint8(math.Round(float64(got.A)*200/255)) ||
			got.G != uint8(math.Round(float64(got.A)*40/255)) ||
			got.B != uint8(math.Round(float64(got.A)*20/255)) {
			t.Errorf("pixel %d channels = %+v; want color proportional to alpha (no dark/colored fringe)", x, got)
		}
	}
	if got := resized.RGBA().RGBAAt(3, 0); got != (color.RGBA{}) {
		t.Fatalf("last pixel = %+v; want transparent black", got)
	}
}

func TestResizePageSurfaceEnforcesMaxPixels(t *testing.T) {
	source, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}

	if _, err := resizePageSurface(source, image.Pt(2, 2), 4); err != nil {
		t.Fatalf("resize at exact pixel limit: %v", err)
	}
	if _, err := resizePageSurface(source, image.Pt(2, 2), 3); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Fatalf("resize above pixel limit error = %v; want raster.ErrImageTooLarge", err)
	}
	if _, err := resizePageSurface(source, image.Pt(4, 2), 8); err != nil {
		t.Fatalf("resize at larger exact pixel limit: %v", err)
	}
	if _, err := resizePageSurface(source, image.Pt(4, 2), 7); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Fatalf("larger resize above pixel limit error = %v; want raster.ErrImageTooLarge", err)
	}
}


func TestRenderPagesEnforcesMaxPixelsOnSharedCanvas(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 100 100\n" +
		"%%EndComments\n" +
		"%%Page: portrait 1\n" +
		"%%PageBoundingBox: 0 0 20 40\n" +
		"newpath 0 0 moveto 20 0 lineto 20 40 lineto 0 40 lineto closepath 1 0 0 setrgbcolor fill\n" +
		"showpage\n" +
		"%%Page: landscape 2\n" +
		"%%PageBoundingBox: 0 0 40 20\n" +
		"newpath 0 0 moveto 40 0 lineto 40 20 lineto 0 20 lineto closepath 0 0 1 setrgbcolor fill\n" +
		"showpage\n%%EOF\n")

	// Each delivered page is 20x20, but the shared interpreter canvas must
	// cover the 100x100 document bounding box at the maximum page-local scale.
	options := Options{Width: 20, Height: 20, MaxPixels: 10000}
	pages, _, err := RenderPages(source, options)
	if err != nil {
		t.Fatalf("RenderPages at exact shared-canvas pixel limit: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("RenderPages returned %d pages; want 2", len(pages))
	}
	for index, page := range pages {
		if got := page.Bounds().Size(); got != image.Pt(20, 20) {
			t.Errorf("page %d dimensions = %v; want 20x20", index+1, got)
		}
	}

	options.MaxPixels = 9999
	if _, _, err := RenderPages(source, options); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Fatalf("RenderPages below shared-canvas pixel limit error = %v; want raster.ErrImageTooLarge", err)
	}
}

func TestRenderPDFPagesKeepImageXObjectsPageLocalAcrossShowPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%BoundingBox: 0 0 2 2
2 2 8 [1 0 0 -1 0 2] <ffffffff> image
showpage
2 2 8 [1 0 0 -1 0 2] <00000000> image
showpage
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with page-local images: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", info.Pages)
	}

	pdf := output.Bytes()
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return pdf[start : start+end]
	}
	imageSamples := func(pageObject int) []byte {
		t.Helper()
		page := objectBody(pageObject)
		resourceAt := bytes.Index(page, []byte("/XObject << /Im1 "))
		if resourceAt < 0 {
			t.Fatalf("page object %d has no page-local /Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, scanErr := fmt.Sscanf(string(page[resourceAt:]), "/XObject << /Im1 %d 0 R", &imageObject); scanErr != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, scanErr)
		}
		body := objectBody(imageObject)
		if !bytes.Contains(body, []byte("/Subtype /Image")) ||
			!bytes.Contains(body, []byte("/ColorSpace /DeviceGray")) ||
			!bytes.Contains(body, []byte("/Width 2 /Height 2")) {
			t.Fatalf("page %d image object %d has unexpected dictionary: %s", pageObject, imageObject, body)
		}
		lengthAt := bytes.Index(body, []byte("/Length "))
		if lengthAt < 0 {
			t.Fatalf("image object %d has no stream length", imageObject)
		}
		var streamLength int
		if _, scanErr := fmt.Sscanf(string(body[lengthAt:]), "/Length %d", &streamLength); scanErr != nil || streamLength < 0 {
			t.Fatalf("parse image object %d stream length: length=%d err=%v", imageObject, streamLength, scanErr)
		}
		streamAt := bytes.Index(body, []byte("stream\n"))
		if streamAt < 0 {
			t.Fatalf("image object %d has no stream", imageObject)
		}
		streamAt += len("stream\n")
		if streamLength > len(body)-streamAt {
			t.Fatalf("image object %d stream length %d exceeds object body", imageObject, streamLength)
		}
		reader, readErr := zlib.NewReader(bytes.NewReader(body[streamAt : streamAt+streamLength]))
		if readErr != nil {
			t.Fatalf("open image object %d Flate stream: %v", imageObject, readErr)
		}
		samples, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("decode image object %d samples: %v", imageObject, readErr)
		}
		if closeErr != nil {
			t.Fatalf("close image object %d stream: %v", imageObject, closeErr)
		}
		return samples
	}

	firstSamples := imageSamples(3)
	secondSamples := imageSamples(5)
	if !bytes.Equal(firstSamples, []byte{255, 255, 255, 255}) {
		t.Errorf("first page PDF image samples = %v; want four white grayscale samples", firstSamples)
	}
	if !bytes.Equal(secondSamples, []byte{0, 0, 0, 0}) {
		t.Errorf("second page PDF image samples = %v; want four black grayscale samples", secondSamples)
	}
	if bytes.Equal(firstSamples, secondSamples) {
		t.Fatal("PDF pages unexpectedly share identical image samples for different source images")
	}
}

func BenchmarkResizePageRegionScenarios(b *testing.B) {
	benchmarks := []struct {
		name   string
		source image.Point
		region image.Rectangle
		target image.Point
	}{
		{
			name:   "full_downsample",
			source: image.Pt(2048, 2048),
			region: image.Rect(0, 0, 2048, 2048),
			target: image.Pt(1024, 1024),
		},
		{
			name:   "offset_crop_downsample",
			source: image.Pt(2048, 2048),
			region: image.Rect(256, 192, 1792, 1728),
			target: image.Pt(768, 768),
		},
		{
			name:   "fractional_ratio_upscale",
			source: image.Pt(640, 480),
			region: image.Rect(37, 29, 603, 451),
			target: image.Pt(1131, 843),
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			source, err := raster.NewSurface(benchmark.source.X, benchmark.source.Y)
			if err != nil {
				b.Fatal(err)
			}
			pixels := source.RGBA().Pix
			for i := 0; i < len(pixels); i += 4 {
				pixels[i] = uint8(i)
				pixels[i+1] = uint8(i >> 3)
				pixels[i+2] = uint8(i >> 5)
				pixels[i+3] = 255
			}

			b.SetBytes(int64(benchmark.target.X) * int64(benchmark.target.Y) * 4)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := resizePageRegion(source, benchmark.region, benchmark.target, raster.DefaultMaxPixels); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}



func TestSVGImageResourcesPreservePartialAlphaAcrossPageDocuments(t *testing.T) {
	renderPage := func(sample color.NRGBA) ([]byte, color.NRGBA, color.NRGBA) {
		t.Helper()
		pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
		pixels.Set(0, 0, sample)
		operation := graphics.ImageOperation{
			Pixels: pixels,
			Matrix: graphics.Matrix{A: 1, D: 1},
		}
		svg, err := renderSVGDocumentWithViewport(
			[]paintEvent{{sequence: 1, image: &operation}}, 1, 1, "", 1,
		)
		if err != nil {
			t.Fatalf("render SVG image resource: %v", err)
		}
		if err := xml.Unmarshal(svg, new(struct{})); err != nil {
			t.Fatalf("SVG document is not well-formed XML: %v", err)
		}

		const marker = `href="data:image/png;base64,`
		start := strings.Index(string(svg), marker)
		if start < 0 {
			t.Fatalf("SVG has no embedded PNG image: %s", svg)
		}
		start += len(marker)
		end := strings.IndexByte(string(svg[start:]), '"')
		if end < 0 {
			t.Fatalf("SVG embedded PNG data URI is unterminated: %s", svg)
		}
		payload, err := base64.StdEncoding.DecodeString(string(svg[start : start+end]))
		if err != nil {
			t.Fatalf("decode SVG embedded PNG data URI: %v", err)
		}
		embedded, err := png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG embedded PNG: %v", err)
		}
		if got := embedded.Bounds().Size(); got != (image.Point{X: 1, Y: 1}) {
			t.Fatalf("embedded PNG size = %v; want 1x1", got)
		}
		got := color.NRGBAModel.Convert(embedded.At(0, 0)).(color.NRGBA)
		// Compare against the same PNG encode/decode path applied directly to
		// the source image. Converting a premultiplied RGBA pixel to NRGBA
		// exposes a 16-bit unpremultiplication result, while PNG stores 8-bit
		// channels and may round that result by one or more channel values.
		var sourcePNG bytes.Buffer
		if err := png.Encode(&sourcePNG, pixels); err != nil {
			t.Fatalf("encode source image PNG baseline: %v", err)
		}
		sourceImage, err := png.Decode(bytes.NewReader(sourcePNG.Bytes()))
		if err != nil {
			t.Fatalf("decode source image PNG baseline: %v", err)
		}
		want := color.NRGBAModel.Convert(sourceImage.At(0, 0)).(color.NRGBA)
		return payload, got, want
	}

	first := color.NRGBA{R: 220, G: 90, B: 30, A: 128}
	second := color.NRGBA{R: 20, G: 170, B: 230, A: 64}
	firstPayload, firstGot, firstWant := renderPage(first)
	secondPayload, secondGot, secondWant := renderPage(second)

	if firstGot != firstWant {
		t.Errorf("first page embedded pixel = %+v; want source image RGBA %+v", firstGot, firstWant)
	}
	if secondGot != secondWant {
		t.Errorf("second page embedded pixel = %+v; want source image RGBA %+v", secondGot, secondWant)
	}
	if bytes.Equal(firstPayload, secondPayload) {
		t.Fatal("different page-local RGBA image samples produced identical embedded PNG resources")
	}
}


func TestVectorBackendsPreserveOverlappingPartialAlphaImagePaintOrderPerPage(t *testing.T) {
	pageSamples := [2][2]color.NRGBA{
		{{R: 230, G: 40, B: 20, A: 128}, {R: 20, G: 80, B: 240, A: 96}},
		{{R: 30, G: 210, B: 70, A: 160}, {R: 230, G: 190, B: 15, A: 64}},
	}
	for pageIndex, samples := range pageSamples {
		operations := make([]graphics.ImageOperation, len(samples))
		events := make([]paintEvent, len(samples))
		want := make([]color.NRGBA, len(samples))
		for index, sample := range samples {
			pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
			pixels.Set(0, 0, sample)
			want[index] = color.NRGBAModel.Convert(pixels.At(0, 0)).(color.NRGBA)
			operations[index] = graphics.ImageOperation{
				Pixels: pixels,
				Matrix: graphics.Matrix{A: 1, D: 1, TX: 0.25, TY: 0.25},
			}
			events[index] = paintEvent{sequence: uint64(index + 1), image: &operations[index]}
		}

		svg, err := renderSVGDocumentWithViewport(events, 1, 1, "", 1)
		if err != nil {
			t.Fatalf("page %d render SVG: %v", pageIndex+1, err)
		}
		decoder := xml.NewDecoder(bytes.NewReader(svg))
		var svgSamples []color.NRGBA
		for {
			token, tokenErr := decoder.Token()
			if tokenErr == io.EOF {
				break
			}
			if tokenErr != nil {
				t.Fatalf("page %d decode SVG: %v", pageIndex+1, tokenErr)
			}
			element, ok := token.(xml.StartElement)
			if !ok || element.Name.Local != "image" {
				continue
			}
			var href string
			for _, attribute := range element.Attr {
				if attribute.Name.Local == "href" {
					href = attribute.Value
					break
				}
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(href, prefix) {
				t.Fatalf("page %d SVG image href = %q; want embedded PNG", pageIndex+1, href)
			}
			payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
			if decodeErr != nil {
				t.Fatalf("page %d decode SVG image: %v", pageIndex+1, decodeErr)
			}
			embedded, decodeErr := png.Decode(bytes.NewReader(payload))
			if decodeErr != nil {
				t.Fatalf("page %d decode embedded PNG: %v", pageIndex+1, decodeErr)
			}
			svgSamples = append(svgSamples, color.NRGBAModel.Convert(embedded.At(0, 0)).(color.NRGBA))
		}
		if len(svgSamples) != len(want) {
			t.Fatalf("page %d SVG image count = %d; want %d", pageIndex+1, len(svgSamples), len(want))
		}
		for index := range want {
			if svgSamples[index] != want[index] {
				t.Errorf("page %d SVG image %d = %+v; want %+v in paint order", pageIndex+1, index, svgSamples[index], want[index])
			}
		}

		content, _, resources, err := pdfContentOrderedWithImages(events, 1, 1, 1, 1)
		if err != nil {
			t.Fatalf("page %d build PDF image resources: %v", pageIndex+1, err)
		}
		if len(resources) != len(want) {
			t.Fatalf("page %d PDF image resources = %d; want %d", pageIndex+1, len(resources), len(want))
		}
		paintOne := bytes.Index(content, []byte("/Im1 Do"))
		paintTwo := bytes.Index(content, []byte("/Im2 Do"))
		if paintOne < 0 || paintTwo <= paintOne {
			t.Fatalf("page %d PDF image paint order = %q; want Im1 then Im2", pageIndex+1, content)
		}
		for index, expected := range want {
			if !bytes.Equal(resources[index].RGB, []byte{expected.R, expected.G, expected.B}) {
				t.Errorf("page %d PDF image %d RGB = %v; want [%d %d %d]", pageIndex+1, index, resources[index].RGB, expected.R, expected.G, expected.B)
			}
			if !bytes.Equal(resources[index].Alpha, []byte{expected.A}) {
				t.Errorf("page %d PDF image %d alpha = %v; want [%d]", pageIndex+1, index, resources[index].Alpha, expected.A)
			}
		}
	}
}

func TestSVGAndPDFImageResourcesPreserveMultiplePartialAlphaSamples(t *testing.T) {
	samples := []color.NRGBA{
		{R: 230, G: 70, B: 15, A: 128},
		{R: 25, G: 160, B: 215, A: 64},
	}
	operations := make([]graphics.ImageOperation, len(samples))
	events := make([]paintEvent, len(samples))
	wantSamples := make([]color.NRGBA, len(samples))
	for index, sample := range samples {
		pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
		pixels.Set(0, 0, sample)
		wantSamples[index] = color.NRGBAModel.Convert(pixels.At(0, 0)).(color.NRGBA)
		operations[index] = graphics.ImageOperation{
			Pixels: pixels,
			Matrix: graphics.Matrix{A: 1, D: 1, TX: float64(index)},
		}
		events[index] = paintEvent{sequence: uint64(index + 1), image: &operations[index]}
	}

	svg, err := renderSVGDocumentWithViewport(events, 2, 1, "", 1)
	if err != nil {
		t.Fatalf("render SVG image resources: %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svg))
	var svgSamples []color.NRGBA
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		var href string
		for _, attribute := range element.Attr {
			if attribute.Name.Local == "href" {
				href = attribute.Value
				break
			}
		}
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(href, prefix) {
			t.Fatalf("SVG image href = %q; want embedded PNG", href)
		}
		payload, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
		if decodeErr != nil {
			t.Fatalf("decode SVG PNG data URI: %v", decodeErr)
		}
		embedded, decodeErr := png.Decode(bytes.NewReader(payload))
		if decodeErr != nil {
			t.Fatalf("decode embedded SVG PNG: %v", decodeErr)
		}
		svgSamples = append(svgSamples, color.NRGBAModel.Convert(embedded.At(0, 0)).(color.NRGBA))
	}
	if len(svgSamples) != len(samples) {
		t.Fatalf("SVG image count = %d; want %d", len(svgSamples), len(samples))
	}
	for index, want := range wantSamples {
		if svgSamples[index] != want {
			t.Errorf("SVG image %d sample = %+v; want %+v", index, svgSamples[index], want)
		}
	}

	_, _, resources, err := pdfContentOrderedWithImages(events, 2, 1, 2, 1)
	if err != nil {
		t.Fatalf("build PDF image resources: %v", err)
	}
	if len(resources) != len(samples) {
		t.Fatalf("PDF image resource count = %d; want %d", len(resources), len(samples))
	}
	for index, want := range wantSamples {
		resource := resources[index]
		if !bytes.Equal(resource.RGB, []byte{want.R, want.G, want.B}) {
			t.Errorf("PDF image %d RGB = %v; want [%d %d %d]", index, resource.RGB, want.R, want.G, want.B)
		}
		if !bytes.Equal(resource.Alpha, []byte{want.A}) {
			t.Errorf("PDF image %d alpha = %v; want [%d]", index, resource.Alpha, want.A)
		}
	}
}


func TestRenderEPSLevelTwoRGBProcedureImageAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 1 1\n" +
		"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceRGB put dup /DataSource { <00ff80> } put " +
		"dup /Decode [1 0 0 1 0.25 0.75] put image\n%%EOF\n")
	want := color.RGBA{R: 255, G: 255, B: 128, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG(procedure-backed Level 2 image): %v", err) }
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	if got := color.RGBAModel.Convert(decodedPNG.At(0, 0)).(color.RGBA); got != want { t.Fatalf("PNG pixel = %+v; want %+v", got, want) }

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{}); err != nil { t.Fatalf("RenderJPEG(procedure-backed Level 2 image): %v", err) }
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil { t.Fatalf("decode JPEG: %v", err) }
	gotJPEG := color.RGBAModel.Convert(decodedJPEG.At(0, 0)).(color.RGBA)
	for channel, pair := range [][2]uint8{{gotJPEG.R, want.R}, {gotJPEG.G, want.G}, {gotJPEG.B, want.B}} {
		delta := int(pair[0]) - int(pair[1])
		if delta < -5 || delta > 5 { t.Errorf("JPEG channel %d = %d; want %d ±5", channel, pair[0], pair[1]) }
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG(procedure-backed Level 2 image): %v", err) }
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF { break }
		if tokenErr != nil { t.Fatalf("decode SVG XML: %v", tokenErr) }
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" { continue }
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" { continue }
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) { t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value) }
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil { t.Fatalf("decode SVG embedded PNG data URI: %v", err) }
			break
		}
		if embeddedPNG != nil { break }
	}
	if embeddedPNG == nil { t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String()) }
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	if got := color.RGBAModel.Convert(svgImage.At(0, 0)).(color.RGBA); got != want { t.Fatalf("SVG embedded pixel = %+v; want %+v", got, want) }

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF(procedure-backed Level 2 image): %v", err) }
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 { t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples)) }
	if !bytes.Equal(pdfSamples[0], []byte{255, 255, 128}) { t.Fatalf("PDF decoded RGB samples = %v; want [255 255 128]", pdfSamples[0]) }
}

func TestRenderEPSLevelTwoRGBImageDecodeAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 1 1\n" +
		"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceRGB put dup /DataSource <00ff80> put " +
		"dup /Decode [1 0 0 1 0.25 0.75] put image\n%%EOF\n")
	want := color.RGBA{R: 255, G: 255, B: 128, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG(Level 2 Decode image): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	if got := color.RGBAModel.Convert(decodedPNG.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("PNG decoded pixel = %+v; want %+v", got, want)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG(Level 2 Decode image): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF { break }
		if tokenErr != nil { t.Fatalf("decode SVG XML: %v", tokenErr) }
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" { continue }
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" { continue }
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) { t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value) }
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil { t.Fatalf("decode SVG embedded PNG data URI: %v", err) }
			break
		}
		if embeddedPNG != nil { break }
	}
	if embeddedPNG == nil { t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String()) }
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	if got := color.RGBAModel.Convert(svgImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("SVG embedded pixel = %+v; want %+v", got, want)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF(Level 2 Decode image): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 { t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples)) }
	if !bytes.Equal(pdfSamples[0], []byte{255, 255, 128}) {
		t.Fatalf("PDF decoded RGB samples = %v; want [255 255 128]", pdfSamples[0])
	}
}

// xshow, yshow and xyshow must retain each glyph's independently displaced
// origin when a real EPS program is serialized by both vector backends.
func TestRenderVectorBackendsPreserveArrayShowGlyphOrigins(t *testing.T) {
	tests := []struct {
		name       string
		operator   string
		array      string
		svgSecond  string
		pdfSecond  string
	}{
		{
			name: "xshow", operator: "xshow", array: "[2 3]",
			svgSecond: "matrix(0.010000000 0.000000000 -0.000000000 0.010000000 18.670000000 80.000000000)",
			pdfSecond: "18.670000 80.000000 Tm",
		},
		{
			name: "yshow", operator: "yshow", array: "[2 3]",
			svgSecond: "matrix(0.010000000 0.000000000 -0.000000000 0.010000000 16.670000000 78.000000000)",
			pdfSecond: "16.670000 78.000000 Tm",
		},
		{
			name: "xyshow", operator: "xyshow", array: "[2 1 3 2]",
			svgSecond: "matrix(0.010000000 0.000000000 -0.000000000 0.010000000 18.670000000 79.000000000)",
			pdfSecond: "18.670000 79.000000 Tm",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
				"/Helvetica findfont 10 scalefont setfont 10 20 moveto (AB) " +
				test.array + " " + test.operator + "\n%%EOF\n")

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG %s: %v", test.operator, err)
			}
			svg := svgOutput.String()
			if got := strings.Count(svg, "<text "); got != 2 {
				t.Fatalf("SVG glyph count = %d; want 2: %s", got, svg)
			}
			for _, glyph := range []string{">A</text>", ">B</text>"} {
				if !strings.Contains(svg, glyph) {
					t.Errorf("SVG missing glyph %q: %s", glyph, svg)
				}
			}
			if !strings.Contains(svg, test.svgSecond) {
				t.Errorf("SVG %s second glyph origin missing %q: %s", test.operator, test.svgSecond, svg)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF %s: %v", test.operator, err)
			}
			pdf := pdfOutput.String()
			if got := strings.Count(pdf, " Tm\n"); got != 2 {
				t.Fatalf("PDF text matrix count = %d; want 2: %s", got, pdf)
			}
			for _, glyph := range []string{"<41> Tj", "<42> Tj"} {
				if !strings.Contains(pdf, glyph) {
					t.Errorf("PDF missing glyph %q: %s", glyph, pdf)
				}
			}
			if !strings.Contains(pdf, test.pdfSecond) {
				t.Errorf("PDF %s second glyph origin missing %q: %s", test.operator, test.pdfSecond, pdf)
			}
		})
	}
}

// Array-show displacements are specified in user space and must pass through
// a reflected/sheared CTM before both vector backends serialize glyph origins.
func TestRenderVectorBackendsPreserveArrayShowOriginsUnderReflectedShearedCTM(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		array     string
		svgSecond string
		pdfSecond string
	}{
		{
			name: "xshow", operator: "xshow", array: "[3 4]",
			svgSecond: "matrix(-0.020000000 -0.005000000 -0.002500000 0.030000000 5.660000000 25.165000000)",
			pdfSecond: "-0.020000 -0.005000 0.002500 -0.030000 5.660000 25.165000 Tm",
		},
		{
			name: "yshow", operator: "yshow", array: "[3 4]",
			svgSecond: "matrix(-0.020000000 -0.005000000 -0.002500000 0.030000000 12.410000000 17.665000000)",
			pdfSecond: "-0.020000 -0.005000 0.002500 -0.030000 12.410000 17.665000 Tm",
		},
		{
			name: "xyshow", operator: "xyshow", array: "[3 2 4 1]",
			svgSecond: "matrix(-0.020000000 -0.005000000 -0.002500000 0.030000000 6.160000000 19.165000000)",
			pdfSecond: "-0.020000 -0.005000 0.002500 -0.030000 6.160000 19.165000 Tm",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
				"[-2 0.5 0.25 3 40 5] concat " +
				"/Helvetica findfont 10 scalefont setfont " +
				"10 20 moveto (AB) " + test.array + " " + test.operator + "\n%%EOF\n")

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG %s with reflected/sheared CTM: %v", test.operator, err)
			}
			svg := svgOutput.String()
			if got := strings.Count(svg, "<text "); got != 2 {
				t.Fatalf("SVG glyph count = %d; want 2: %s", got, svg)
			}
			if !strings.Contains(svg, test.svgSecond) {
				t.Errorf("SVG %s second glyph transform missing %q: %s", test.operator, test.svgSecond, svg)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF %s with reflected/sheared CTM: %v", test.operator, err)
			}
			pdf := pdfOutput.String()
			if got := strings.Count(pdf, " Tm\n"); got != 2 {
				t.Fatalf("PDF text matrix count = %d; want 2: %s", got, pdf)
			}
			if !strings.Contains(pdf, test.pdfSecond) {
				t.Errorf("PDF %s second glyph matrix missing %q: %s", test.operator, test.pdfSecond, pdf)
			}
		})
	}
}

// The raster backend must paint each array-show glyph at its displaced
// origin too; vector-only serialization checks do not cover this path.
func TestRenderPNGPreservesArrayShowGlyphDisplacements(t *testing.T) {
	tests := []struct {
		name         string
		operator     string
		array        string
		secondMinX   int
		secondMaxX   int
	}{
		{name: "xshow", operator: "xshow", array: "[2 3]", secondMinX: 18, secondMaxX: 27},
		{name: "yshow", operator: "yshow", array: "[2 3]", secondMinX: 16, secondMaxX: 25},
		{name: "xyshow", operator: "xyshow", array: "[2 1 3 2]", secondMinX: 18, secondMaxX: 27},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n" +
				"/Helvetica findfont 10 scalefont setfont 10 20 moveto (AB) " +
				test.array + " " + test.operator + "\n%%EOF\n")
			surface, _, err := Render(source, Options{})
			if err != nil {
				t.Fatalf("Render %s: %v", test.operator, err)
			}

			countInk := func(minX, maxX, minY, maxY int) int {
				count := 0
				for y := minY; y < maxY; y++ {
					for x := minX; x < maxX; x++ {
						if surface.RGBA().RGBAAt(x, y).A != 0 {
							count++
						}
					}
				}
				return count
			}
			// PostScript user space has a bottom-left origin; raster pixels have a top-left origin.
			// Baseline y=20 on this 100-point page maps near image row 80.
			if got := countInk(9, 17, 68, 84); got == 0 {
				t.Fatalf("first glyph produced no raster ink near its original origin")
			}
			if got := countInk(test.secondMinX, test.secondMaxX, 68, 84); got == 0 {
				t.Fatalf("second glyph produced no raster ink in displaced region [%d,%d)", test.secondMinX, test.secondMaxX)
			}
		})
	}
}


// Raster output must distinguish an accented glyph from its unaccented base.
func TestRenderEPSAccentedGlyphRasterizesDiacritic(t *testing.T) {
	renderGlyph := func(glyphName string) *raster.Surface {
		t.Helper()
		source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 40 40\n" +
			"/Helvetica findfont dup /Encoding get dup 65 /" + glyphName + " put pop " +
			"10 scalefont setfont 8 8 moveto (A) show\n%%EOF\n")
		surface, _, err := Render(source, Options{})
		if err != nil {
			t.Fatalf("Render %s: %v", glyphName, err)
		}
		return surface
	}
	countInk := func(surface *raster.Surface) int {
		count := 0
		pix := surface.RGBA().Pix
		for i := 3; i < len(pix); i += 4 {
			if pix[i] != 0 {
				count++
			}
		}
		return count
	}
	baseInk, accentedInk := countInk(renderGlyph("A")), countInk(renderGlyph("Aacute"))
	if accentedInk <= baseInk {
		t.Fatalf("Aacute raster ink = %d pixels; want more than base A (%d)", accentedInk, baseInk)
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}


func TestRenderJPEGPagesCompositeTransparencyIndependently(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: 1 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: 2 2
0 0 1 setrgbcolor
2 2 false [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	options := Options{Width: 64, Height: 64}
	background := color.RGBA{R: 17, G: 211, B: 73, A: 255}

	pngPages, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	jpegPages, jpegInfo, err := RenderJPEGPages(source, 100, background, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(pngPages) != 2 || len(jpegPages) != 2 || pngInfo.Pages != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("page counts: PNG=%d/%d JPEG=%d/%d; want two pages each",
			len(pngPages), pngInfo.Pages, len(jpegPages), jpegInfo.Pages)
	}

	// Sample well inside each of the four mask cells. Staying away from the
	// cell edges avoids making JPEG chroma-subsampling artifacts part of this
	// alpha-compositing contract.
	samplePoints := []image.Point{{X: 16, Y: 16}, {X: 48, Y: 16}, {X: 16, Y: 48}, {X: 48, Y: 48}}
	for pageIndex := range pngPages {
		pngImage, decodeErr := png.Decode(bytes.NewReader(pngPages[pageIndex]))
		if decodeErr != nil {
			t.Fatalf("decode PNG page %d: %v", pageIndex+1, decodeErr)
		}
		jpegImage, decodeErr := jpeg.Decode(bytes.NewReader(jpegPages[pageIndex]))
		if decodeErr != nil {
			t.Fatalf("decode JPEG page %d: %v", pageIndex+1, decodeErr)
		}
		if pngImage.Bounds().Size() != (image.Point{X: 64, Y: 64}) ||
			jpegImage.Bounds().Size() != (image.Point{X: 64, Y: 64}) {
			t.Fatalf("page %d dimensions: PNG=%v JPEG=%v; want 64x64",
				pageIndex+1, pngImage.Bounds().Size(), jpegImage.Bounds().Size())
		}

		opaqueSamples, transparentSamples := 0, 0
		for _, point := range samplePoints {
			r, g, b, a := pngImage.At(point.X, point.Y).RGBA()
			if a == 0 {
				transparentSamples++
			}
			if a == 0xffff {
				opaqueSamples++
			}

			br, bg, bb, ba := background.RGBA()
			if ba != 0xffff {
				t.Fatalf("test background alpha = %d; want opaque", ba)
			}
			composite := func(foreground, backdrop uint32) uint8 {
				value := foreground + backdrop*(0xffff-a)/0xffff
				return uint8((value + 128) / 257)
			}
			want := color.RGBA{
				R: composite(r, br),
				G: composite(g, bg),
				B: composite(b, bb),
				A: 255,
			}
			got := color.RGBAModel.Convert(jpegImage.At(point.X, point.Y)).(color.RGBA)
			if got.A != 255 || absInt(int(got.R)-int(want.R)) > 18 ||
				absInt(int(got.G)-int(want.G)) > 18 || absInt(int(got.B)-int(want.B)) > 18 {
				t.Errorf("page %d JPEG pixel (%d,%d) = %+v; want alpha-composited PNG sample near %+v",
					pageIndex+1, point.X, point.Y, got, want)
			}
		}
		if opaqueSamples == 0 || transparentSamples == 0 {
			t.Errorf("page %d PNG samples: opaque=%d transparent=%d; want both",
				pageIndex+1, opaqueSamples, transparentSamples)
		}
	}
}


func TestRenderArrayShowGlyphsPreservePaintOrderAcrossPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 100
%%Page: 1 1
newpath 1 1 moveto 5 1 lineto stroke
/Helvetica findfont 10 scalefont setfont
10 20 moveto (AB) [2 3] xshow
newpath 1 5 moveto 5 5 lineto stroke
showpage
%%Page: 2 2
newpath 2 2 moveto 6 2 lineto stroke
/Courier findfont 10 scalefont setfont
10 30 moveto (CD) [2 3] yshow
newpath 2 6 moveto 6 6 lineto stroke
showpage
%%EOF
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 || svgInfo.Pages != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for pageIndex, page := range svgPages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Fatalf("SVG page %d is not well-formed XML: %v", pageIndex+1, err)
		}
	}
	for pageIndex, expected := range []struct {
		firstGlyph  string
		secondGlyph string
	}{
		{firstGlyph: ">A</text>", secondGlyph: ">B</text>"},
		{firstGlyph: ">C</text>", secondGlyph: ">D</text>"},
	} {
		svg := string(svgPages[pageIndex])
		firstPath := strings.Index(svg, "<path")
		firstGlyph := strings.Index(svg, expected.firstGlyph)
		secondGlyph := strings.Index(svg, expected.secondGlyph)
		lastPath := strings.LastIndex(svg, "<path")
		if firstPath < 0 || firstGlyph <= firstPath || secondGlyph <= firstGlyph || lastPath <= secondGlyph {
			t.Errorf("SVG page %d array-show paint order is incorrect: path=%d glyph1=%d glyph2=%d finalPath=%d; %s",
				pageIndex+1, firstPath, firstGlyph, secondGlyph, lastPath, svg)
		}
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.String()
	ordered := []string{
		" m\n", "<41> Tj", "<42> Tj", " m\n",
		" m\n", "<43> Tj", "<44> Tj", " m\n",
	}
	offset := 0
	for _, marker := range ordered {
		index := strings.Index(pdf[offset:], marker)
		if index < 0 {
			t.Fatalf("PDF array-show paint-order marker %q missing after byte %d: %s", marker, offset, pdf)
		}
		offset += index + len(marker)
	}
}


func TestRenderEPSLevelTwoGrayProcedureImageAcrossBackends(t *testing.T) {
	// ImageMatrix maps user coordinates to image samples. Identity maps this
	// two-unit page to both pixels; a horizontal scale of two would cover only
	// the first page unit and leave the second expected sample outside the image.
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 2 1\n" +
		"8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 1] put " +
		"dup /ColorSpace /DeviceGray put dup /DataSource { <20c0> } put " +
		"dup /Decode [0 1] put image\n%%EOF\n")
	want := []uint8{32, 192}
	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderPNG(DeviceGray procedure image): %v", err) }
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	for x, gray := range want {
		got := color.RGBAModel.Convert(decodedPNG.At(x, 0)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) { t.Errorf("PNG pixel %d = %+v; want gray %d", x, got, gray) }
	}
	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderJPEG(DeviceGray procedure image): %v", err) }
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil { t.Fatalf("decode JPEG: %v", err) }
	for x, gray := range want {
		got := color.RGBAModel.Convert(decodedJPEG.At(x, 0)).(color.RGBA)
		for channel, value := range []uint8{got.R, got.G, got.B} {
			if delta := absInt(int(value)-int(gray)); delta > 8 { t.Errorf("JPEG pixel %d channel %d = %d; want %d ±8", x, channel, value, gray) }
		}
	}
	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderSVG(DeviceGray procedure image): %v", err) }
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF { break }
		if tokenErr != nil { t.Fatalf("decode SVG XML: %v", tokenErr) }
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" { continue }
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" { continue }
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) { t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value) }
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil { t.Fatalf("decode SVG embedded PNG data URI: %v", err) }
			break
		}
		if embeddedPNG != nil { break }
	}
	if embeddedPNG == nil { t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String()) }
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	for x, gray := range want {
		got := color.RGBAModel.Convert(svgImage.At(x, 0)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) { t.Errorf("SVG embedded pixel %d = %+v; want gray %d", x, got, gray) }
	}
	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderPDF(DeviceGray procedure image): %v", err) }
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(pdfSamples) != 1 { t.Fatalf("PDF DeviceGray image stream count = %d; want 1", len(pdfSamples)) }
	if !bytes.Equal(pdfSamples[0], want) { t.Fatalf("PDF decoded gray samples = %v; want %v", pdfSamples[0], want) }
}


func TestRenderEPSLevelTwoGrayDecodeInversionAcrossVectorBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 2 1\n" +
		"8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 1] put " +
		"dup /ColorSpace /DeviceGray put dup /DataSource <20c0> put " +
		"dup /Decode [1 0] put image\n%%EOF\n")
	want := []uint8{223, 63}
	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderPNG(inverted DeviceGray Decode): %v", err) }
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	for x, gray := range want {
		got := color.RGBAModel.Convert(decodedPNG.At(x, 0)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) { t.Errorf("PNG pixel %d = %+v; want inverted gray %d", x, got, gray) }
	}
	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderSVG(inverted DeviceGray Decode): %v", err) }
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF { break }
		if tokenErr != nil { t.Fatalf("decode SVG XML: %v", tokenErr) }
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" { continue }
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" { continue }
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) { t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value) }
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil { t.Fatalf("decode SVG embedded PNG data URI: %v", err) }
			break
		}
		if embeddedPNG != nil { break }
	}
	if embeddedPNG == nil { t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String()) }
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	for x, gray := range want {
		got := color.RGBAModel.Convert(svgImage.At(x, 0)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) { t.Errorf("SVG embedded pixel %d = %+v; want inverted gray %d", x, got, gray) }
	}
	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 2, Height: 1}); err != nil { t.Fatalf("RenderPDF(inverted DeviceGray Decode): %v", err) }
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(pdfSamples) != 1 { t.Fatalf("PDF DeviceGray image stream count = %d; want 1", len(pdfSamples)) }
	if !bytes.Equal(pdfSamples[0], []byte(want)) { t.Fatalf("PDF decoded gray samples = %v; want %v", pdfSamples[0], want) }
}


// Packed sub-byte DeviceGray samples use a fresh byte-aligned scanline for
// each row, and Decode maps the normalized sample range into a fractional
// gray interval consistently across raster and vector/document backends.
func TestRenderEPSLevelTwoPackedGrayDecodeAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 3 2\n" +
		"8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put " +
		"dup /BitsPerComponent 2 put dup /ImageMatrix [1 0 0 -1 0 2] put " +
		"dup /ColorSpace /DeviceGray put dup /DataSource <18e4> put " +
		"dup /Decode [0.25 0.75] put image\n%%EOF\n")
	want := []uint8{64, 106, 149, 191, 149, 106}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{Width: 3, Height: 2}); err != nil {
		t.Fatalf("RenderPNG(packed DeviceGray Decode): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for i, gray := range want {
		got := color.RGBAModel.Convert(decodedPNG.At(i%3, i/3)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) {
			t.Errorf("PNG pixel (%d,%d) = %+v; want gray %d", i%3, i/3, got, gray)
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{Width: 3, Height: 2}); err != nil {
		t.Fatalf("RenderJPEG(packed DeviceGray Decode): %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	for i, gray := range want {
		got := color.RGBAModel.Convert(decodedJPEG.At(i%3, i/3)).(color.RGBA)
		for channel, value := range []uint8{got.R, got.G, got.B} {
			if delta := absInt(int(value) - int(gray)); delta > 12 {
				t.Errorf("JPEG pixel (%d,%d) channel %d = %d; want gray %d ±12", i%3, i/3, channel, value, gray)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{Width: 3, Height: 2}); err != nil {
		t.Fatalf("RenderSVG(packed DeviceGray Decode): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	for i, gray := range want {
		got := color.RGBAModel.Convert(svgImage.At(i%3, i/3)).(color.RGBA)
		if got != (color.RGBA{R: gray, G: gray, B: gray, A: 255}) {
			t.Errorf("SVG pixel (%d,%d) = %+v; want gray %d", i%3, i/3, got, gray)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 3, Height: 2}); err != nil {
		t.Fatalf("RenderPDF(packed DeviceGray Decode): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceGray image stream count = %d; want 1", len(pdfSamples))
	}
	if !bytes.Equal(pdfSamples[0], want) {
		t.Fatalf("PDF decoded DeviceGray samples = %v; want %v", pdfSamples[0], want)
	}
}


// Packed sub-byte DeviceRGB samples are interleaved per pixel, while each
// scanline is independently byte-aligned. Per-component fractional Decode
// pairs must survive raster, SVG, JPEG, and PDF output.
func TestRenderEPSLevelTwoPackedRGBDecodeAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 2 2\n" +
		"8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put " +
		"dup /BitsPerComponent 2 put dup /ImageMatrix [1 0 0 -1 0 2] put " +
		"dup /ColorSpace /DeviceRGB put dup /DataSource <1b90c6c0> put " +
		"dup /Decode [0.1 0.9 0.2 0.8 0.3 0.7] put image\n%%EOF\n")
	want := []color.RGBA{
		{R: 26, G: 102, B: 145, A: 255},
		{R: 230, G: 153, B: 111, A: 255},
		{R: 230, G: 51, B: 111, A: 255},
		{R: 162, G: 204, B: 77, A: 255},
	}
	samplePoints := []image.Point{{X: 16, Y: 16}, {X: 48, Y: 16}, {X: 16, Y: 48}, {X: 48, Y: 48}}
	options := Options{Width: 64, Height: 64}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, options); err != nil {
		t.Fatalf("RenderPNG(packed DeviceRGB Decode): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for index, point := range samplePoints {
		if got := color.RGBAModel.Convert(decodedPNG.At(point.X, point.Y)).(color.RGBA); got != want[index] {
			t.Errorf("PNG pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, want[index])
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, options); err != nil {
		t.Fatalf("RenderJPEG(packed DeviceRGB Decode): %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	for index, point := range samplePoints {
		got := color.RGBAModel.Convert(decodedJPEG.At(point.X, point.Y)).(color.RGBA)
		for channel, pair := range [][2]uint8{{got.R, want[index].R}, {got.G, want[index].G}, {got.B, want[index].B}} {
			if delta := absInt(int(pair[0]) - int(pair[1])); delta > 12 {
				t.Errorf("JPEG pixel (%d,%d) channel %d = %d; want %d ±12", point.X, point.Y, channel, pair[0], pair[1])
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, options); err != nil {
		t.Fatalf("RenderSVG(packed DeviceRGB Decode): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("SVG embedded PNG size = %v; want 2×2 source image", got)
	}
	svgSamplePoints := []image.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: 1, Y: 1}}
	for index, point := range svgSamplePoints {
		if got := color.RGBAModel.Convert(svgImage.At(point.X, point.Y)).(color.RGBA); got != want[index] {
			t.Errorf("SVG source pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, want[index])
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 2, Height: 2}); err != nil {
		t.Fatalf("RenderPDF(packed DeviceRGB Decode): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples))
	}
	wantPDF := []byte{26, 102, 145, 230, 153, 111, 230, 51, 111, 162, 204, 77}
	if !bytes.Equal(pdfSamples[0], wantPDF) {
		t.Fatalf("PDF decoded DeviceRGB samples = %v; want %v", pdfSamples[0], wantPDF)
	}
}


// Four-bit RGB pixels with an odd number of packed samples per scanline
// leave a half-byte pad at the end of each row. Distinct channel Decode
// ranges (including a reversed blue range) must not bleed across row edges.

// One-bit chunky DeviceRGB samples occupy six bits per row for a two-pixel
// image. Decode must map each component independently without allowing the
// two padding bits at the end of one row to shift the next row.
func TestRenderEPSLevelTwoOneBitChunkyRGBDecodeAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 2 2\n" +
		"8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put " +
		"dup /BitsPerComponent 1 put dup /ImageMatrix [1 0 0 -1 0 2] put " +
		"dup /ColorSpace /DeviceRGB put dup /DataSource <1c54> put " +
		"dup /Decode [0.1 0.9 0.2 0.8 0.3 0.7] put image\n%%EOF\n")
	want := []color.RGBA{
		{R: 26, G: 51, B: 77, A: 255},
		{R: 230, G: 204, B: 179, A: 255},
		{R: 26, G: 204, B: 77, A: 255},
		{R: 230, G: 51, B: 179, A: 255},
	}

	// Check DSC metadata independently so a malformed EPS fixture is reported
	// before the rendering pipeline collapses it into ErrMissingPageBounds.
	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("parse one-bit chunky DeviceRGB EPS metadata: %v", err)
	}
	bounds, ok := metadata.PageBounds()
	if !ok || bounds.LLX != 0 || bounds.LLY != 0 || bounds.URX != 2 || bounds.URY != 2 {
		t.Fatalf("parsed EPS page bounds = %+v (present=%t); want {0 0 2 2}", bounds, ok)
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{Width: 2, Height: 2}); err != nil {
		t.Fatalf("RenderPNG(one-bit chunky DeviceRGB Decode): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("PNG bounds = %v; want 2x2", got)
	}
	for index, expected := range want {
		point := image.Pt(index%2, index/2)
		if got := color.RGBAModel.Convert(decodedPNG.At(point.X, point.Y)).(color.RGBA); got != expected {
			t.Errorf("PNG pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, expected)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{Width: 2, Height: 2}); err != nil {
		t.Fatalf("RenderSVG(one-bit chunky DeviceRGB Decode): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("SVG embedded PNG bounds = %v; want 2x2", got)
	}
	for index, expected := range want {
		point := image.Pt(index%2, index/2)
		if got := color.RGBAModel.Convert(svgImage.At(point.X, point.Y)).(color.RGBA); got != expected {
			t.Errorf("SVG source pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, expected)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 2, Height: 2}); err != nil {
		t.Fatalf("RenderPDF(one-bit chunky DeviceRGB Decode): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples))
	}
	wantPDF := []byte{
		26, 51, 77, 230, 204, 179,
		26, 204, 77, 230, 51, 179,
	}
	if !bytes.Equal(pdfSamples[0], wantPDF) {
		t.Fatalf("PDF decoded DeviceRGB samples = %v; want %v", pdfSamples[0], wantPDF)
	}
}

func TestRenderEPSLevelTwoNibblePackedRGBDecodeAcrossBackends(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%BoundingBox: 0 0 3 2\n" +
		"8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put " +
		"dup /BitsPerComponent 4 put dup /ImageMatrix [1 0 0 -1 0 2] put " +
		"dup /ColorSpace /DeviceRGB put dup /DataSource <0123456780fedcba9870> put " +
		"dup /Decode [0 1 0.1 0.9 1 0] put image\n%%EOF\n")
	want := []color.RGBA{
		{R: 0, G: 39, B: 221, A: 255},
		{R: 51, G: 80, B: 170, A: 255},
		{R: 102, G: 121, B: 119, A: 255},
		{R: 255, G: 216, B: 34, A: 255},
		{R: 204, G: 175, B: 85, A: 255},
		{R: 153, G: 134, B: 136, A: 255},
	}
	samplePoints := []image.Point{
		{X: 16, Y: 16}, {X: 48, Y: 16}, {X: 80, Y: 16},
		{X: 16, Y: 48}, {X: 48, Y: 48}, {X: 80, Y: 48},
	}
	options := Options{Width: 96, Height: 64}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, options); err != nil {
		t.Fatalf("RenderPNG(nibble-packed DeviceRGB Decode): %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for index, point := range samplePoints {
		if got := color.RGBAModel.Convert(decodedPNG.At(point.X, point.Y)).(color.RGBA); got != want[index] {
			t.Errorf("PNG pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, want[index])
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, nil, options); err != nil {
		t.Fatalf("RenderJPEG(nibble-packed DeviceRGB Decode): %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	for index, point := range samplePoints {
		got := color.RGBAModel.Convert(decodedJPEG.At(point.X, point.Y)).(color.RGBA)
		for channel, pair := range [][2]uint8{{got.R, want[index].R}, {got.G, want[index].G}, {got.B, want[index].B}} {
			if delta := absInt(int(pair[0]) - int(pair[1])); delta > 14 {
				t.Errorf("JPEG pixel (%d,%d) channel %d = %d; want %d ±14", point.X, point.Y, channel, pair[0], pair[1])
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, options); err != nil {
		t.Fatalf("RenderSVG(nibble-packed DeviceRGB Decode): %v", err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
	var embeddedPNG []byte
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			t.Fatalf("decode SVG XML: %v", tokenErr)
		}
		element, ok := token.(xml.StartElement)
		if !ok || element.Name.Local != "image" {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "href" {
				continue
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(attribute.Value, prefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG", attribute.Value)
			}
			embeddedPNG, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(attribute.Value, prefix))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			break
		}
		if embeddedPNG != nil {
			break
		}
	}
	if embeddedPNG == nil {
		t.Fatalf("SVG contains no embedded PNG image: %s", svgOutput.String())
	}
	svgImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgImage.Bounds().Size(); got != (image.Point{X: 3, Y: 2}) {
		t.Fatalf("SVG embedded PNG size = %v; want 3×2 source image", got)
	}
	svgSamplePoints := []image.Point{
		{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0},
		{X: 0, Y: 1}, {X: 1, Y: 1}, {X: 2, Y: 1},
	}
	for index, point := range svgSamplePoints {
		if got := color.RGBAModel.Convert(svgImage.At(point.X, point.Y)).(color.RGBA); got != want[index] {
			t.Errorf("SVG source pixel (%d,%d) = %+v; want %+v", point.X, point.Y, got, want[index])
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{Width: 3, Height: 2}); err != nil {
		t.Fatalf("RenderPDF(nibble-packed DeviceRGB Decode): %v", err)
	}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(pdfSamples) != 1 {
		t.Fatalf("PDF DeviceRGB image stream count = %d; want 1", len(pdfSamples))
	}
	wantPDF := []byte{
		0, 39, 221, 51, 80, 170, 102, 121, 119,
		255, 216, 34, 204, 175, 85, 153, 134, 136,
	}
	if !bytes.Equal(pdfSamples[0], wantPDF) {
		t.Fatalf("PDF decoded DeviceRGB samples = %v; want %v", pdfSamples[0], wantPDF)
	}
}

func TestParsePageSelectionPreservesOrderAndRejectsOverlaps(t *testing.T) {
	selection, err := parsePageSelection("5-6,1,3-4")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	want := []pageRange{{first: 5, last: 6}, {first: 1, last: 1}, {first: 3, last: 4}}
	if !reflect.DeepEqual(selection.ranges, want) {
		t.Fatalf("parsed ranges = %#v; want caller order %#v", selection.ranges, want)
	}
	for _, spec := range []string{"1,1", "3-5,4", "5-7,1-5", "8-9,1,7-8", "1-10,2-3,4-5"} {
		if _, err := parsePageSelection(spec); err == nil {
			t.Errorf("parsePageSelection(%q) succeeded; want overlap error", spec)
		}
	}
}

func TestOrderedPDFPagesForSelectionPreservesRequestedRangeOrder(t *testing.T) {
	captured := map[int]pdfVectorPage{
		0: {content: []byte("source-page-1")},
		1: {content: []byte("source-page-2")},
		2: {content: []byte("source-page-3")},
	}
	for _, test := range []struct {
		selection string
		want      []string
	}{
		{selection: "2,1", want: []string{"source-page-2", "source-page-1"}},
		{selection: "3,2,1", want: []string{"source-page-3", "source-page-2", "source-page-1"}},
		{selection: "1-2,3", want: []string{"source-page-1", "source-page-2", "source-page-3"}},
		{selection: "", want: []string{"source-page-1", "source-page-2", "source-page-3"}},
	} {
		t.Run(test.selection, func(t *testing.T) {
			selection, err := parsePageSelection(test.selection)
			if err != nil {
				t.Fatalf("parsePageSelection(%q): %v", test.selection, err)
			}
			pages, err := orderedPDFPagesForSelection(captured, selection, 3)
			if err != nil {
				t.Fatalf("orderedPDFPagesForSelection(%q): %v", test.selection, err)
			}
			if len(pages) != len(test.want) {
				t.Fatalf("selected page count = %d; want %d", len(pages), len(test.want))
			}
			for index, page := range pages {
				if got := string(page.content); got != test.want[index] {
					t.Errorf("selected output page %d = %q; want %q", index+1, got, test.want[index])
				}
			}
		})
	}
}

func TestOrderedPDFPagesForSelectionRejectsMissingCapturedPage(t *testing.T) {
	selection, err := parsePageSelection("2,1")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	captured := map[int]pdfVectorPage{0: {content: []byte("page-1")}}
	if _, err := orderedPDFPagesForSelection(captured, selection, 2); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("missing selected page error = %v; want ErrInvalidOptions", err)
	}
}


func TestRenderPDFPageSelectionStreamLengthsMatchPayload(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 4 4
%%EndComments
%%Page: first 1
/Helvetica findfont 10 scalefont setfont
0 1 moveto (A) show
1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <00> } true 3 colorimage
showpage
%%Page: second 2
/Helvetica findfont 10 scalefont setfont
0 1 moveto (B) show
1 1 8 [1 0 0 1 1 1] { <00> } { <00> } { <ff> } true 3 colorimage
showpage
%%Page: third 3
/Helvetica findfont 10 scalefont setfont
0 1 moveto (C) show
showpage
%%EOF
`)
	for _, selection := range []struct {
		name, pages string
	}{
		{name: "single_middle_page", pages: "2"},
		{name: "noncontiguous_pages", pages: "1,3"},
	} {
		t.Run(selection.name, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, selection.pages)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%q): %v", selection.pages, err)
			}
			if info.Pages != strings.Count(selection.pages, ",")+1 {
				t.Fatalf("selected pages = %d; want %d", info.Pages, strings.Count(selection.pages, ",")+1)
			}
			pdf := output.Bytes()
			streamCount := 0
			for searchFrom := 0; ; {
				relativeStream := bytes.Index(pdf[searchFrom:], []byte("\nstream\n"))
				if relativeStream < 0 {
					break
				}
				streamMarker := searchFrom + relativeStream
				streamStart := streamMarker + len("\nstream\n")
				objectStart := bytes.LastIndex(pdf[:streamMarker], []byte(" obj\n"))
				if objectStart < 0 {
					t.Fatalf("stream %d is not contained in a PDF object", streamCount+1)
				}
				lengthKey := bytes.LastIndex(pdf[objectStart:streamMarker], []byte("/Length "))
				if lengthKey < 0 {
					t.Fatalf("stream %d has no direct /Length entry", streamCount+1)
				}
				lengthStart := objectStart + lengthKey + len("/Length ")
				var streamLength int
				if _, err := fmt.Sscanf(string(pdf[lengthStart:streamMarker]), "%d", &streamLength); err != nil || streamLength < 0 {
					t.Fatalf("stream %d has invalid /Length: %v", streamCount+1, err)
				}
				streamEnd := streamStart + streamLength
				if streamEnd > len(pdf) || !bytes.HasPrefix(pdf[streamEnd:], []byte("\nendstream\nendobj")) {
					t.Fatalf("stream %d /Length=%d does not end at endstream", streamCount+1, streamLength)
				}
				streamCount++
				searchFrom = streamEnd + len("\nendstream")
			}
			if streamCount < 3 {
				t.Fatalf("selected PDF contains %d streams; want content plus font/image streams", streamCount)
			}
		})
	}
}

func TestRenderPDFPageSelectionWritesValidXrefOffsets(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 12 12
%%EndComments
%%Page: first 1
1 0 0 setrgbcolor 0 0 4 4 rectfill showpage
%%Page: second 2
0 1 0 setrgbcolor 4 4 8 8 rectfill showpage
%%Page: third 3
0 0 1 setrgbcolor 8 8 12 12 rectfill showpage
%%EOF
`)
	for _, selection := range []struct {
		name, pages, pageTree string
	}{
		{name: "single_middle_page", pages: "2", pageTree: "/Type /Pages /Kids [ 3 0 R ] /Count 1"},
		{name: "noncontiguous_pages", pages: "1,3", pageTree: "/Type /Pages /Kids [ 3 0 R 5 0 R ] /Count 2"},
	} {
		t.Run(selection.name, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, selection.pages)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%q): %v", selection.pages, err)
			}
			if info.Pages != strings.Count(selection.pages, ",")+1 {
				t.Fatalf("selected page count = %d; want %d", info.Pages, strings.Count(selection.pages, ",")+1)
			}
			pdf := output.Bytes()
			if !bytes.Contains(pdf, []byte(selection.pageTree)) {
				t.Fatalf("selected PDF page tree does not match %q", selection.pageTree)
			}
			start := bytes.LastIndex(pdf, []byte("startxref\n"))
			if start < 0 {
				t.Fatal("selected PDF is missing startxref")
			}
			var xrefOffset int
			if _, err := fmt.Sscanf(string(pdf[start:]), "startxref\n%d", &xrefOffset); err != nil {
				t.Fatalf("parse selected PDF startxref: %v", err)
			}
			if xrefOffset < 0 || xrefOffset >= len(pdf) || !bytes.HasPrefix(pdf[xrefOffset:], []byte("xref\n")) {
				t.Fatalf("selected PDF startxref offset %d does not point to xref", xrefOffset)
			}
			lines := strings.Split(string(pdf[xrefOffset:]), "\n")
			if len(lines) < 4 || lines[0] != "xref" {
				t.Fatalf("malformed selected PDF xref section: %q", lines[:min(len(lines), 4)])
			}
			var firstObject, objectCount int
			if _, err := fmt.Sscanf(lines[1], "%d %d", &firstObject, &objectCount); err != nil {
				t.Fatalf("parse selected PDF xref subsection: %v", err)
			}
			if firstObject != 0 || objectCount < 2 || len(lines) < objectCount+3 {
				t.Fatalf("selected PDF xref subsection is incomplete: first=%d count=%d lines=%d", firstObject, objectCount, len(lines))
			}
			if !strings.HasPrefix(lines[objectCount+2], "trailer") {
				t.Fatalf("selected PDF xref subsection is missing its trailer: %q", lines[objectCount+2])
			}
			for objectNumber := 1; objectNumber < objectCount; objectNumber++ {
				var offset, generation int
				var status byte
				if _, err := fmt.Sscanf(lines[2+objectNumber], "%d %d %c", &offset, &generation, &status); err != nil {
					t.Fatalf("parse selected PDF xref entry %d: %v", objectNumber, err)
				}
				expected := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
				if status != 'n' || generation != 0 || offset < 0 || offset >= len(pdf) || !bytes.HasPrefix(pdf[offset:], expected) {
					t.Fatalf("selected PDF xref entry %d is invalid: offset=%d generation=%d status=%q", objectNumber, offset, generation, status)
				}
			}
		})
	}
}

func TestRenderPDFPageSelectionEmitsOnlyRequestedPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: one 1
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
%%Page: two 2
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "2")
	if err != nil { t.Fatal(err) }
	if info.Pages != 1 { t.Fatalf("selected PDF pages = %d, want 1", info.Pages) }
	pdf := output.String()
	if !strings.Contains(pdf, "/Type /Pages /Kids [ 3 0 R ] /Count 1") { t.Fatalf("selected PDF page tree is incorrect: %s", pdf) }
	if !strings.Contains(pdf, "0.000000 0.000000 1.000000 rg") { t.Fatal("selected PDF is missing blue page content") }
	if strings.Contains(pdf, "1.000000 0.000000 0.000000 rg") { t.Fatal("selected PDF unexpectedly contains page-one red content") }
}

func TestRenderPDFPageSelectionKeepsPageLocalImageAndFontResources(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%EndComments
%%Page: first 1
/Helvetica findfont 10 scalefont setfont
0 1 moveto (A) show
1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <00> } true 3 colorimage
showpage
%%Page: second 2
/Helvetica findfont 10 scalefont setfont
0 1 moveto (B) show
1 1 8 [1 0 0 1 1 1] { <00> } { <00> } { <ff> } true 3 colorimage
showpage
%%EOF
`)
	for _, test := range []struct {
		page string
		glyph string
	}{
		{page: "1", glyph: "A"},
		{page: "2", glyph: "B"},
	} {
		t.Run(test.page, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, test.page)
			if err != nil { t.Fatalf("RenderPDFPageSelection: %v", err) }
			if info.Pages != 1 { t.Fatalf("selected pages = %d, want 1", info.Pages) }
			if got := bytes.Count(output.Bytes(), []byte("/Subtype /Image")); got != 1 { t.Fatalf("selected PDF image XObject definitions = %d, want 1", got) }
			if got := bytes.Count(output.Bytes(), []byte("/Type /Font")); got != 1 { t.Fatalf("selected PDF font object definitions = %d, want 1", got) }
			pdf := output.Bytes()
			pageHeader := []byte("3 0 obj\n")
			pageStart := bytes.Index(pdf, pageHeader)
			if pageStart < 0 { t.Fatal("selected page object 3 is missing") }
			pageEnd := bytes.Index(pdf[pageStart+len(pageHeader):], []byte("\nendobj"))
			if pageEnd < 0 { t.Fatal("selected page object is unterminated") }
			pageObject := string(pdf[pageStart+len(pageHeader):pageStart+len(pageHeader)+pageEnd])
			if !strings.Contains(pageObject, "/Font << /F1 ") { t.Fatalf("selected page has no local F1 font resource: %s", pageObject) }
			if !strings.Contains(pageObject, "/XObject << /Im1 ") { t.Fatalf("selected page has no local Im1 image resource: %s", pageObject) }
			contentMarker := []byte("/Contents 4 0 R")
			if !bytes.Contains([]byte(pageObject), contentMarker) { t.Fatalf("selected page has no expected content stream: %s", pageObject) }
			contentHeader := []byte("4 0 obj\n")
			contentStart := bytes.Index(pdf, contentHeader)
			if contentStart < 0 { t.Fatal("selected page content object 4 is missing") }
			objectStart := contentStart + len(contentHeader)
			streamMarker := []byte("\nstream\n")
			streamOffset := bytes.Index(pdf[objectStart:], streamMarker)
			if streamOffset < 0 { t.Fatal("selected page content stream has no stream marker") }
			streamStart := objectStart + streamOffset + len(streamMarker)
			contentEnd := bytes.Index(pdf[streamStart:], []byte("\nendstream"))
			if contentEnd < 0 { t.Fatal("selected page content stream is unterminated") }
			contentBytes := pdf[streamStart:streamStart+contentEnd]
			content := string(contentBytes)
			tokens := pdfContentTokens(contentBytes)
			hasFontPaint, hasImagePaint := false, false
			for index := 0; index+2 < len(tokens); index++ {
				if tokens[index] == "/F1" && tokens[index+2] == "Tf" {
					hasFontPaint = true
				}
				if tokens[index] == "/Im1" && tokens[index+1] == "Do" {
					hasImagePaint = true
				}
			}
			if !hasImagePaint || !hasFontPaint {
				t.Fatalf("selected page content lost image/font paint operations (font=%t image=%t tokens=%q): %s", hasFontPaint, hasImagePaint, tokens, content)
			}
			glyphText := "(" + test.glyph + ") Tj"
			glyphHex := "<41> Tj"
			if test.glyph == "B" { glyphHex = "<42> Tj" }
			if !strings.Contains(content, glyphText) && !strings.Contains(content, glyphHex) { t.Fatalf("selected page content does not contain glyph %q: %s", test.glyph, content) }
			otherGlyph := "A"
			if test.glyph == "A" { otherGlyph = "B" }
			otherGlyphText := "(" + otherGlyph + ") Tj"
			otherGlyphHex := "<41> Tj"
			if otherGlyph == "B" { otherGlyphHex = "<42> Tj" }
			if strings.Contains(content, otherGlyphText) || strings.Contains(content, otherGlyphHex) { t.Fatalf("selected page content contains unselected glyph %q: %s", otherGlyph, content) }
		})
	}
}

func TestRenderPDFPageSelectionPreservesCustomEncodingAndToUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 60
%%EndComments
%%Page: acute 1
/Helvetica findfont dup /Encoding get dup 65 /Aacute put pop
12 scalefont setfont
5 45 moveto (A) show
showpage
%%Page: ring 2
/Helvetica findfont dup /Encoding get dup 65 /Aring put pop
12 scalefont setfont
5 15 moveto (A) show
showpage
%%EOF
`)
	for _, selection := range []struct {
		page, difference, mapping, otherDifference, otherMapping string
	}{
		{page: "1", difference: "/Differences [ 65 /Aacute ]", mapping: "<41> <00C1>", otherDifference: "/Differences [ 65 /Aring ]", otherMapping: "<41> <00C5>"},
		{page: "2", difference: "/Differences [ 65 /Aring ]", mapping: "<41> <00C5>", otherDifference: "/Differences [ 65 /Aacute ]", otherMapping: "<41> <00C1>"},
	} {
		t.Run("page_"+selection.page, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, selection.page)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", selection.page, err)
			}
			if info.Pages != 1 {
				t.Fatalf("selected PDF pages = %d; want 1", info.Pages)
			}
			pdf := output.String()
			if got := strings.Count(pdf, "/Type /Font"); got != 1 {
				t.Fatalf("selected PDF font objects = %d; want 1", got)
			}
			if got := strings.Count(pdf, "/ToUnicode "); got != 1 {
				t.Fatalf("selected PDF ToUnicode references = %d; want 1", got)
			}
			for _, expected := range []string{selection.difference, selection.mapping} {
				if !strings.Contains(pdf, expected) {
					t.Errorf("selected page %s is missing its own encoding data %q", selection.page, expected)
				}
			}
			for _, unwanted := range []string{selection.otherDifference, selection.otherMapping} {
				if strings.Contains(pdf, unwanted) {
					t.Errorf("selected page %s contains the other page's encoding data %q", selection.page, unwanted)
				}
			}
		})
	}
}

func TestRenderPDFPageSelectionPreservesLigatureToUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 60
%%EndComments
%%Page: ffi 1
/Helvetica findfont dup /Encoding get dup 65 /f_f_i put pop
12 scalefont setfont
5 45 moveto (A) show
showpage
%%Page: ffl 2
/Helvetica findfont dup /Encoding get dup 65 /f_f_l put pop
12 scalefont setfont
5 15 moveto (A) show
showpage
%%EOF
`)
	for _, selection := range []struct {
		page, glyphName, mapping, otherGlyphName, otherMapping string
	}{
		{page: "1", glyphName: "/f_f_i", mapping: "<41> <006600660069>", otherGlyphName: "/f_f_l", otherMapping: "<41> <00660066006C>"},
		{page: "2", glyphName: "/f_f_l", mapping: "<41> <00660066006C>", otherGlyphName: "/f_f_i", otherMapping: "<41> <006600660069>"},
	} {
		t.Run("page_"+selection.page, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, selection.page)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", selection.page, err)
			}
			if info.Pages != 1 {
				t.Fatalf("selected PDF pages = %d; want 1", info.Pages)
			}
			pdf := output.String()
			if got := strings.Count(pdf, "/Type /Font"); got != 1 {
				t.Fatalf("selected PDF font objects = %d; want 1", got)
			}
			if got := strings.Count(pdf, "/ToUnicode "); got != 1 {
				t.Fatalf("selected PDF ToUnicode references = %d; want 1", got)
			}
			if !strings.Contains(pdf, selection.glyphName) || !strings.Contains(pdf, selection.mapping) {
				t.Errorf("selected page %s is missing ligature glyph/Unicode mapping %q / %q", selection.page, selection.glyphName, selection.mapping)
			}
			if strings.Contains(pdf, selection.otherGlyphName) || strings.Contains(pdf, selection.otherMapping) {
				t.Errorf("selected page %s contains the other page's ligature mapping %q / %q", selection.page, selection.otherGlyphName, selection.otherMapping)
			}
		})
	}
}

func TestRenderPDFPageSelectionPreservesSelectedPageBounds(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 16 12
%%EndComments
%%Page: small 1
%%PageBoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
%%Page: large 2
%%PageBoundingBox: 0 0 16 12
0 0 1 setrgbcolor 1 1 15 11 rectfill showpage
%%EOF
`)
	for _, selection := range []struct {
		page string
		box  string
		color string
		unselected string
	}{
		{page: "1", box: "/MediaBox [0 0 8.000000 8.000000]", color: "1.000000 0.000000 0.000000 rg", unselected: "0.000000 0.000000 1.000000 rg"},
		{page: "2", box: "/MediaBox [0 0 16.000000 12.000000]", color: "0.000000 0.000000 1.000000 rg", unselected: "1.000000 0.000000 0.000000 rg"},
	} {
		t.Run(selection.page, func(t *testing.T) {
			var output bytes.Buffer
			info, err := RenderPDFPageSelection(source, &output, Options{}, selection.page)
			if err != nil { t.Fatal(err) }
			if info.Pages != 1 { t.Fatalf("selected page count = %d, want 1", info.Pages) }
			pdf := output.String()
			if !strings.Contains(pdf, selection.box) { t.Fatalf("selected page has incorrect MediaBox; want %q", selection.box) }
			if !strings.Contains(pdf, selection.color) { t.Fatalf("selected page is missing its own paint content %q", selection.color) }
			if strings.Contains(pdf, selection.unselected) { t.Fatalf("selected PDF contains unselected page paint %q", selection.unselected) }
		})
	}
}

func TestRenderPDFPageSelectionRejectsInvalidSelectionWithoutWriting(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill
`)
	for _, selection := range []string{"0", "2", "2-1", "1,1", "1,,2", "x"} {
		var output bytes.Buffer
		if _, err := RenderPDFPageSelection(source, &output, Options{}, selection); err == nil { t.Errorf("selection %q succeeded", selection) }
		if output.Len() != 0 { t.Errorf("selection %q wrote %d bytes before validation", selection, output.Len()) }
	}
}


// BenchmarkRenderPDFMultipageImageResources measures end-to-end PDF conversion
// with repeated versus page-unique RGB image payloads. The repeated case should
// benefit from cross-page XObject deduplication; the unique case provides a
// baseline for the cost of retaining and compressing independent page images.
// BenchmarkRenderPDFMultipageImageResources measures end-to-end PDF conversion
// with repeated versus page-unique image payloads at multiple document sizes.
// The selected-page cases also quantify the benefit of not retaining paint
// events and source image buffers for pages that are not emitted.
func BenchmarkRenderPDFMultipageImageResources(b *testing.B) {
	for _, size := range []struct {
		name      string
		pageCount int
		width     int
		height    int
	}{
		{name: "small", pageCount: 4, width: 64, height: 64},
		{name: "large-images", pageCount: 4, width: 512, height: 512},
		{name: "many-pages", pageCount: 16, width: 256, height: 256},
	} {
		pixels := make([]byte, size.width*size.height*3)
		for index := range pixels {
			pixels[index] = byte((index*37 + index/size.width*11) % 256)
		}
		for _, uniqueImages := range []bool{false, true} {
			resourceName := "repeated-image-resources"
			if uniqueImages {
				resourceName = "unique-image-resources"
			}
			buildSource := func() []byte {
				var source strings.Builder
				source.Grow(size.pageCount*(size.width*size.height*6+160) + 128)
				fmt.Fprintf(&source, "%%!PS-Adobe-3.0\n%%%%Pages: %d\n%%%%BoundingBox: 0 0 %d %d\n", size.pageCount, size.width, size.height)
				for page := 0; page < size.pageCount; page++ {
					samples := pixels
					if uniqueImages {
						samples = append([]byte(nil), pixels...)
						samples[page] ^= byte(page + 1)
					}
					fmt.Fprintf(&source, "%%%%Page: %d %d\n%d %d 8 [%d 0 0 -%d 0 %d] <", page+1, page+1, size.width, size.height, size.width, size.height, size.height)
					for _, sample := range samples {
						fmt.Fprintf(&source, "%02x", sample)
					}
					source.WriteString("> false 3 colorimage\nshowpage\n")
				}
				source.WriteString("%%EOF\n")
				return []byte(source.String())
			}
			source := buildSource()
			for _, selection := range []struct {
				name  string
				pages string
			}{
				{name: "all-pages"},
				{name: "first-page-only", pages: "1"},
			} {
				name := strings.Join([]string{size.name, resourceName, selection.name}, "/")
				b.Run(name, func(b *testing.B) {
					b.SetBytes(int64(len(source)))
					b.ReportAllocs()
					b.ResetTimer()
					var output bytes.Buffer
					for iteration := 0; iteration < b.N; iteration++ {
						output.Reset()
						var err error
						if selection.pages == "" {
							_, err = RenderPDF(source, &output, Options{})
						} else {
							_, err = RenderPDFPageSelection(source, &output, Options{}, selection.pages)
						}
						if err != nil {
							b.Fatalf("render PDF: %v", err)
						}
					}
					b.ReportMetric(float64(output.Len()), "pdf-bytes/op")
				})
			}
		}
	}
}


func TestRasterAndSVGPageSelectionSharePDFSelectionSemantics(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%BoundingBox: 0 0 40 20\n" +
		"%%Pages: 3\n" +
		"%%Page: first 1\n" +
		"newpath 0 0 moveto 10 0 lineto 10 10 lineto 0 10 lineto closepath fill showpage\n" +
		"%%Page: second 2\n" +
		"newpath 10 0 moveto 20 0 lineto 20 10 lineto 10 10 lineto closepath fill showpage\n" +
		"%%Page: third 3\n" +
		"newpath 20 0 moveto 30 0 lineto 30 10 lineto 20 10 lineto closepath fill showpage\n")
	assertSelection := func(name string, pages [][]byte, info document.Info, err error, want int) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(pages) != want || info.Pages != want {
			t.Fatalf("%s: pages=%d info.Pages=%d, want %d", name, len(pages), info.Pages, want)
		}
	}
	pngPages, pngInfo, err := RenderPNGPageSelection(source, Options{}, "2")
	assertSelection("PNG single page", pngPages, pngInfo, err, 1)
	if len(pngPages) == 1 {
		decoded, decodeErr := png.Decode(bytes.NewReader(pngPages[0]))
		if decodeErr != nil {
			t.Fatalf("decode selected PNG: %v", decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 40, Y: 20}) {
			t.Fatalf("selected PNG size = %v", got)
		}
	}

	jpegPages, jpegInfo, err := RenderJPEGPageSelection(source, 90, color.White, Options{}, "1,3")
	assertSelection("JPEG disjoint pages", jpegPages, jpegInfo, err, 2)
	if len(jpegPages) == 2 {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(jpegPages[0]))
		if decodeErr != nil {
			t.Fatalf("decode selected JPEG: %v", decodeErr)
		}
		if got := decoded.Bounds().Size(); got != (image.Point{X: 40, Y: 20}) {
			t.Fatalf("selected JPEG size = %v", got)
		}
	}

	svgPages, svgInfo, err := RenderSVGPageSelection(source, Options{}, "2-3")
	assertSelection("SVG page range", svgPages, svgInfo, err, 2)
	for index, page := range svgPages {
		if !bytes.Contains(page, []byte("<svg")) {
			t.Errorf("selected SVG page %d has no svg root", index+1)
		}
	}

	for _, selection := range []string{"0", "4", "1,,2", "2,2", "3-1", "1-4"} {
		t.Run("invalid "+selection, func(t *testing.T) {
			if _, _, err := RenderSVGPageSelection(source, Options{}, selection); err == nil {
				t.Fatalf("selection %q unexpectedly succeeded", selection)
			}
		})
	}
}


func TestOrderedEncodedPageResultsPreservesSelectionOrderWithoutIndexSlice(t *testing.T) {
	first, second, third := []byte("first"), []byte("second"), []byte("third")
	encoded := map[int][]byte{0: first, 1: second, 2: third}

	selection, err := parsePageSelection("3,1-2")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	got := orderedEncodedPageResults(selection, encoded)
	want := [][]byte{third, first, second}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered selected pages = %q, want %q", got, want)
	}
	if cap(got) != len(encoded) {
		t.Fatalf("selected result capacity = %d, want %d", cap(got), len(encoded))
	}

	all, err := parsePageSelection("")
	if err != nil {
		t.Fatalf("parse all-pages selection: %v", err)
	}
	got = orderedEncodedPageResults(all, map[int][]byte{2: third, 0: first, 1: second})
	want = [][]byte{first, second, third}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("all-pages output = %q, want ascending source order %q", got, want)
	}

	// Missing entries are ignored defensively; normal render callbacks deliver
	// every validated selected page before the result is assembled.
	got = orderedEncodedPageResults(selection, map[int][]byte{0: first, 2: third})
	want = [][]byte{third, first}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sparse encoded results = %q, want %q", got, want)
	}
}

func TestPageSelectionContainsUsesSortedRangesWithoutChangingCallerOrder(t *testing.T) {
	selection, err := parsePageSelection("900001-900003,3,100-102,20-21")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	for _, page := range []int{3, 20, 21, 100, 101, 102, 900001, 900002, 900003} {
		if !selection.contains(page - 1) {
			t.Errorf("contains(%d) = false; want true", page)
		}
	}
	for _, page := range []int{1, 4, 19, 22, 99, 103, 900000, 900004} {
		if selection.contains(page - 1) {
			t.Errorf("contains(%d) = true; want false", page)
		}
	}
	wantOrder := []int{900000, 900001, 900002, 2, 99, 100, 101, 19, 20}
	if got := selection.indices(1_000_000); !reflect.DeepEqual(got, wantOrder) {
		t.Fatalf("selection indices = %v, want caller order %v", got, wantOrder)
	}
}

func TestPageSelectionIndicesAvoidsFullDocumentCapacityForSparseRanges(t *testing.T) {
	selection, err := parsePageSelection("900001,3-4")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	indices := selection.indices(1_000_000)
	want := []int{900000, 2, 3}
	if !reflect.DeepEqual(indices, want) {
		t.Fatalf("selection indices = %v, want %v", indices, want)
	}
	if cap(indices) != len(want) {
		t.Fatalf("selection index capacity = %d, want %d", cap(indices), len(want))
	}
}

func TestSelectPageIndicesPreservesRequestedOrder(t *testing.T) {
	got, err := selectPageIndices("3,1-2", 3)
	if err != nil { t.Fatal(err) }
	want := []int{2,0,1}
	if !reflect.DeepEqual(got,want) { t.Fatalf("selectPageIndices() = %v, want %v",got,want) }
}



func TestRasterPageSelectionPreservesRequestedOrderWhenEncodingIncrementally(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: red 1
1 0 0 setrgbcolor 0 0 10 20 rectfill showpage
%%Page: green 2
0 1 0 setrgbcolor 0 0 10 20 rectfill showpage
%%Page: blue 3
0 0 1 setrgbcolor 0 0 10 20 rectfill showpage
%%EOF
`)
	options := Options{Width: 20, Height: 20}
	for _, format := range []string{"png", "jpeg"} {
		t.Run(format, func(t *testing.T) {
			var pages [][]byte
			var info document.Info
			var err error
			if format == "png" {
				pages, info, err = RenderPNGPageSelection(source, options, "3,1")
			} else {
				pages, info, err = RenderJPEGPageSelection(source, 100, color.White, options, "3,1")
			}
			if err != nil { t.Fatalf("render selection 3,1: %v", err) }
			if len(pages) != 2 || info.Pages != 2 { t.Fatalf("pages=%d info.Pages=%d; want 2",len(pages),info.Pages) }
			decode := func(data []byte) color.Color {
				t.Helper()
				var img image.Image
				var decodeErr error
				if format == "png" { img, decodeErr = png.Decode(bytes.NewReader(data)) } else { img, decodeErr = jpeg.Decode(bytes.NewReader(data)) }
				if decodeErr != nil { t.Fatalf("decode page: %v",decodeErr) }
				return img.At(5,10)
			}
			first := color.RGBAModel.Convert(decode(pages[0])).(color.RGBA)
			second := color.RGBAModel.Convert(decode(pages[1])).(color.RGBA)
			if first.B < 200 || first.R > 80 || first.G > 80 { t.Fatalf("first selected page pixel=%v; want blue page 3",first) }
			if second.R < 200 || second.G > 80 || second.B > 80 { t.Fatalf("second selected page pixel=%v; want red page 1",second) }
		})
	}
}

func TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: 0 0 10 10
%%EndComments
%%Page: negative-fractional 1
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
1 0 0 setrgbcolor newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath fill showpage
%%Page: positive-fractional 2
%%PageHiResBoundingBox: 20.5 30.25 30.75 40.5
0 0 1 setrgbcolor newpath 20.5 30.25 moveto 30.75 30.25 lineto 30.75 40.5 lineto 20.5 40.5 lineto closepath fill showpage
%%EOF
`)

	allPNG, _, err := RenderPNGPages(source, Options{})
	if err != nil { t.Fatalf("RenderPNGPages: %v", err) }
	if len(allPNG) != 2 { t.Fatalf("full PNG pages=%d; want 2", len(allPNG)) }
	allJPEG, _, err := RenderJPEGPages(source, 95, color.White, Options{})
	if err != nil { t.Fatalf("RenderJPEGPages: %v", err) }
	if len(allJPEG) != 2 { t.Fatalf("full JPEG pages=%d; want 2", len(allJPEG)) }
	allSVG, _, err := RenderSVGPages(source, Options{})
	if err != nil { t.Fatalf("RenderSVGPages: %v", err) }
	if len(allSVG) != 2 { t.Fatalf("full SVG pages=%d; want 2", len(allSVG)) }

	for page := 1; page <= 2; page++ {
		t.Run(fmt.Sprintf("page_%d", page), func(t *testing.T) {
			selection := fmt.Sprint(page)
			selectedPNG, _, err := RenderPNGPageSelection(source, Options{}, selection)
			if err != nil { t.Fatalf("RenderPNGPageSelection(%s): %v", selection, err) }
			if len(selectedPNG) != 1 || !bytes.Equal(selectedPNG[0], allPNG[page-1]) {
				t.Fatalf("selected PNG page %d differs from full-render page", page)
			}
			selectedJPEG, _, err := RenderJPEGPageSelection(source, 95, color.White, Options{}, selection)
			if err != nil { t.Fatalf("RenderJPEGPageSelection(%s): %v", selection, err) }
			if len(selectedJPEG) != 1 || !bytes.Equal(selectedJPEG[0], allJPEG[page-1]) {
				t.Fatalf("selected JPEG page %d differs from full-render page", page)
			}
			selectedSVG, _, err := RenderSVGPageSelection(source, Options{}, selection)
			if err != nil { t.Fatalf("RenderSVGPageSelection(%s): %v", selection, err) }
			if len(selectedSVG) != 1 || !bytes.Equal(selectedSVG[0], allSVG[page-1]) {
				t.Fatalf("selected SVG page %d differs from full-render page", page)
			}

			var selectedPDF bytes.Buffer
			pdfInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, selection)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", selection, err)
			}
			if pdfInfo.Pages != 1 {
				t.Fatalf("selected PDF page count = %d; want 1", pdfInfo.Pages)
			}
			pdfText := selectedPDF.String()
			wantColor := "1.000000 0.000000 0.000000 rg"
			unwantedColor := "0.000000 0.000000 1.000000 rg"
			if page == 2 {
				wantColor, unwantedColor = unwantedColor, wantColor
			}
			if !strings.Contains(pdfText, wantColor) {
				t.Fatalf("selected PDF page %d is missing its page-local color %q", page, wantColor)
			}
			if strings.Contains(pdfText, unwantedColor) {
				t.Fatalf("selected PDF page %d contains the other page's color %q", page, unwantedColor)
			}
		})
	}
}

func TestSelectedRasterAndSVGPagesMatchFullRenderAfterSkippedImagePage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 16 16
%%EndComments
%%Page: image-one 1
/Helvetica findfont 8 scalefont setfont
1 1 moveto (A) show
gsave
newpath 0 0 moveto 8 0 lineto 8 8 lineto 0 8 lineto closepath clip
2 2 8 [0.25 0 0 -0.25 0 2] <ff0000ff0000ff0000ff0000> false 3 colorimage
grestore
showpage
%%Page: image-two 2
/Helvetica findfont 8 scalefont setfont
9 9 moveto (B) show
gsave
newpath 8 8 moveto 16 8 lineto 16 16 lineto 8 16 lineto closepath clip
2 2 8 [0.25 0 0 -0.25 -2 4] <0000ff0000ff0000ff0000ff> false 3 colorimage
grestore
showpage
%%EOF
`)
	allPNG, _, err := RenderPNGPages(source, Options{})
	if err != nil { t.Fatalf("RenderPNGPages: %v", err) }
	selectedPNG, _, err := RenderPNGPageSelection(source, Options{}, "2")
	if err != nil { t.Fatalf("RenderPNGPageSelection: %v", err) }
	if len(allPNG) != 2 || len(selectedPNG) != 1 { t.Fatalf("PNG pages full=%d selected=%d",len(allPNG),len(selectedPNG)) }
	if !bytes.Equal(selectedPNG[0], allPNG[1]) { t.Fatal("selected PNG differs from page 2 of full render") }
	if bytes.Equal(allPNG[0], allPNG[1]) { t.Fatal("test pages unexpectedly produced identical PNG output") }
	for index, encoded := range allPNG {
		decoded, decodeErr := png.Decode(bytes.NewReader(encoded))
		if decodeErr != nil { t.Fatalf("decode full PNG page %d: %v",index+1,decodeErr) }
		visible := false
		for y:=decoded.Bounds().Min.Y;y<decoded.Bounds().Max.Y && !visible;y++ {
			for x:=decoded.Bounds().Min.X;x<decoded.Bounds().Max.X;x++ {
				_,_,_,alpha:=decoded.At(x,y).RGBA()
				if alpha != 0 { visible=true;break }
			}
		}
		if !visible { t.Fatalf("full PNG page %d contains no visible image pixels; check the fixture image matrix",index+1) }
	}

	allJPEG, _, err := RenderJPEGPages(source, 95, color.White, Options{})
	if err != nil { t.Fatalf("RenderJPEGPages: %v", err) }
	selectedJPEG, _, err := RenderJPEGPageSelection(source, 95, color.White, Options{}, "2")
	if err != nil { t.Fatalf("RenderJPEGPageSelection: %v", err) }
	if len(allJPEG) != 2 || len(selectedJPEG) != 1 {
		t.Fatalf("JPEG pages full=%d selected=%d", len(allJPEG), len(selectedJPEG))
	}
	if !bytes.Equal(selectedJPEG[0], allJPEG[1]) {
		t.Fatal("selected JPEG differs from page 2 of full render")
	}
	if bytes.Equal(allJPEG[0], allJPEG[1]) {
		t.Fatal("test pages unexpectedly produced identical JPEG output")
	}
	for index, encoded := range allJPEG {
		decoded, decodeErr := jpeg.Decode(bytes.NewReader(encoded))
		if decodeErr != nil { t.Fatalf("decode full JPEG page %d: %v", index+1, decodeErr) }
		if got := decoded.Bounds().Size(); got != (image.Point{X:16,Y:16}) {
			t.Fatalf("full JPEG page %d dimensions=%v; want 16x16", index+1, got)
		}
	}

	allSVG, _, err := RenderSVGPages(source, Options{})
	if err != nil { t.Fatalf("RenderSVGPages: %v", err) }
	selectedSVG, _, err := RenderSVGPageSelection(source, Options{}, "2")
	if err != nil { t.Fatalf("RenderSVGPageSelection: %v", err) }
	if len(allSVG) != 2 || len(selectedSVG) != 1 { t.Fatalf("SVG pages full=%d selected=%d",len(allSVG),len(selectedSVG)) }
	if !bytes.Equal(selectedSVG[0], allSVG[1]) { t.Fatal("selected SVG differs from page 2 of full render") }
	if bytes.Equal(allSVG[0], allSVG[1]) { t.Fatal("test pages unexpectedly produced identical SVG output") }

	var fullPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil { t.Fatalf("RenderPDF: %v", err) }
	if fullPDFInfo.Pages != 2 {
		t.Fatalf("full PDF pages = %d; want 2", fullPDFInfo.Pages)
	}
	if got := bytes.Count(fullPDF.Bytes(), []byte("/Subtype /Image")); got != 2 {
		t.Fatalf("full PDF image XObjects = %d; want 2", got)
	}

	var selectedPDF bytes.Buffer
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "2")
	if err != nil { t.Fatalf("RenderPDFPageSelection(2): %v", err) }
	selectedPDFText := selectedPDF.String()
	if selectedPDFInfo.Pages != 1 || !strings.Contains(selectedPDFText, "/Count 1") {
		t.Fatalf("selected PDF page count = %d or page tree is incorrect", selectedPDFInfo.Pages)
	}
	if got := bytes.Count(selectedPDF.Bytes(), []byte("/Subtype /Image")); got != 1 {
		t.Fatalf("selected PDF image XObjects = %d; want only page two's image", got)
	}
	if !strings.Contains(selectedPDFText, "/Im1 Do") {
		t.Fatalf("selected PDF page is missing its remapped local image paint operation: %s", selectedPDFText)
	}
	if strings.Contains(selectedPDFText, "/Im2 Do") {
		t.Fatalf("selected PDF page retained a stale image resource from the skipped first page: %s", selectedPDFText)
	}
	if got := bytes.Count(selectedPDF.Bytes(), []byte("/Type /Font")); got != 1 {
		t.Fatalf("selected PDF font objects = %d; want only page two's font", got)
	}
	if !strings.Contains(selectedPDFText, "/Font << /F1 ") {
		t.Fatalf("selected PDF page is missing its remapped local font resource: %s", selectedPDFText)
	}
	if !strings.Contains(selectedPDFText, "(B) Tj") && !strings.Contains(selectedPDFText, "<42> Tj") {
		t.Fatalf("selected PDF page is missing page two's glyph B: %s", selectedPDFText)
	}
	if strings.Contains(selectedPDFText, "(A) Tj") || strings.Contains(selectedPDFText, "<41> Tj") {
		t.Fatalf("selected PDF page retained skipped page one's glyph A: %s", selectedPDFText)
	}
}

func BenchmarkRenderPNGPageSelectionMultiPage(b *testing.B) {
	const pageCount = 12
	var source strings.Builder
	source.WriteString("%!PS-Adobe-3.0\n%%Pages: 12\n%%BoundingBox: 0 0 256 256\n%%EndComments\n")
	for page:=0;page<pageCount;page++ {
		offset := page * 512
		fmt.Fprintf(&source,"%%%%Page: page-%d %d\n%%%%PageBoundingBox: %d 0 %d 256\n",page+1,page+1,offset,offset+256)
		fmt.Fprintf(&source,"%0.3f %0.3f %0.3f setrgbcolor %d 0 256 256 rectfill showpage\n",float64(page%3)/2,float64((page+1)%3)/2,float64((page+2)%3)/2,offset)
	}
	input:=[]byte(source.String())
	for _,selection:=range []struct{name,spec string}{{"all-pages",""},{"last-page","12"}} {
		b.Run(selection.name,func(b *testing.B){
			b.ReportAllocs()
			b.ResetTimer()
			for i:=0;i<b.N;i++ {
				pages,_,err:=RenderPNGPageSelection(input,Options{},selection.spec)
				if err!=nil { b.Fatal(err) }
				if len(pages)==0 { b.Fatal("no pages rendered") }
			}
		})
	}
}


func TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 10 10
%%EndComments
%%Page: local 1
%%PageBoundingBox: 0 0 10 10
1 0 0 setrgbcolor 0 0 10 10 rectfill showpage
%%Page: distant 2
%%PageBoundingBox: 1000 1000 1010 1010
0 0 1 setrgbcolor 1000 1000 1010 1010 rectfill showpage
%%EOF
`)
	options := Options{MaxPixels: 1024}
	selected, info, err := RenderPNGPageSelection(source, options, "2")
	if err != nil { t.Fatalf("RenderPNGPageSelection(2): %v", err) }
	if len(selected) != 1 || info.Pages != 1 { t.Fatalf("selected pages=%d info.Pages=%d; want 1",len(selected),info.Pages) }
	decoded, err := png.Decode(bytes.NewReader(selected[0]))
	if err != nil { t.Fatalf("decode selected PNG: %v",err) }
	if got:=decoded.Bounds().Size(); got!=(image.Point{X:10,Y:10}) { t.Fatalf("selected bounds=%v; want 10x10",got) }
	if got:=color.RGBAModel.Convert(decoded.At(5,5)).(color.RGBA); got!=(color.RGBA{B:255,A:255}) { t.Fatalf("selected center=%+v; want opaque blue",got) }

	full, _, err := RenderPNGPages(source, Options{})
	if err != nil { t.Fatalf("RenderPNGPages without tight pixel budget: %v",err) }
	if len(full) != 2 || !bytes.Equal(selected[0],full[1]) {
		t.Fatal("selected remote page differs from page 2 of full render")
	}

	if _,_,err:=RenderPNGPageSelection(source,options,"1-2"); !errors.Is(err,raster.ErrImageTooLarge) {
		t.Fatalf("RenderPNGPageSelection(1-2) with distant pages error=%v; want ErrImageTooLarge",err)
	}
	if _,_,err:=RenderPNGPages(source,options); !errors.Is(err,raster.ErrImageTooLarge) {
		t.Fatalf("RenderPNGPages with distant second page error=%v; want ErrImageTooLarge",err)
	}
}

func TestExpandedPageBoundsForSelectionExcludesUnselectedPageBoxes(t *testing.T) {
	info := document.Info{
		PageDetails: []document.Page{
			{BoundingBox: &document.Box{LLX:0,LLY:0,URX:10,URY:10}},
			{BoundingBox: &document.Box{LLX:10000,LLY:10000,URX:11000,URY:11000}},
		},
	}
	documentBounds := document.Box{LLX:0,LLY:0,URX:10,URY:10}
	selection, err := parsePageSelection("2")
	if err != nil { t.Fatal(err) }
	got := expandedPageBoundsForSelection(info,documentBounds,selection)
	want := document.Box{LLX:10000,LLY:10000,URX:11000,URY:11000}
	if got != want { t.Fatalf("selected canvas bounds=%+v; want selected page bounds %+v",got,want) }
}


func TestPageRasterScaleForSelectionIgnoresUnselectedPageResolution(t *testing.T) {
	info := document.Info{
		PageDetails: []document.Page{
			{BoundingBox: &document.Box{LLX:0,LLY:0,URX:10,URY:10}},
			{BoundingBox: &document.Box{LLX:100,LLY:100,URX:101,URY:101}},
		},
	}
	options := Options{Width:100}
	documentBounds := document.Box{LLX:0,LLY:0,URX:10,URY:10}
	selection, err := parsePageSelection("1")
	if err != nil { t.Fatal(err) }
	selectedX, selectedY, err := pageRasterScaleForSelection(info,documentBounds,options,selection)
	if err != nil { t.Fatal(err) }
	allX, allY, err := pageRasterScale(info,documentBounds,options)
	if err != nil { t.Fatal(err) }
	if selectedX != 10 || selectedY != 10 { t.Fatalf("selected scale=(%v,%v); want (10,10)",selectedX,selectedY) }
	if allX != 100 || allY != 100 { t.Fatalf("all-page scale=(%v,%v); want (100,100)",allX,allY) }
}


func TestExpandedPageBoundsForAllPagesIncludesDocumentAndEveryPage(t *testing.T) {
	documentBounds := document.Box{LLX:0,LLY:0,URX:10,URY:10}
	info := document.Info{
		PageDetails: []document.Page{
			{BoundingBox:&document.Box{LLX:-20,LLY:5,URX:-10,URY:15}},
			{BoundingBox:&document.Box{LLX:100,LLY:-30,URX:120,URY:-10}},
		},
	}
	got := expandedPageBounds(info,documentBounds)
	want := document.Box{LLX:-20,LLY:-30,URX:120,URY:15}
	if got != want { t.Fatalf("expandedPageBounds()=%+v, want %+v",got,want) }
}


func TestRenderPagesFullSelectionUsesNonRecursivePageBounds(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 20 10
%%EndComments
%%Page: left 1
1 0 0 setrgbcolor 0 0 10 10 rectfill showpage
%%Page: right 2
0 0 1 setrgbcolor 10 0 20 10 rectfill showpage
%%EOF
`)
	pages, info, err := RenderPages(source, Options{})
	if err != nil { t.Fatalf("RenderPages: %v", err) }
	if len(pages) != 2 || info.Pages != 2 {
		t.Fatalf("RenderPages returned %d pages (info.Pages=%d), want 2",len(pages),info.Pages)
	}
	if pages[0] == nil || pages[1] == nil || pages[0].RGBA() == nil || pages[1].RGBA() == nil {
		t.Fatal("RenderPages returned a nil page surface")
	}
	if pages[0] == pages[1] { t.Fatal("RenderPages reused the same surface for both pages") }
}


// Explicit blank pages must retain their page numbers when followed by a
// painted final page that is delivered implicitly at end of input.
func TestSelectedBackendsCombineExplicitBlankPagesAndFinalUndeliveredPaintedPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 40 30
%%EndComments
%%Page: blank-one 1
showpage
%%Page: blank-two 2
0 0 1 setrgbcolor
2 setlinewidth
3 4 translate
showpage
%%Page: trailing-painted 3
1 0 0 setrgbcolor
newpath 8 6 moveto 32 6 lineto 32 24 lineto 8 24 lineto closepath fill
/Helvetica findfont 10 scalefont setfont
10 12 moveto (C) show
%%EOF
`)
	options := Options{Width: 80, Height: 60}

	fullPNG, pngInfo, err := RenderPNGPages(source, options)
	if err != nil { t.Fatalf("RenderPNGPages: %v", err) }
	fullJPEG, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil { t.Fatalf("RenderJPEGPages: %v", err) }
	fullSVG, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil { t.Fatalf("RenderSVGPages: %v", err) }
	var fullPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil { t.Fatalf("RenderPDF: %v", err) }
	if len(fullPNG) != 3 || pngInfo.Pages != 3 ||
		len(fullJPEG) != 3 || jpegInfo.Pages != 3 ||
		len(fullSVG) != 3 || svgInfo.Pages != 3 ||
		fullPDFInfo.Pages != 3 || strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 {
		t.Fatalf("full page counts PNG=%d/%d JPEG=%d/%d SVG=%d/%d PDF=%d; want 3 for every backend",
			len(fullPNG), pngInfo.Pages, len(fullJPEG), jpegInfo.Pages,
			len(fullSVG), svgInfo.Pages, fullPDFInfo.Pages)
	}

	for _, selection := range []string{"1", "2", "3", "1-3"} {
		t.Run(selection, func(t *testing.T) {
			indices := []int{0}
			if selection == "2" { indices = []int{1} }
			if selection == "3" { indices = []int{2} }
			if selection == "1-3" { indices = []int{0, 1, 2} }

			selectedPNG, pngSelectionInfo, err := RenderPNGPageSelection(source, options, selection)
			if err != nil { t.Fatalf("RenderPNGPageSelection: %v", err) }
			selectedJPEG, jpegSelectionInfo, err := RenderJPEGPageSelection(source, 95, color.White, options, selection)
			if err != nil { t.Fatalf("RenderJPEGPageSelection: %v", err) }
			selectedSVG, svgSelectionInfo, err := RenderSVGPageSelection(source, Options{}, selection)
			if err != nil { t.Fatalf("RenderSVGPageSelection: %v", err) }
			var selectedPDF bytes.Buffer
			pdfSelectionInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, selection)
			if err != nil { t.Fatalf("RenderPDFPageSelection: %v", err) }

			want := len(indices)
			if len(selectedPNG) != want || pngSelectionInfo.Pages != want ||
				len(selectedJPEG) != want || jpegSelectionInfo.Pages != want ||
				len(selectedSVG) != want || svgSelectionInfo.Pages != want ||
				pdfSelectionInfo.Pages != want ||
				strings.Count(selectedPDF.String(), "/Type /Page /Parent") != want {
				t.Fatalf("selected %q counts PNG=%d/%d JPEG=%d/%d SVG=%d/%d PDF=%d; want %d",
					selection, len(selectedPNG), pngSelectionInfo.Pages,
					len(selectedJPEG), jpegSelectionInfo.Pages,
					len(selectedSVG), svgSelectionInfo.Pages, pdfSelectionInfo.Pages, want)
			}
			for outputIndex, sourceIndex := range indices {
				if !bytes.Equal(selectedPNG[outputIndex], fullPNG[sourceIndex]) {
					t.Errorf("selected PNG page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(selectedJPEG[outputIndex], fullJPEG[sourceIndex]) {
					t.Errorf("selected JPEG page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(selectedSVG[outputIndex], fullSVG[sourceIndex]) {
					t.Errorf("selected SVG page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(
					pdfPageContentForSelectionTest(t, selectedPDF.Bytes(), 3+2*outputIndex),
					pdfPageContentForSelectionTest(t, fullPDF.Bytes(), 3+2*sourceIndex),
				) {
					t.Errorf("selected PDF page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
			}
		})
	}
}

// State changes and an unpainted path after the final showpage do not create
// another visible page merely because the interpreter's graphics state changed.
func TestStateOnlyTrailingContentDoesNotCreateUndeliveredPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 12 12
%%EndComments
1 0 0 setrgbcolor
2 2 8 8 rectfill
showpage
0 0 1 setrgbcolor
3 setlinewidth
4 5 translate
newpath 1 1 moveto 10 10 lineto
%%EOF
`)

	pages, info, err := RenderPages(source, Options{})
	if err != nil { t.Fatalf("RenderPages: %v", err) }
	if len(pages) != 1 || info.Pages != 1 {
		t.Fatalf("RenderPages returned %d pages (info.Pages=%d); want only the explicitly delivered page",
			len(pages), info.Pages)
	}
	pngPages, pngInfo, err := RenderPNGPages(source, Options{})
	if err != nil { t.Fatalf("RenderPNGPages: %v", err) }
	jpegPages, jpegInfo, err := RenderJPEGPages(source, 95, color.White, Options{})
	if err != nil { t.Fatalf("RenderJPEGPages: %v", err) }
	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil { t.Fatalf("RenderSVGPages: %v", err) }
	var pdf bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdf, Options{})
	if err != nil { t.Fatalf("RenderPDF: %v", err) }
	if len(pngPages) != 1 || pngInfo.Pages != 1 ||
		len(jpegPages) != 1 || jpegInfo.Pages != 1 ||
		len(svgPages) != 1 || svgInfo.Pages != 1 ||
		pdfInfo.Pages != 1 || strings.Count(pdf.String(), "/Type /Page /Parent") != 1 {
		t.Fatalf("state-only tail created a page: PNG=%d/%d JPEG=%d/%d SVG=%d/%d PDF=%d",
			len(pngPages), pngInfo.Pages, len(jpegPages), jpegInfo.Pages,
			len(svgPages), svgInfo.Pages, pdfInfo.Pages)
	}
	if _, _, err := RenderPNGPageSelection(source, Options{}, "2"); err == nil {
		t.Fatal("RenderPNGPageSelection accepted nonexistent state-only trailing page 2")
	}
	if _, _, err := RenderSVGPageSelection(source, Options{}, "2"); err == nil {
		t.Fatal("RenderSVGPageSelection accepted nonexistent state-only trailing page 2")
	}
	var selectedPDF bytes.Buffer
	if _, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "2"); err == nil {
		t.Fatal("RenderPDFPageSelection accepted nonexistent state-only trailing page 2")
	}
}


// A DSC page-count declaration and its %%Page metadata are advisory: the
// interpreter's delivered pages determine actual output counts and selection.
func TestDeclaredDSCPageCountDoesNotLimitDeliveredPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 1
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: declared-one 1
1 0 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 10 scalefont setfont
2 10 moveto (A) show
showpage
%%Page: declared-two 2
0 0 1 setrgbcolor 10 1 8 8 rectfill
/Courier findfont 10 scalefont setfont
11 10 moveto (B) show
showpage
0 1 0 setrgbcolor 5 10 8 8 rectfill
/Times-Roman findfont 10 scalefont setfont
6 19 moveto (C) show
%%EOF
`)
	options := Options{Width: 40, Height: 40}

	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("document.Parse: %v", err)
	}
	if metadata.Pages != 1 || len(metadata.PageDetails) != 2 {
		t.Fatalf("DSC metadata pages=%d page sections=%d; want declared 1 and two %%Page sections",
			metadata.Pages, len(metadata.PageDetails))
	}

	fullRaster, rasterInfo, err := RenderPages(source, options)
	if err != nil {
		t.Fatalf("RenderPages: %v", err)
	}
	if len(fullRaster) != 3 || rasterInfo.Pages != 3 || rasterInfo.Pages == metadata.Pages {
		t.Fatalf("raster actual pages=%d info.Pages=%d, DSC declared=%d; want 3 actual pages",
			len(fullRaster), rasterInfo.Pages, metadata.Pages)
	}

	fullPNG, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, options, "3")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection(3): %v", err)
	}
	if len(fullPNG) != 3 || pngInfo.Pages != 3 || len(selectedPNG) != 1 ||
		selectedPNGInfo.Pages != 1 || !bytes.Equal(selectedPNG[0], fullPNG[2]) {
		t.Fatalf("PNG declared/actual page mismatch: full=%d/%d selected=%d/%d; want 3/3 and selected page 3 parity",
			len(fullPNG), pngInfo.Pages, len(selectedPNG), selectedPNGInfo.Pages)
	}

	fullJPEG, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 95, color.White, options, "3")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection(3): %v", err)
	}
	if len(fullJPEG) != 3 || jpegInfo.Pages != 3 || len(selectedJPEG) != 1 ||
		selectedJPEGInfo.Pages != 1 || !bytes.Equal(selectedJPEG[0], fullJPEG[2]) {
		t.Fatalf("JPEG declared/actual page mismatch: full=%d/%d selected=%d/%d; want 3/3 and selected page 3 parity",
			len(fullJPEG), jpegInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages)
	}

	fullSVG, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, "3")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection(3): %v", err)
	}
	if len(fullSVG) != 3 || svgInfo.Pages != 3 || len(selectedSVG) != 1 ||
		selectedSVGInfo.Pages != 1 || !bytes.Equal(selectedSVG[0], fullSVG[2]) {
		t.Fatalf("SVG declared/actual page mismatch: full=%d/%d selected=%d/%d; want 3/3 and selected page 3 parity",
			len(fullSVG), svgInfo.Pages, len(selectedSVG), selectedSVGInfo.Pages)
	}
	if !strings.Contains(string(selectedSVG[0]), ">C</text>") ||
		strings.Contains(string(selectedSVG[0]), ">A</text>") ||
		strings.Contains(string(selectedSVG[0]), ">B</text>") {
		t.Fatalf("selected SVG page 3 does not isolate trailing glyph C: %s", selectedSVG[0])
	}

	var fullPDF, selectedPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "3")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(3): %v", err)
	}
	if fullPDFInfo.Pages != 3 || strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 ||
		selectedPDFInfo.Pages != 1 || strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 {
		t.Fatalf("PDF declared/actual page mismatch: full=%d selected=%d; want 3 and 1",
			fullPDFInfo.Pages, selectedPDFInfo.Pages)
	}
	if !strings.Contains(selectedPDF.String(), "(C) Tj") &&
		!strings.Contains(selectedPDF.String(), "<43> Tj") {
		t.Fatalf("selected PDF page 3 is missing glyph C: %s", selectedPDF.String())
	}
	if strings.Contains(selectedPDF.String(), "(A) Tj") ||
		strings.Contains(selectedPDF.String(), "<41> Tj") ||
		strings.Contains(selectedPDF.String(), "(B) Tj") ||
		strings.Contains(selectedPDF.String(), "<42> Tj") {
		t.Fatalf("selected PDF page 3 leaked earlier-page text: %s", selectedPDF.String())
	}
}

// DSC PageOrder and ordinal metadata describe file ordering; they must not
// cause page-selection APIs to reorder execution-delivered pages by ordinal.
func TestDescendingDSCPageOrderPreservesExecutionAndSelectionOrder(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%PageOrder: Descend
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: back-cover 3
1 0 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 10 scalefont setfont
2 10 moveto (A) show
showpage
%%Page: middle 2
0 1 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 10 scalefont setfont
2 10 moveto (B) show
showpage
%%Page: front-cover 1
0 0 1 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 10 scalefont setfont
2 10 moveto (C) show
showpage
%%EOF
`)
	options := Options{Width: 20, Height: 20}

	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("document.Parse: %v", err)
	}
	if metadata.PageOrder != "Descend" || len(metadata.PageDetails) != 3 {
		t.Fatalf("DSC ordering metadata = %q with %d pages; want Descend and 3",
			metadata.PageOrder, len(metadata.PageDetails))
	}
	wantLabels := []string{"back-cover", "middle", "front-cover"}
	wantOrdinals := []int{3, 2, 1}
	for i, page := range metadata.PageDetails {
		if page.Label != wantLabels[i] || page.Ordinal != wantOrdinals[i] {
			t.Fatalf("DSC page metadata[%d] = label %q ordinal %d; want %q ordinal %d",
				i, page.Label, page.Ordinal, wantLabels[i], wantOrdinals[i])
		}
	}

	fullPNG, fullPNGInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, options, "1")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection(1): %v", err)
	}
	if len(fullPNG) != 3 || fullPNGInfo.Pages != 3 || len(selectedPNG) != 1 ||
		selectedPNGInfo.Pages != 1 || !bytes.Equal(selectedPNG[0], fullPNG[0]) {
		t.Fatalf("PNG execution order/selection mismatch: full=%d/%d selected=%d/%d",
			len(fullPNG), fullPNGInfo.Pages, len(selectedPNG), selectedPNGInfo.Pages)
	}
	firstPNG, err := png.Decode(bytes.NewReader(selectedPNG[0]))
	if err != nil {
		t.Fatalf("decode selected first PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(firstPNG.At(4, 4)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("selected page 1 center = %v; want first executed red page (ordinal 3)", got)
	}

	fullJPEG, fullJPEGInfo, err := RenderJPEGPages(source, 100, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 100, color.White, options, "1")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection(1): %v", err)
	}
	if len(fullJPEG) != 3 || fullJPEGInfo.Pages != 3 || len(selectedJPEG) != 1 ||
		selectedJPEGInfo.Pages != 1 || !bytes.Equal(selectedJPEG[0], fullJPEG[0]) {
		t.Fatalf("JPEG execution order/selection mismatch: full=%d/%d selected=%d/%d",
			len(fullJPEG), fullJPEGInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages)
	}
	firstJPEG, err := jpeg.Decode(bytes.NewReader(selectedJPEG[0]))
	if err != nil {
		t.Fatalf("decode selected first JPEG: %v", err)
	}
	if got := color.RGBAModel.Convert(firstJPEG.At(4, 4)).(color.RGBA); got.R < 200 || got.G > 80 || got.B > 80 {
		t.Fatalf("selected JPEG page 1 center = %v; want first executed red page (ordinal 3)", got)
	}

	fullSVG, fullSVGInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, "1")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection(1): %v", err)
	}
	if len(fullSVG) != 3 || fullSVGInfo.Pages != 3 || len(selectedSVG) != 1 ||
		selectedSVGInfo.Pages != 1 || !bytes.Equal(selectedSVG[0], fullSVG[0]) ||
		!strings.Contains(string(selectedSVG[0]), ">A</text>") ||
		strings.Contains(string(selectedSVG[0]), ">C</text>") {
		t.Fatalf("SVG selection 1 did not preserve first executed page: %s", selectedSVG[0])
	}

	var fullPDF, selectedPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(1): %v", err)
	}
	if fullPDFInfo.Pages != 3 || selectedPDFInfo.Pages != 1 ||
		strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 ||
		strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 ||
		!strings.Contains(selectedPDF.String(), "<41> Tj") ||
		strings.Contains(selectedPDF.String(), "<43> Tj") {
		t.Fatalf("PDF selection 1 did not preserve first executed page: %s", selectedPDF.String())
	}

	// Selection indices are execution-order positions, not DSC ordinals.
	// Exercise the middle and final delivered pages as well as the first.
	for _, page := range []struct {
		selection string
		glyph     string
		svgText   string
		other     []string
	}{
		{selection: "2", glyph: "<42> Tj", svgText: "B", other: []string{"<41> Tj", "<43> Tj"}},
		{selection: "3", glyph: "<43> Tj", svgText: "C", other: []string{"<41> Tj", "<42> Tj"}},
	} {
		t.Run("selection_"+page.selection, func(t *testing.T) {
			selectedPNG, pngInfo, err := RenderPNGPageSelection(source, options, page.selection)
			if err != nil {
				t.Fatalf("RenderPNGPageSelection(%s): %v", page.selection, err)
			}
			selectedJPEG, jpegInfo, err := RenderJPEGPageSelection(source, 100, color.White, options, page.selection)
			if err != nil {
				t.Fatalf("RenderJPEGPageSelection(%s): %v", page.selection, err)
			}
			selectedSVG, svgInfo, err := RenderSVGPageSelection(source, Options{}, page.selection)
			if err != nil {
				t.Fatalf("RenderSVGPageSelection(%s): %v", page.selection, err)
			}
			var selectedPDF bytes.Buffer
			pdfInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, page.selection)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", page.selection, err)
			}
			if len(selectedPNG) != 1 || pngInfo.Pages != 1 ||
				len(selectedJPEG) != 1 || jpegInfo.Pages != 1 ||
				len(selectedSVG) != 1 || svgInfo.Pages != 1 ||
				pdfInfo.Pages != 1 ||
				strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 {
				t.Fatalf("selection %s page counts PNG=%d/%d JPEG=%d/%d SVG=%d/%d PDF=%d",
					page.selection, len(selectedPNG), pngInfo.Pages, len(selectedJPEG), jpegInfo.Pages,
					len(selectedSVG), svgInfo.Pages, pdfInfo.Pages)
			}
			sourceIndex := 0
			if page.selection == "2" {
				sourceIndex = 1
			} else {
				sourceIndex = 2
			}
			if !bytes.Equal(selectedPNG[0], fullPNG[sourceIndex]) ||
				!bytes.Equal(selectedJPEG[0], fullJPEG[sourceIndex]) ||
				!bytes.Equal(selectedSVG[0], fullSVG[sourceIndex]) {
				t.Fatalf("selection %s differs from full-render execution page %d", page.selection, sourceIndex+1)
			}
			if !strings.Contains(string(selectedSVG[0]), ">"+page.svgText+"</text>") {
				t.Fatalf("SVG selection %s lacks execution-page text %q: %s", page.selection, page.svgText, selectedSVG[0])
			}
			pdfContent := pdfPageContentForSelectionTest(t, selectedPDF.Bytes(), 3)
			if !bytes.Contains(pdfContent, []byte(page.glyph)) {
				t.Fatalf("PDF selection %s content lacks execution-page glyph %s: %s", page.selection, page.glyph, pdfContent)
			}
			for _, glyph := range page.other {
				if bytes.Contains(pdfContent, []byte(glyph)) {
					t.Errorf("PDF selection %s unexpectedly contains glyph %s", page.selection, glyph)
				}
			}
		})
	}
}

// Explicit showpage calls must deliver blank pages even when they contain no
// visible pixels. State-only operators on a blank page must not cause it to be
// merged with its neighbors or omitted by any selected-page backend.
func TestSelectedBackendsPreserveConsecutiveExplicitBlankPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 40 30
%%EndComments
%%Page: blank-one 1
showpage
%%Page: blank-two 2
0 0 1 setrgbcolor
2 setlinewidth
3 4 translate
showpage
%%Page: painted 3
1 0 0 setrgbcolor
newpath 8 6 moveto 32 6 lineto 32 24 lineto 8 24 lineto closepath fill
showpage
%%EOF
`)
	options := Options{Width: 80, Height: 60}

	fullPNG, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	fullJPEG, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(fullPNG) != 3 || pngInfo.Pages != 3 || len(fullJPEG) != 3 || jpegInfo.Pages != 3 {
		t.Fatalf("full raster pages PNG=%d/%d JPEG=%d/%d; want 3 each", len(fullPNG), pngInfo.Pages, len(fullJPEG), jpegInfo.Pages)
	}
	for index := 0; index < 2; index++ {
		decoded, decodeErr := png.Decode(bytes.NewReader(fullPNG[index]))
		if decodeErr != nil {
			t.Fatalf("decode blank PNG page %d: %v", index+1, decodeErr)
		}
		if got := color.RGBAModel.Convert(decoded.At(40, 30)).(color.RGBA).A; got != 0 {
			t.Errorf("blank PNG page %d center alpha = %d; want transparent", index+1, got)
		}
		jpegPage, decodeErr := jpeg.Decode(bytes.NewReader(fullJPEG[index]))
		if decodeErr != nil {
			t.Fatalf("decode blank JPEG page %d: %v", index+1, decodeErr)
		}
		if got := color.RGBAModel.Convert(jpegPage.At(40, 30)).(color.RGBA); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
			t.Errorf("blank JPEG page %d center = %+v; want opaque white", index+1, got)
		}
	}

	fullSVG, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(fullSVG) != 3 || svgInfo.Pages != 3 {
		t.Fatalf("full SVG pages = %d, info.Pages = %d; want 3", len(fullSVG), svgInfo.Pages)
	}
	for index := 0; index < 2; index++ {
		var document struct{}
		if err := xml.Unmarshal(fullSVG[index], &document); err != nil {
			t.Fatalf("blank SVG page %d is not well-formed XML: %v", index+1, err)
		}
		if bytes.Contains(fullSVG[index], []byte("<path")) || bytes.Contains(fullSVG[index], []byte("<image")) {
			t.Errorf("blank SVG page %d unexpectedly contains painted content: %s", index+1, fullSVG[index])
		}
	}

	var fullPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if fullPDFInfo.Pages != 3 || strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 {
		t.Fatalf("full PDF pages = %d, page objects = %d; want 3", fullPDFInfo.Pages, strings.Count(fullPDF.String(), "/Type /Page /Parent"))
	}

	for _, selection := range []string{"1", "2", "1-2", "3,2,1"} {
		t.Run(selection, func(t *testing.T) {
			indices := []int{0}
			switch selection {
			case "2":
				indices = []int{1}
			case "1-2":
				indices = []int{0, 1}
			case "3,2,1":
				indices = []int{2, 1, 0}
			}
			selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, options, selection)
			if err != nil {
				t.Fatalf("RenderPNGPageSelection: %v", err)
			}
			selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 95, color.White, options, selection)
			if err != nil {
				t.Fatalf("RenderJPEGPageSelection: %v", err)
			}
			if len(selectedPNG) != len(indices) || selectedPNGInfo.Pages != len(indices) ||
				len(selectedJPEG) != len(indices) || selectedJPEGInfo.Pages != len(indices) {
				t.Fatalf("selected raster pages PNG=%d/%d JPEG=%d/%d; want %d",
					len(selectedPNG), selectedPNGInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages, len(indices))
			}

			selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, selection)
			if err != nil {
				t.Fatalf("RenderSVGPageSelection: %v", err)
			}
			if len(selectedSVG) != len(indices) || selectedSVGInfo.Pages != len(indices) {
				t.Fatalf("selected SVG pages = %d, info.Pages = %d; want %d", len(selectedSVG), selectedSVGInfo.Pages, len(indices))
			}

			var selectedPDF bytes.Buffer
			selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, selection)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection: %v", err)
			}
			if selectedPDFInfo.Pages != len(indices) || strings.Count(selectedPDF.String(), "/Type /Page /Parent") != len(indices) {
				t.Fatalf("selected PDF pages = %d, page objects = %d; want %d",
					selectedPDFInfo.Pages, strings.Count(selectedPDF.String(), "/Type /Page /Parent"), len(indices))
			}

			for outputIndex, sourceIndex := range indices {
				if !bytes.Equal(selectedPNG[outputIndex], fullPNG[sourceIndex]) {
					t.Errorf("selected PNG output page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(selectedJPEG[outputIndex], fullJPEG[sourceIndex]) {
					t.Errorf("selected JPEG output page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(selectedSVG[outputIndex], fullSVG[sourceIndex]) {
					t.Errorf("selected SVG output page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(
					pdfPageContentForSelectionTest(t, selectedPDF.Bytes(), 3+2*outputIndex),
					pdfPageContentForSelectionTest(t, fullPDF.Bytes(), 3+2*sourceIndex),
				) {
					t.Errorf("selected PDF output page %d differs from full page %d", outputIndex+1, sourceIndex+1)
				}
			}
		})
	}
}


func TestRenderNegativeDimensionRectanglesAcrossBackends(t *testing.T) {
	tests := []struct {
		name       string
		negative   string
		normalized string
		paint      string
		pdfPaint   string
	}{
		{name: "rectfill negative width", negative: "6 2 -4 4 rectfill", normalized: "2 2 4 4 rectfill", paint: "fill=\"#000000\"", pdfPaint: "f"},
		{name: "rectfill negative height", negative: "2 6 4 -4 rectfill", normalized: "2 2 4 4 rectfill", paint: "fill=\"#000000\"", pdfPaint: "f"},
		{name: "rectfill negative width and height", negative: "6 6 -4 -4 rectfill", normalized: "2 2 4 4 rectfill", paint: "fill=\"#000000\"", pdfPaint: "f"},
		{name: "rectstroke negative width", negative: "6 2 -4 4 rectstroke", normalized: "2 2 4 4 rectstroke", paint: "stroke=\"#000000\"", pdfPaint: "S"},
		{name: "rectstroke negative height", negative: "2 6 4 -4 rectstroke", normalized: "2 2 4 4 rectstroke", paint: "stroke=\"#000000\"", pdfPaint: "S"},
		{name: "rectstroke negative width and height", negative: "6 6 -4 -4 rectstroke", normalized: "2 2 4 4 rectstroke", paint: "stroke=\"#000000\"", pdfPaint: "S"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			makeSource := func(rect string) []byte {
				return []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 12 12\n" + rect + "\n%%EOF\n")
			}
			negativeSource := makeSource(test.negative)
			normalizedSource := makeSource(test.normalized)

			negativeSurface, _, err := Render(negativeSource, Options{})
			if err != nil { t.Fatalf("Render(negative): %v", err) }
			normalizedSurface, _, err := Render(normalizedSource, Options{})
			if err != nil { t.Fatalf("Render(normalized): %v", err) }
			if !bytes.Equal(negativeSurface.RGBA().Pix, normalizedSurface.RGBA().Pix) {
				t.Fatalf("negative-dimension raster differs from equivalent positive rectangle")
			}

			var svg bytes.Buffer
			if _, err := RenderSVG(negativeSource, &svg, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			if !strings.Contains(svg.String(), "<path ") || !strings.Contains(svg.String(), test.paint) {
				t.Fatalf("SVG omitted negative-dimension rectangle vector paint (%s): %s", test.paint, svg.String())
			}

			var pdf bytes.Buffer
			if _, err := RenderPDF(negativeSource, &pdf, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			operators, err := pdfContentOperators(pdf.String())
			if err != nil { t.Fatalf("read PDF content operators: %v", err) }
			if !containsString(operators, test.pdfPaint) {
				t.Fatalf("PDF omitted expected rectangle paint operator %q: %v", test.pdfPaint, operators)
			}
			if !containsString(operators, "m") || !containsString(operators, "l") || !containsString(operators, "h") {
				t.Fatalf("PDF omitted closed rectangle path operators: %v", operators)
			}
		})
	}
}



func vectorPathCoordinateValues(tokens []string) ([]float64, error) {
	var values []float64
	var operands []float64
	for _, token := range tokens {
		if value, err := strconv.ParseFloat(token, 64); err == nil {
			operands = append(operands, value)
			continue
		}

		count := 0
		switch token {
		case "m", "l":
			count = 2
		case "c":
			count = 6
		}
		if count != 0 {
			if len(operands) < count {
				return nil, fmt.Errorf("path operator %q has only %d preceding numeric operands", token, len(operands))
			}
			values = append(values, operands[len(operands)-count:]...)
		}
		// Every PDF operator consumes its operand stack. In particular,
		// graphics-state operators such as J, j, and M must not be mistaken
		// for path coordinates by a later m/l/c operator.
		operands = operands[:0]
	}
	sort.Float64s(values)
	return values, nil
}

func svgPathCoordinateValues(data string) ([]float64, error) {
	// SVG path data places commands before their parameters, unlike PDF
	// content streams. Tokenize command letters and numbers independently so
	// both spaced and compact forms (for example, "M1,2L3,4") are accepted.
	tokens := make([]string, 0, len(data)/2)
	for index := 0; index < len(data); {
		char := data[index]
		if char == ',' || char == ' ' || char == '\n' || char == '\r' || char == '\t' {
			index++
			continue
		}
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
			tokens = append(tokens, string(char))
			index++
			continue
		}

		start := index
		if char == '+' || char == '-' {
			index++
		}
		digits := 0
		for index < len(data) && data[index] >= '0' && data[index] <= '9' {
			index++
			digits++
		}
		if index < len(data) && data[index] == '.' {
			index++
			for index < len(data) && data[index] >= '0' && data[index] <= '9' {
				index++
				digits++
			}
		}
		if digits == 0 {
			return nil, fmt.Errorf("invalid SVG path data near %q", data[start:])
		}
		if index < len(data) && (data[index] == 'e' || data[index] == 'E') {
			exponent := index
			index++
			if index < len(data) && (data[index] == '+' || data[index] == '-') {
				index++
			}
			exponentDigits := 0
			for index < len(data) && data[index] >= '0' && data[index] <= '9' {
				index++
				exponentDigits++
			}
			if exponentDigits == 0 {
				return nil, fmt.Errorf("invalid SVG exponent near %q", data[exponent:])
			}
		}
		tokens = append(tokens, data[start:index])
	}

	var values []float64
	for index := 0; index < len(tokens); {
		command := tokens[index]
		index++
		count := 0
		switch command {
		case "M", "m", "L", "l":
			count = 2
		case "C", "c":
			count = 6
		case "Z", "z":
			continue
		default:
			return nil, fmt.Errorf("unsupported SVG path command %q", command)
		}

		start := index
		for index < len(tokens) {
			token := tokens[index]
			if len(token) == 1 && ((token[0] >= 'A' && token[0] <= 'Z') || (token[0] >= 'a' && token[0] <= 'z')) {
				break
			}
			index++
		}
		if (index-start)%count != 0 {
			return nil, fmt.Errorf("SVG path command %q has %d parameters; expected a multiple of %d", command, index-start, count)
		}
		for _, raw := range tokens[start:index] {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return nil, fmt.Errorf("parse SVG path coordinate %q: %w", raw, err)
			}
			values = append(values, value)
		}
	}
	sort.Float64s(values)
	return values, nil
}

func TestSVGPathCoordinateValues(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []float64
	}{
		{name: "spaced commands", data: "M 1 2 L 3 4 Z", want: []float64{1, 2, 3, 4}},
		{name: "compact commands and commas", data: "M1,2L3,4z", want: []float64{1, 2, 3, 4}},
		{name: "relative cubic curve", data: "m-1.5,2e1c3,4,5,6,7,8", want: []float64{-1.5, 3, 4, 5, 6, 7, 8, 20}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := svgPathCoordinateValues(test.data)
			if err != nil {
				t.Fatalf("svgPathCoordinateValues(%q): %v", test.data, err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("coordinates = %v; want %v", got, test.want)
			}
		})
	}

	for _, data := range []string{"M 1", "M 1 2 Q 3 4 5 6", "M 1e 2"} {
		t.Run("invalid/"+data, func(t *testing.T) {
			if _, err := svgPathCoordinateValues(data); err == nil {
				t.Fatalf("svgPathCoordinateValues(%q) succeeded; want error", data)
			}
		})
	}
}

func svgFirstPathCoordinates(source string) ([]float64, error) {
	start := strings.Index(source, "<path d=\"")
	if start < 0 {
		return nil, fmt.Errorf("SVG path data not found")
	}
	start += len("<path d=\"")
	end := strings.Index(source[start:], "\"")
	if end < 0 {
		return nil, fmt.Errorf("SVG path data terminator not found")
	}
	return svgPathCoordinateValues(source[start : start+end])
}

func TestVectorPathCoordinateValuesIgnoreInterleavedPDFOperators(t *testing.T) {
	tokens := []string{"2", "3", "m", "4", "5", "l", "2", "J", "1", "j", "10", "M", "6", "7", "l", "S"}
	got, err := vectorPathCoordinateValues(tokens)
	if err != nil {
		t.Fatalf("vectorPathCoordinateValues: %v", err)
	}
	want := []float64{2, 3, 4, 5, 6, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("path coordinates = %v; want %v", got, want)
	}
}

func TestPDFPathCoordinatesIgnoreStrokeStateOperators(t *testing.T) {
	source := "%PDF-1.4\nstream\n2 3 m 4 5 l 2 J 1 j 10 M 6 7 l S\nendstream\n%%EOF"
	got, err := pdfPathCoordinates(source)
	if err != nil {
		t.Fatalf("pdfPathCoordinates with interleaved stroke state: %v", err)
	}
	want := []float64{2, 3, 4, 5, 6, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PDF path coordinates = %v; want %v", got, want)
	}
}

func pdfPathCoordinates(source string) ([]float64, error) {
	operators, err := pdfContentOperators(source)
	if err != nil { return nil, err }
	return vectorPathCoordinateValues(operators)
}

func TestRenderNegativeDimensionRectanglesUnderAffineCTMs(t *testing.T) {
	transforms := []struct {
		name   string
		matrix string
	}{
		{name: "translated", matrix: "[1 0 0 1 3 2] concat"},
		{name: "rotated", matrix: "[0 1 -1 0 12 0] concat"},
		{name: "sheared", matrix: "[1 0.5 0.25 1 2 1] concat"},
		{name: "reflected", matrix: "[-1 0 0 1 14 0] concat"},
	}
	rectangles := []struct {
		name       string
		negative   string
		normalized string
		paint      string
	}{
		{name: "rectfill", negative: "6 2 -4 4 rectfill", normalized: "2 2 4 4 rectfill", paint: "f"},
		{name: "rectstroke", negative: "6 2 -4 4 rectstroke", normalized: "2 2 4 4 rectstroke", paint: "S"},
	}

	for _, transform := range transforms {
		for _, rectangle := range rectangles {
			t.Run(transform.name+"/"+rectangle.name, func(t *testing.T) {
				makeSource := func(rect string) []byte {
					return []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 16 16\n" + transform.matrix + "\n" + rect + "\n%%EOF\n")
				}
				negativeSource := makeSource(rectangle.negative)
				normalizedSource := makeSource(rectangle.normalized)

				negativeSurface, _, err := Render(negativeSource, Options{})
				if err != nil { t.Fatalf("Render(negative): %v", err) }
				normalizedSurface, _, err := Render(normalizedSource, Options{})
				if err != nil { t.Fatalf("Render(normalized): %v", err) }
				if !bytes.Equal(negativeSurface.RGBA().Pix, normalizedSurface.RGBA().Pix) {
					t.Fatalf("negative rectangle raster differs under %s CTM", transform.name)
				}

				var negativeSVG, normalizedSVG bytes.Buffer
				if _, err := RenderSVG(negativeSource, &negativeSVG, Options{}); err != nil {
					t.Fatalf("RenderSVG(negative): %v", err)
				}
				if _, err := RenderSVG(normalizedSource, &normalizedSVG, Options{}); err != nil {
					t.Fatalf("RenderSVG(normalized): %v", err)
				}
				if !strings.Contains(negativeSVG.String(), "<path ") || !strings.Contains(normalizedSVG.String(), "<path ") {
					t.Fatalf("SVG omitted %s path under %s CTM", rectangle.name, transform.name)
				}

				negativeSVGCoordinates, err := svgFirstPathCoordinates(negativeSVG.String())
				if err != nil { t.Fatalf("negative SVG path coordinates: %v", err) }
				normalizedSVGCoordinates, err := svgFirstPathCoordinates(normalizedSVG.String())
				if err != nil { t.Fatalf("normalized SVG path coordinates: %v", err) }
				if !reflect.DeepEqual(negativeSVGCoordinates, normalizedSVGCoordinates) {
					t.Fatalf("SVG path coordinates differ under %s CTM: negative=%v normalized=%v", transform.name, negativeSVGCoordinates, normalizedSVGCoordinates)
				}

				var negativePDF, normalizedPDF bytes.Buffer
				if _, err := RenderPDF(negativeSource, &negativePDF, Options{}); err != nil {
					t.Fatalf("RenderPDF(negative): %v", err)
				}
				if _, err := RenderPDF(normalizedSource, &normalizedPDF, Options{}); err != nil {
					t.Fatalf("RenderPDF(normalized): %v", err)
				}
				negativeOps, err := pdfContentOperators(negativePDF.String())
				if err != nil { t.Fatalf("negative PDF content: %v", err) }
				normalizedOps, err := pdfContentOperators(normalizedPDF.String())
				if err != nil { t.Fatalf("normalized PDF content: %v", err) }
				for _, ops := range [][]string{negativeOps, normalizedOps} {
					if !containsString(ops, rectangle.paint) || !containsString(ops, "m") || !containsString(ops, "l") || !containsString(ops, "h") {
						t.Fatalf("PDF omitted expected %s closed path under %s CTM: %v", rectangle.name, transform.name, ops)
					}
				}

				negativePDFCoordinates, err := pdfPathCoordinates(negativePDF.String())
				if err != nil { t.Fatalf("negative PDF path coordinates: %v", err) }
				normalizedPDFCoordinates, err := pdfPathCoordinates(normalizedPDF.String())
				if err != nil { t.Fatalf("normalized PDF path coordinates: %v", err) }
				if !reflect.DeepEqual(negativePDFCoordinates, normalizedPDFCoordinates) {
					t.Fatalf("PDF path coordinates differ under %s CTM: negative=%v normalized=%v", transform.name, negativePDFCoordinates, normalizedPDFCoordinates)
				}
			})
		}
	}
}


// TestOrderedPaintEventsPreserveImageTextAndVectorOrder protects the shared
// event stream consumed by SVG and PDF serializers. Image, text, and vector
// paints must retain their original PostScript order when merged from the
// graphics state's independent snapshot collections.
func TestOrderedPaintEventsPreserveImageTextAndVectorOrder(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.DrawImage(1, 1, 8, graphics.Identity(), []byte{0xFF}); err != nil {
		t.Fatal(err)
	}
	font, err := graphics.NewFont("Helvetica", graphics.Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(8, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}

	events := orderedPaintEvents(state)
	if len(events) != 3 {
		t.Fatalf("ordered paint event count = %d; want image, text, and vector events", len(events))
	}
	if events[0].image == nil || events[1].text == nil || events[2].paint == nil {
		t.Fatalf("event types are not in PostScript paint order: %#v", events)
	}
	for i := 1; i < len(events); i++ {
		if events[i-1].sequence >= events[i].sequence {
			t.Fatalf("event sequence is not strictly increasing: %d then %d", events[i-1].sequence, events[i].sequence)
		}
	}

	svg, err := renderSVGDocument(events, 16, 16)
	if err != nil {
		t.Fatalf("renderSVGDocument: %v", err)
	}
	source := string(svg)
	imageIndex := strings.Index(source, "<image ")
	textIndex := strings.Index(source, "<text ")
	pathIndex := strings.Index(source, "<path ")
	if imageIndex < 0 || textIndex < 0 || pathIndex < 0 {
		t.Fatalf("SVG omitted a paint event: image=%d text=%d path=%d; SVG=%s", imageIndex, textIndex, pathIndex, source)
	}
	if !(imageIndex < textIndex && textIndex < pathIndex) {
		t.Fatalf("SVG paint order changed: image=%d text=%d path=%d", imageIndex, textIndex, pathIndex)
	}

	if got := orderedPaintEvents(nil); got != nil {
		t.Fatalf("orderedPaintEvents(nil) = %#v; want nil", got)
	}
}


// TestRenderMultiPageVectorBackendsKeepMixedPaintOrderPageLocal exercises
// different image/text/vector paint orders on consecutive showpage-delivered
// pages. Each vector backend must serialize only that page's paint events.
func TestRenderMultiPageVectorBackendsKeepMixedPaintOrderPageLocal(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: image-text-vector 1
1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <00> } true 3 colorimage
/Helvetica findfont 10 scalefont setfont
0 1 moveto (A) show
1 1 6 6 rectfill
showpage
%%Page: vector-image-text 2
0 0 1 setrgbcolor
1 1 6 6 rectfill
1 1 8 [1 0 0 1 1 1] { <00> } { <ff> } { <00> } true 3 colorimage
/Helvetica findfont 10 scalefont setfont
0 1 moveto (B) show
showpage
%%EOF
`)

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG page count = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for _, test := range []struct {
		name string
		page []byte
		order []string
		glyph string
	}{
		{name: "image-text-vector", page: svgPages[0], order: []string{"<image ", "<text ", "<path "}, glyph: "A"},
		{name: "vector-image-text", page: svgPages[1], order: []string{"<path ", "<image ", "<text "}, glyph: "B"},
	} {
		t.Run("SVG/"+test.name, func(t *testing.T) {
			document := string(test.page)
			previous := -1
			for _, element := range test.order {
				index := strings.Index(document, element)
				if index < 0 {
					t.Fatalf("SVG page is missing %q: %s", element, document)
				}
				if index <= previous {
					t.Fatalf("SVG page paint order does not match %v: %s", test.order, document)
				}
				previous = index
			}
			if !strings.Contains(document, ">"+test.glyph+"</text>") {
				t.Fatalf("SVG page is missing its page-local glyph %q: %s", test.glyph, document)
			}
		})
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", pdfInfo.Pages)
	}
	pdf := pdfOutput.Bytes()
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 2 {
		t.Fatalf("PDF image XObject definitions = %d; want one page-local image per page", got)
	}
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return pdf[start : start+end]
	}
	pageContent := func(number int) string {
		t.Helper()
		body := objectBody(number)
		lengthAt := bytes.Index(body, []byte("/Length "))
		streamAt := bytes.Index(body, []byte("stream\n"))
		if lengthAt < 0 || streamAt < 0 || lengthAt > streamAt {
			t.Fatalf("PDF content object %d has no valid stream dictionary: %s", number, body)
		}
		var length int
		if _, scanErr := fmt.Sscanf(string(body[lengthAt:]), "/Length %d", &length); scanErr != nil {
			t.Fatalf("parse PDF content object %d length: %v", number, scanErr)
		}
		streamAt += len("stream\n")
		if length < 0 || length > len(body)-streamAt {
			t.Fatalf("PDF content object %d stream length %d exceeds object body", number, length)
		}
		return string(body[streamAt : streamAt+length])
	}
	for _, test := range []struct {
		name string
		pageObject int
		contentObject int
		glyph string
	}{
		{name: "image-text-vector", pageObject: 3, contentObject: 4, glyph: "A"},
		{name: "vector-image-text", pageObject: 5, contentObject: 6, glyph: "B"},
	} {
		t.Run("PDF/"+test.name, func(t *testing.T) {
			page := objectBody(test.pageObject)
			if !bytes.Contains(page, []byte("/Font << /F1 ")) || !bytes.Contains(page, []byte("/XObject << /Im1 ")) {
				t.Fatalf("PDF page %d lost its local font or image resource: %s", test.pageObject, page)
			}
			content := pageContent(test.contentObject)
			if !strings.Contains(content, "/Im1 Do") || !strings.Contains(content, "BT") {
				t.Fatalf("PDF page %d lost its image or text paint: %s", test.pageObject, content)
			}
			pdfTokens := strings.Fields(content)
			hasLine, hasFill := false, false
			for _, token := range pdfTokens {
				if token == "l" || token == "re" {
					hasLine = true
				}
				if token == "f" || token == "f*" {
					hasFill = true
				}
			}
			if !hasLine || !hasFill {
				t.Fatalf("PDF page %d lost its vector fill (line=%t fill=%t): %s", test.pageObject, hasLine, hasFill, content)
			}
			glyphText := "(" + test.glyph + ") Tj"
			glyphHex := "<" + fmt.Sprintf("%02X", test.glyph[0]) + "> Tj"
			if !strings.Contains(content, glyphText) && !strings.Contains(content, glyphHex) {
				t.Fatalf("PDF page %d content is missing glyph %q: %s", test.pageObject, test.glyph, content)
			}
			// Check the actual PDF operator sequence, not merely the presence of
			// each paint category. The two pages deliberately use opposite orders.
			tokens := strings.Fields(content)
			indexToken := func(want string) int {
				for index, token := range tokens {
					if token == want {
						return index
					}
				}
				return -1
			}
			imageIndex := indexToken("/Im1")
			imageDoIndex := indexToken("Do")
			textIndex := indexToken("BT")
			pathIndex := -1
			for index, token := range tokens {
				if token == "m" || token == "re" {
					pathIndex = index
					break
				}
			}
			fillIndex := indexToken("f")
			if imageIndex < 0 || imageDoIndex != imageIndex+1 || textIndex < 0 ||
				pathIndex < 0 || fillIndex <= pathIndex {
				t.Fatalf("PDF page %d has incomplete image/text/vector operators: image=%d Do=%d text=%d path-start=%d fill=%d; stream=%q",
					test.pageObject, imageIndex, imageDoIndex, textIndex, pathIndex, fillIndex, content)
			}
			if test.name == "image-text-vector" {
				if !(imageIndex < textIndex && textIndex < pathIndex) {
					t.Fatalf("PDF page %d paint order image/text/vector = %d/%d/%d; stream=%q",
						test.pageObject, imageIndex, textIndex, pathIndex, content)
				}
			} else if !(pathIndex < imageIndex && imageIndex < textIndex) {
				t.Fatalf("PDF page %d paint order vector/image/text = %d/%d/%d; stream=%q",
					test.pageObject, pathIndex, imageIndex, textIndex, content)
			}
			otherGlyph := "A"
			if test.glyph == "A" {
				otherGlyph = "B"
			}
			otherText := "(" + otherGlyph + ") Tj"
			otherHex := "<" + fmt.Sprintf("%02X", otherGlyph[0]) + "> Tj"
			if strings.Contains(content, otherText) || strings.Contains(content, otherHex) {
				t.Fatalf("PDF page %d contains other page's glyph %q: %s", test.pageObject, otherGlyph, content)
			}
		})
	}
}


// TestSelectedVectorBackendsKeepMixedPaintOrderAndExcludeUnselectedPages
// ensures selecting a middle page preserves its own image/text/vector order
// without carrying page-local paint data or resources from neighboring pages.
func TestSelectedVectorBackendsKeepMixedPaintOrderAndExcludeUnselectedPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: first 1
/Helvetica findfont 10 scalefont setfont
0 1 moveto (A) show
1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <00> } true 3 colorimage
0 0 1 setrgbcolor 1 1 6 6 rectfill
showpage
%%Page: selected 2
0 0 1 setrgbcolor 1 1 6 6 rectfill
1 1 8 [1 0 0 1 1 1] { <00> } { <ff> } { <00> } true 3 colorimage
/Helvetica findfont 10 scalefont setfont
0 1 moveto (B) show
showpage
%%Page: last 3
1 0 0 setrgbcolor 1 1 6 6 rectfill
/Helvetica findfont 10 scalefont setfont
0 1 moveto (C) show
1 1 8 [1 0 0 1 0 0] { <00> } { <00> } { <ff> } true 3 colorimage
showpage
%%EOF
`)

	allSVG, _, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	selectedSVG, info, err := RenderSVGPageSelection(source, Options{}, "2")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection: %v", err)
	}
	if info.Pages != 1 || len(allSVG) != 3 || len(selectedSVG) != 1 {
		t.Fatalf("SVG page counts: full=%d selected=%d info.Pages=%d; want 3, 1, 1", len(allSVG), len(selectedSVG), info.Pages)
	}
	if !bytes.Equal(selectedSVG[0], allSVG[1]) {
		t.Fatal("selected SVG differs from page two of the full render")
	}
	selectedDocument := string(selectedSVG[0])
	if !strings.Contains(selectedDocument, ">B</text>") {
		t.Fatalf("selected SVG is missing page-two glyph B: %s", selectedDocument)
	}
	for _, glyph := range []string{"A", "C"} {
		if strings.Contains(selectedDocument, ">"+glyph+"</text>") {
			t.Fatalf("selected SVG leaked unselected page glyph %q: %s", glyph, selectedDocument)
		}
	}
	positions := []int{
		strings.Index(selectedDocument, "<path "),
		strings.Index(selectedDocument, "<image "),
		strings.Index(selectedDocument, "<text "),
	}
	for i, position := range positions {
		if position < 0 {
			t.Fatalf("selected SVG is missing paint category %d: %s", i, selectedDocument)
		}
		if i > 0 && positions[i-1] >= position {
			t.Fatalf("selected SVG paint order = %v; want vector → image → text", positions)
		}
	}

	var fullPDF, selectedPDF bytes.Buffer
	if _, err := RenderPDF(source, &fullPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdfInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "2")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection: %v", err)
	}
	if pdfInfo.Pages != 1 || bytes.Count(selectedPDF.Bytes(), []byte("/Type /Page /Parent")) != 1 {
		t.Fatalf("selected PDF page count = %d, page objects = %d; want 1", pdfInfo.Pages, bytes.Count(selectedPDF.Bytes(), []byte("/Type /Page /Parent")))
	}
	if got := bytes.Count(selectedPDF.Bytes(), []byte("/Subtype /Image")); got != 1 {
		t.Fatalf("selected PDF image XObjects = %d; want only selected page's image", got)
	}
	pdf := selectedPDF.String()
	if strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 {
		t.Fatalf("full PDF page objects = %d; want 3", strings.Count(fullPDF.String(), "/Type /Page /Parent"))
	}
	if !strings.Contains(pdf, "(B) Tj") && !strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("selected PDF is missing page-two glyph B: %s", pdf)
	}
	if strings.Contains(pdf, "(A) Tj") || strings.Contains(pdf, "<41> Tj") ||
		strings.Contains(pdf, "(C) Tj") || strings.Contains(pdf, "<43> Tj") {
		t.Fatalf("selected PDF leaked text from an unselected page: %s", pdf)
	}
	contentHeader := []byte("4 0 obj\n")
	contentStart := bytes.Index(selectedPDF.Bytes(), contentHeader)
	if contentStart < 0 {
		t.Fatal("selected PDF content object 4 is missing")
	}
	contentStart += len(contentHeader)
	streamMarker := []byte("\nstream\n")
	streamOffset := bytes.Index(selectedPDF.Bytes()[contentStart:], streamMarker)
	if streamOffset < 0 {
		t.Fatal("selected PDF content object has no stream")
	}
	streamStart := contentStart + streamOffset + len(streamMarker)
	streamEnd := bytes.Index(selectedPDF.Bytes()[streamStart:], []byte("\nendstream"))
	if streamEnd < 0 {
		t.Fatal("selected PDF content stream is unterminated")
	}
	contentStream := string(selectedPDF.Bytes()[streamStart : streamStart+streamEnd])
	// Match complete PDF content-stream tokens, not substrings: searching
	// for "f" can accidentally match unrelated text or font operands.
	contentTokens := strings.Fields(contentStream)
	tokenIndex := func(want string) int {
		for index, token := range contentTokens {
			if token == want {
				return index
			}
		}
		return -1
	}
	vectorIndex := -1
	for index, token := range contentTokens {
		if token == "m" || token == "re" {
			vectorIndex = index
			break
		}
	}
	fillIndex := tokenIndex("f")
	imageIndex := tokenIndex("/Im1")
	imageDoIndex := tokenIndex("Do")
	textIndex := tokenIndex("BT")
	if vectorIndex < 0 || fillIndex <= vectorIndex ||
		imageIndex < 0 || imageDoIndex != imageIndex+1 || textIndex < 0 {
		t.Fatalf("selected PDF is missing complete vector/image/text operators: vector-path-start=%d fill=%d image=%d Do=%d text=%d; stream=%q",
			vectorIndex, fillIndex, imageIndex, imageDoIndex, textIndex, contentStream)
	}
	if !(vectorIndex < imageIndex && imageIndex < textIndex) {
		t.Fatalf("selected PDF paint order token offsets vector=%d image=%d text=%d; want vector → image → text; stream=%q",
			vectorIndex, imageIndex, textIndex, contentStream)
	}
}


// TestSelectedBackendsIncludeFinalUndeliveredPaintedPage verifies that content
// painted after the final showpage is treated as its own page by every backend,
// including page selection and page-local vector resources.
func TestSelectedBackendsIncludeFinalUndeliveredPaintedPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: first 1
1 0 0 setrgbcolor 1 1 6 6 rectfill
/Helvetica findfont 10 scalefont setfont
0 1 moveto (A) show
showpage
%%Page: second 2
0 0 1 setrgbcolor 1 1 6 6 rectfill
/Courier findfont 10 scalefont setfont
0 1 moveto (B) show
showpage
%%Page: trailing 3
0 1 0 setrgbcolor 1 1 6 6 rectfill
1 1 8 [1 0 0 1 1 1] { <00> } { <ff> } { <00> } true 3 colorimage
/Times-Roman findfont 10 scalefont setfont
0 1 moveto (C) show
%%EOF
`)
	options := Options{Width: 32, Height: 32}

	fullPNG, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, options, "3")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection: %v", err)
	}
	if len(fullPNG) != 3 || pngInfo.Pages != 3 || len(selectedPNG) != 1 || selectedPNGInfo.Pages != 1 {
		t.Fatalf("PNG pages full=%d/%d selected=%d/%d; want 3/3 and 1/1",
			len(fullPNG), pngInfo.Pages, len(selectedPNG), selectedPNGInfo.Pages)
	}
	if !bytes.Equal(selectedPNG[0], fullPNG[2]) {
		t.Fatal("selected PNG differs from the final undelivered page")
	}

	fullJPEG, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 95, color.White, options, "3")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection: %v", err)
	}
	if len(fullJPEG) != 3 || jpegInfo.Pages != 3 || len(selectedJPEG) != 1 || selectedJPEGInfo.Pages != 1 {
		t.Fatalf("JPEG pages full=%d/%d selected=%d/%d; want 3/3 and 1/1",
			len(fullJPEG), jpegInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages)
	}
	if !bytes.Equal(selectedJPEG[0], fullJPEG[2]) {
		t.Fatal("selected JPEG differs from the final undelivered page")
	}

	fullSVG, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, "3")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection: %v", err)
	}
	if len(fullSVG) != 3 || svgInfo.Pages != 3 || len(selectedSVG) != 1 || selectedSVGInfo.Pages != 1 {
		t.Fatalf("SVG pages full=%d/%d selected=%d/%d; want 3/3 and 1/1",
			len(fullSVG), svgInfo.Pages, len(selectedSVG), selectedSVGInfo.Pages)
	}
	if !bytes.Equal(selectedSVG[0], fullSVG[2]) {
		t.Fatal("selected SVG differs from the final undelivered page")
	}
	svg := string(selectedSVG[0])
	if !strings.Contains(svg, ">C</text>") {
		t.Fatalf("selected SVG is missing trailing-page glyph C: %s", svg)
	}
	for _, glyph := range []string{"A", "B"} {
		if strings.Contains(svg, ">"+glyph+"</text>") {
			t.Fatalf("selected SVG leaked earlier-page glyph %q: %s", glyph, svg)
		}
	}
	svgOrder := []int{
		strings.Index(svg, "<path "),
		strings.Index(svg, "<image "),
		strings.Index(svg, "<text "),
	}
	for i, position := range svgOrder {
		if position < 0 || (i > 0 && svgOrder[i-1] >= position) {
			t.Fatalf("trailing-page SVG order = %v; want vector → image → text", svgOrder)
		}
	}

	var fullPDF, selectedPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "3")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection: %v", err)
	}
	if fullPDFInfo.Pages != 3 || strings.Count(fullPDF.String(), "/Type /Page /Parent") != 3 ||
		selectedPDFInfo.Pages != 1 || strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 {
		t.Fatalf("PDF pages full=%d selected=%d; want 3 and 1", fullPDFInfo.Pages, selectedPDFInfo.Pages)
	}
	if got := bytes.Count(selectedPDF.Bytes(), []byte("/Subtype /Image")); got != 1 {
		t.Fatalf("selected trailing-page PDF image XObjects = %d; want 1", got)
	}
	if got := bytes.Count(selectedPDF.Bytes(), []byte("/Type /Font")); got != 1 {
		t.Fatalf("selected trailing-page PDF font objects = %d; want only the trailing page font", got)
	}
	pdf := selectedPDF.String()
	if !strings.Contains(pdf, "(C) Tj") && !strings.Contains(pdf, "<43> Tj") {
		t.Fatalf("selected PDF is missing trailing-page glyph C: %s", pdf)
	}
	if strings.Contains(pdf, "(A) Tj") || strings.Contains(pdf, "<41> Tj") ||
		strings.Contains(pdf, "(B) Tj") || strings.Contains(pdf, "<42> Tj") {
		t.Fatalf("selected PDF leaked earlier-page text: %s", pdf)
	}
	contentHeader := []byte("4 0 obj\n")
	contentStart := bytes.Index(selectedPDF.Bytes(), contentHeader)
	if contentStart < 0 {
		t.Fatal("selected trailing-page PDF content object 4 is missing")
	}
	contentStart += len(contentHeader)
	streamMarker := []byte("\nstream\n")
	streamOffset := bytes.Index(selectedPDF.Bytes()[contentStart:], streamMarker)
	if streamOffset < 0 {
		t.Fatal("selected trailing-page PDF content object has no stream")
	}
	streamStart := contentStart + streamOffset + len(streamMarker)
	streamEnd := bytes.Index(selectedPDF.Bytes()[streamStart:], []byte("\nendstream"))
	if streamEnd < 0 {
		t.Fatal("selected trailing-page PDF content stream is unterminated")
	}
	contentStream := string(selectedPDF.Bytes()[streamStart : streamStart+streamEnd])
	// Match the PDF operator tokens without depending on line-ending style.
	vectorIndex := strings.Index(contentStream, "f")
	imageIndex := strings.Index(contentStream, "/Im1 Do")
	textIndex := strings.Index(contentStream, "BT")
	if vectorIndex < 0 || imageIndex < 0 || textIndex < 0 ||
		!(vectorIndex < imageIndex && imageIndex < textIndex) {
		t.Fatalf("trailing-page PDF order byte offsets vector=%d image=%d text=%d; want vector → image → text; stream=%q",
			vectorIndex, imageIndex, textIndex, contentStream)
	}
}


// TestRenderVectorBackendsPreserveReflectedAffineNestedImageClips exercises
// the opposite determinant sign with reversed nested clip rules. Both vector
// backends must preserve the reflected image transform and source samples.
func TestRenderVectorBackendsPreserveReflectedAffineNestedImageClips(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 30 30\n" +
		"-1 1 scale\n" +
		"newpath 2 2 moveto 8 1 12 8 14 10 curveto 3 18 lineto closepath eoclip\n" +
		"newpath 1 3 moveto 5 2 10 13 13 14 curveto 2 17 lineto closepath clip\n" +
		"2 2 8 [2 0.5 1 3 1 2] <0a50a0f0> image\n")
	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG reflected affine nested clips: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<clipPath id=\"image-clip-"); got < 2 {
		t.Fatalf("SVG clip paths = %d; want both nested clips", got)
	}
	imageStart := strings.Index(svg, "<image ")
	if imageStart < 0 { t.Fatalf("SVG image element is missing: %s", svg) }
	imageEnd := strings.Index(svg[imageStart:], ">")
	if imageEnd < 0 { t.Fatalf("SVG image element is unterminated: %s", svg) }
	imageTag := svg[imageStart : imageStart+imageEnd+1]
	prefix := "href=\"data:image/png;base64,"
	hrefAt := strings.Index(imageTag, prefix)
	if hrefAt < 0 || !strings.Contains(imageTag, "clip-path=\"url(#image-clip-") {
		t.Fatalf("SVG image lost embedded pixels or nested clip reference: %s", imageTag)
	}
	hrefStart := hrefAt + len(prefix)
	hrefEnd := strings.Index(imageTag[hrefStart:], "\"")
	if hrefEnd < 0 { t.Fatalf("SVG image href is unterminated: %s", imageTag) }
	payload, err := base64.StdEncoding.DecodeString(imageTag[hrefStart : hrefStart+hrefEnd])
	if err != nil { t.Fatalf("decode SVG image data: %v", err) }
	decoded, err := png.Decode(bytes.NewReader(payload))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	if got, want := decoded.Bounds().Size(), (image.Point{X: 2, Y: 2}); got != want {
		t.Fatalf("SVG embedded image size = %v; want %v", got, want)
	}
	var svgMatrix [6]float64
	transformAt := strings.Index(imageTag, "transform=\"matrix(")
	if transformAt < 0 { t.Fatalf("SVG image transform missing: %s", imageTag) }
	matrixText := imageTag[transformAt+len("transform=\"matrix("): ]
	if n, err := fmt.Sscanf(matrixText, "%f %f %f %f %f %f", &svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != 6 {
		t.Fatalf("parse reflected SVG image matrix (%d values, %v): %q", n, err, matrixText)
	}
	// SVG page coordinates increase downward, while PDF page coordinates
	// increase upward. Compare reflection after converting the SVG matrix.
	svgPDFMatrix := svgImageMatrixInPDFCoordinates(svgMatrix, 30)
	if determinant := svgPDFMatrix[0]*svgPDFMatrix[3] - svgPDFMatrix[1]*svgPDFMatrix[2]; determinant >= -1e-9 {
		t.Fatalf("SVG image matrix in PDF coordinates has determinant %v; want reflected (negative)", determinant)
	}
	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF reflected affine nested clips: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 { t.Fatalf("PDF image paint operation missing: %s", pdf) }
	if got := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n"); got < 2 {
		t.Fatalf("PDF clip operations before image paint = %d; want 2", got)
	}
	pdfMatrix := pdfImageDeviceMatrixBeforePaint(t, pdf[:paint])
	if determinant := pdfMatrix[0]*pdfMatrix[3] - pdfMatrix[1]*pdfMatrix[2]; determinant >= -1e-9 {
		t.Fatalf("PDF device-space image matrix determinant = %v; want reflected (negative)", determinant)
	}
	for i := 0; i < 6; i++ {
		want := svgPDFMatrix[i]
		if i < 4 { want *= 2 }
		if math.Abs(pdfMatrix[i]-want) > 1e-6 {
			t.Errorf("PDF/SVG reflected image matrix differs at component %d: PDF=%v SVG-derived=%v", i, pdfMatrix, want)
		}
	}
	wantSamples := []byte{10, 80, 160, 240}
	pdfSamples := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(pdfSamples) != 1 || !bytes.Equal(pdfSamples[0], wantSamples) {
		t.Fatalf("PDF reflected image samples = %v; want %v", pdfSamples, wantSamples)
	}
	for i, want := range wantSamples {
		got := color.GrayModel.Convert(decoded.At(i%2, i/2)).(color.Gray).Y
		if got != want { t.Errorf("SVG reflected image sample %d = %d; want %d", i, got, want) }
	}
}
// pdfImageDeviceMatrixBeforePaint composes the page pixel-to-PDF transform
// with the image-unit-square-to-pixel transform. Inspecting only the final cm
// loses the page's Y-axis inversion and can falsely report a reflected image
// as non-reflected (or compare coordinates from different spaces).
func pdfImageDeviceMatrixBeforePaint(t *testing.T, content string) [6]float64 {
	t.Helper()
	matrices := make([][6]float64, 0, 2)
	for _, line := range strings.Split(content, "\n") {
		if !strings.HasSuffix(line, " cm") {
			continue
		}
		var matrix [6]float64
		if n, err := fmt.Sscanf(line, "%f %f %f %f %f %f cm", &matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err != nil || n != 6 {
			continue
		}
		matrices = append(matrices, matrix)
	}
	if len(matrices) < 2 {
		t.Fatalf("PDF image content has %d cm operators before paint; want page and image transforms", len(matrices))
	}
	page, image := matrices[0], matrices[len(matrices)-1]
	return [6]float64{
		page[0]*image[0] + page[2]*image[1],
		page[1]*image[0] + page[3]*image[1],
		page[0]*image[2] + page[2]*image[3],
		page[1]*image[2] + page[3]*image[3],
		page[0]*image[4] + page[2]*image[5] + page[4],
		page[1]*image[4] + page[3]*image[5] + page[5],
	}
}

// svgImageMatrixInPDFCoordinates converts SVG's downward-positive page
// coordinates into PDF's upward-positive page coordinates. The source image
// remains in the same pixel coordinate system in both backends.
func svgImageMatrixInPDFCoordinates(matrix [6]float64, pageHeight float64) [6]float64 {
	return [6]float64{matrix[0], -matrix[1], matrix[2], -matrix[3], matrix[4], pageHeight - matrix[5]}
}

// TestSVGImageMatrixPDFCoordinateConversion keeps SVG's downward-positive
// page coordinate convention distinct from PDF's upward-positive convention.
// A vertical-axis inversion must reverse the linear determinant while only
// translating the origin by the page height.
func TestSVGImageMatrixPDFCoordinateConversion(t *testing.T) {
	cases := []struct {
		name   string
		matrix [6]float64
		want   [6]float64
	}{
		{
			name:   "sheared",
			matrix: [6]float64{1, 2, 3, 4, 5, 6},
			want:   [6]float64{1, -2, 3, -4, 5, 24},
		},
		{
			name:   "reflected",
			matrix: [6]float64{2, 0.5, 1, -3, 7, 9},
			want:   [6]float64{2, -0.5, 1, 3, 7, 21},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := svgImageMatrixInPDFCoordinates(tc.matrix, 30)
			for i := range tc.want {
				if math.Abs(got[i]-tc.want[i]) > 1e-12 {
					t.Errorf("converted matrix component %d = %v; want %v", i, got[i], tc.want[i])
				}
			}
			svgDet := tc.matrix[0]*tc.matrix[3] - tc.matrix[1]*tc.matrix[2]
			pdfDet := got[0]*got[3] - got[1]*got[2]
			if math.Abs(pdfDet+svgDet) > 1e-12 {
				t.Errorf("PDF determinant = %v; want sign-reversed SVG determinant %v", pdfDet, -svgDet)
			}
		})
	}
}
func TestRenderVectorBackendsPreserveAffineNestedImageClipGeometry(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 30 30\n" +
		"1 0.25 0.4 1 3 2 6 array astore concat\n" +
		"newpath 1 2 moveto 3 1 8 12 11 13 curveto 2 16 lineto closepath clip\n" +
		"newpath 2 3 moveto 4 2 9 11 12 12 curveto 3 15 lineto closepath eoclip\n" +
		"2 2 8 [2 0.5 1 3 1 2] <0a50a0f0> image\n")

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG with affine nested image clips: %v", err)
	}
	svg := svgOutput.String()
	if got := strings.Count(svg, "<clipPath id=\"image-clip-"); got < 2 {
		t.Fatalf("SVG contains %d image clip paths; want both nested clips: %s", got, svg)
	}
	imageStart := strings.Index(svg, "<image ")
	if imageStart < 0 {
		t.Fatalf("SVG image element is missing: %s", svg)
	}
	imageEnd := strings.Index(svg[imageStart:], ">")
	if imageEnd < 0 {
		t.Fatalf("SVG image element is unterminated: %s", svg)
	}
	imageTag := svg[imageStart : imageStart+imageEnd+1]
	if !strings.Contains(imageTag, "clip-path=\"url(#image-clip-") ||
		!strings.Contains(imageTag, "href=\"data:image/png;base64,") {
		t.Fatalf("SVG image is missing its nested clip reference or embedded pixels: %s", imageTag)
	}
	hrefStart := strings.Index(imageTag, "href=\"data:image/png;base64,") + len("href=\"data:image/png;base64,")
	hrefEnd := strings.Index(imageTag[hrefStart:], "\"")
	if hrefEnd < 0 {
		t.Fatalf("SVG embedded image href is unterminated: %s", imageTag)
	}
	pngPayload, err := base64.StdEncoding.DecodeString(imageTag[hrefStart : hrefStart+hrefEnd])
	if err != nil {
		t.Fatalf("decode SVG embedded image: %v", err)
	}
	svgPixels, err := png.Decode(bytes.NewReader(pngPayload))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := svgPixels.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("SVG embedded image size = %v; want 2x2", got)
	}
	transformStart := strings.Index(imageTag, "transform=\"matrix(")
	if transformStart < 0 {
		t.Fatalf("SVG image transform is missing: %s", imageTag)
	}
	var svgMatrix [6]float64
	matrixText := imageTag[transformStart+len("transform=\"matrix("):]
	if n, err := fmt.Sscanf(matrixText, "%f %f %f %f %f %f", &svgMatrix[0], &svgMatrix[1], &svgMatrix[2], &svgMatrix[3], &svgMatrix[4], &svgMatrix[5]); err != nil || n != len(svgMatrix) {
		t.Fatalf("parse SVG affine image matrix (%d values, %v): %q", n, err, matrixText)
	}
	for i, value := range svgMatrix {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatalf("SVG affine image matrix component %d is not finite: %v", i, value)
		}
	}
	if determinant := svgMatrix[0]*svgMatrix[3] - svgMatrix[1]*svgMatrix[2]; math.Abs(determinant) < 1e-9 {
		t.Fatalf("SVG affine image matrix is singular: %v", svgMatrix)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF with affine nested image clips: %v", err)
	}
	pdf := pdfOutput.String()
	paint := strings.Index(pdf, "/Im1 Do")
	if paint < 0 {
		t.Fatalf("PDF image paint operation is missing: %s", pdf)
	}
	if got := strings.Count(pdf[:paint], "W\nn\n") + strings.Count(pdf[:paint], "W*\nn\n"); got < 2 {
		t.Errorf("PDF has %d clipping operations before image paint; want both nested clips", got)
	}
	pdfMatrix := pdfImageDeviceMatrixBeforePaint(t, pdf[:paint])
	// Convert SVG's downward-positive page coordinates to PDF's upward-
	// positive coordinates before comparing the image-space transforms.
	// PDF stores image-space basis vectors in sample-pixel units, whereas SVG
	// uses the same pixel coordinates with the opposite page Y direction.
	svgPDFMatrix := svgImageMatrixInPDFCoordinates(svgMatrix, 30)
	for i := 0; i < 6; i++ {
		want := svgPDFMatrix[i]
		if i < 4 {
			want *= 2 // the source image is 2x2 samples
		}
		if math.Abs(pdfMatrix[i]-want) > 1e-6 {
			t.Errorf("PDF/SVG device-space image matrix differs at component %d: PDF=%v SVG-derived=%v",
				i, pdfMatrix, want)
			break
		}
	}
	for i, value := range pdfMatrix {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatalf("PDF affine image matrix component %d is not finite: %v", i, value)
		}
	}
	if determinant := pdfMatrix[0]*pdfMatrix[3] - pdfMatrix[1]*pdfMatrix[2]; math.Abs(determinant) < 1e-9 {
		t.Fatalf("PDF affine image matrix is singular: %v", pdfMatrix)
	}
	// Compare all four image corners in PDF page coordinates. Both
	// transforms map the PDF unit-square corners; the PDF basis already
	// includes the 2x2 sample dimensions.
	mapPoint := func(matrix [6]float64, x, y float64) (float64, float64) {
		return matrix[0]*x + matrix[2]*y + matrix[4], matrix[1]*x + matrix[3]*y + matrix[5]
	}
	corners := [][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	for index, corner := range corners {
		sx, sy := mapPoint(svgPDFMatrix, corner[0]*2, corner[1]*2)
		px, py := mapPoint(pdfMatrix, corner[0], corner[1])
		if math.Abs(px-sx) > 1e-6 || math.Abs(py-sy) > 1e-6 {
			t.Errorf("PDF/SVG device-space image corner %d differs: PDF=(%v,%v) SVG=(%v,%v)", index, px, py, sx, sy)
		}
	}
	pdfGrayStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	if len(pdfGrayStreams) != 1 {
		t.Fatalf("PDF grayscale image streams = %d; want 1", len(pdfGrayStreams))
	}
	wantSamples := []uint8{10, 80, 160, 240}
	if !bytes.Equal(pdfGrayStreams[0], wantSamples) {
		t.Fatalf("PDF grayscale samples = %v; want %v", pdfGrayStreams[0], wantSamples)
	}
	for index, want := range wantSamples {
		x, y := index%2, index/2
		got := color.GrayModel.Convert(svgPixels.At(x, y)).(color.Gray).Y
		if got != want {
			t.Errorf("SVG embedded grayscale sample (%d,%d) = %d; want %d", x, y, got, want)
		}
	}
	if !strings.Contains(pdf, "/Subtype /Image") {
		t.Errorf("PDF has no image XObject for affine clipped image")
	}
}


func TestPageBoundsToDeviceRectUsesDocumentPixelOrigin(t *testing.T) {
	grid := document.Box{LLX: -10, LLY: -5, URX: 40, URY: 35}
	selected := document.Box{LLX: -5, LLY: -2, URX: 15, URY: 18}
	got, err := pageBoundsToDeviceRect(selected, grid, 2, 2)
	if err != nil {
		t.Fatalf("pageBoundsToDeviceRect: %v", err)
	}
	want := image.Rect(10, 34, 50, 74)
	if got != want {
		t.Fatalf("device bounds = %v, want %v", got, want)
	}
}


func TestSelectedRasterPagesPreserveShearedMasksWithCompactAbsoluteOrigin(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n%%BoundingBox: -11 -6 1031 36\n%%EndComments\n" +
		"%%Page: distant 1\n%%PageBoundingBox: 1004 -3 1026 19\n%%PageHiResBoundingBox: 1004.75 -2.25 1025.25 18.25\n" +
		"gsave\nnewpath 1006 8 moveto 1018 8 lineto 1018 19 lineto 1006 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 true [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 994.1538461538462 3.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n" +
		"%%Page: selected 2\n%%PageBoundingBox: -6 -3 16 19\n%%PageHiResBoundingBox: -5.25 -2.25 15.25 18.25\n" +
		"gsave\nnewpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"0 0 1 setrgbcolor 2 2 false [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 0.15384615384615385 2.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n%%EOF\n")

	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("parse compact selected-page DSC fixture: %v", err)
	}
	if got, ok := metadata.PageBounds(); !ok || got != (document.Box{LLX: -11, LLY: -6, URX: 1031, URY: 36}) {
		t.Fatalf("document BoundingBox = %+v, %v; want integer document bounds", got, ok)
	}
	if got, ok := metadata.PageBoundsAt(1); !ok || got != (document.Box{LLX: -5.25, LLY: -2.25, URX: 15.25, URY: 18.25}) {
		t.Fatalf("selected page HiResBoundingBox = %+v, %v; want fractional page bounds", got, ok)
	}
	if _, _, err := document.LoadProgram(source); err != nil {
		t.Fatalf("load compact selected-page PS program: %v", err)
	}

	// The distant first page forces the selected renderer onto its compact,
	// non-zero-origin device surface while the unrestricted render remains
	// comfortably within the default pixel budget.
	options := Options{MaxPixels: 1024}
	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, options, "2")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection(2) with compact surface: %v", err)
	}
	fullPNG, fullPNGInfo, err := RenderPNGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPNGPages reference: %v", err)
	}
	if selectedPNGInfo.Pages != 1 || len(selectedPNG) != 1 ||
		fullPNGInfo.Pages != 2 || len(fullPNG) != 2 {
		t.Fatalf("selected/full PNG page counts = %d/%d and %d/%d; want 1 and 2",
			len(selectedPNG), selectedPNGInfo.Pages, len(fullPNG), fullPNGInfo.Pages)
	}
	if !bytes.Equal(selectedPNG[0], fullPNG[1]) {
		t.Fatal("compact selected PNG page 2 differs from full-render page 2")
	}

	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 100, color.White, options, "2")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection(2) with compact surface: %v", err)
	}
	fullJPEG, fullJPEGInfo, err := RenderJPEGPages(source, 100, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEGPages reference: %v", err)
	}
	if selectedJPEGInfo.Pages != 1 || len(selectedJPEG) != 1 ||
		fullJPEGInfo.Pages != 2 || len(fullJPEG) != 2 {
		t.Fatalf("selected/full JPEG page counts = %d/%d and %d/%d; want 1 and 2",
			len(selectedJPEG), selectedJPEGInfo.Pages, len(fullJPEG), fullJPEGInfo.Pages)
	}
	if !bytes.Equal(selectedJPEG[0], fullJPEG[1]) {
		t.Fatal("compact selected JPEG page 2 differs from full-render page 2")
	}
}


func TestBuildVectorPagesPDFFontResourcesScaleAcrossManyPages(t *testing.T) {
	const pageCount = 128
	makePages := func(unique bool) []pdfVectorPage {
		pages := make([]pdfVectorPage, pageCount)
		for pageIndex := range pages {
			cmap := []byte("begincmap\n1 begincodespacerange\n<00> <FF>\nendcodespacerange\n")
			if unique {
				cmap = []byte(fmt.Sprintf("begincmap\n%% page-specific-%03d\nendcmap", pageIndex))
			} else {
				cmap = append(cmap, []byte("endcmap")...)
			}
			name := fmt.Sprintf("F%03d", pageIndex+1)
			pages[pageIndex] = pdfVectorPage{
				content: []byte(fmt.Sprintf("BT /%s 12 Tf <41> Tj ET\n", name)),
				fonts: map[string]pdfFontResource{
					name: {BaseFont: "Helvetica", ToUnicode: cmap},
				},
			}
		}
		return pages
	}
	objectBody := func(pdf []byte, number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	fontObject := func(pdf []byte, pageObject int, name string) int {
		t.Helper()
		body := objectBody(pdf, pageObject)
		prefix := "/Font << /" + name + " "
		start := strings.Index(body, prefix)
		if start < 0 {
			t.Fatalf("page object %d has no font %s: %s", pageObject, name, body)
		}
		var number int
		if _, err := fmt.Sscanf(body[start+len(prefix):], "%d 0 R", &number); err != nil {
			t.Fatalf("parse page %d font %s reference: %v", pageObject, name, err)
		}
		return number
	}

	t.Run("identical-font-and-ToUnicode-payloads", func(t *testing.T) {
		pdf, err := buildVectorPagesPDF(makePages(false), 100, 100)
		if err != nil {
			t.Fatalf("build repeated-font PDF: %v", err)
		}
		wantObject := fontObject(pdf, 3, "F001")
		for pageIndex := 1; pageIndex < pageCount; pageIndex++ {
			name := fmt.Sprintf("F%03d", pageIndex+1)
			if got := fontObject(pdf, 3+2*pageIndex, name); got != wantObject {
				t.Fatalf("page %d font object = %d, want shared object %d", pageIndex+1, got, wantObject)
			}
		}
		if got := bytes.Count(pdf, []byte("/Type /Font")); got != 1 {
			t.Fatalf("font object definitions = %d, want 1", got)
		}
		if got := bytes.Count(pdf, []byte("begincmap")); got != 1 {
			t.Fatalf("ToUnicode CMap definitions = %d, want 1", got)
		}
	})
	t.Run("page-unique-ToUnicode-payloads", func(t *testing.T) {
		pdf, err := buildVectorPagesPDF(makePages(true), 100, 100)
		if err != nil {
			t.Fatalf("build unique-font PDF: %v", err)
		}
		seen := make(map[int]struct{}, pageCount)
		for pageIndex := 0; pageIndex < pageCount; pageIndex++ {
			name := fmt.Sprintf("F%03d", pageIndex+1)
			number := fontObject(pdf, 3+2*pageIndex, name)
			if _, exists := seen[number]; exists {
				t.Fatalf("page %d unexpectedly reuses font object %d", pageIndex+1, number)
			}
			seen[number] = struct{}{}
		}
		if got := bytes.Count(pdf, []byte("/Type /Font")); got != pageCount {
			t.Fatalf("font object definitions = %d, want %d", got, pageCount)
		}
		if got := bytes.Count(pdf, []byte("begincmap")); got != pageCount {
			t.Fatalf("ToUnicode CMap definitions = %d, want %d", got, pageCount)
		}
	})
}

// BenchmarkBuildVectorPagesPDFFontResources isolates cross-page font and
// ToUnicode resource allocation from PostScript execution and image encoding.
func BenchmarkBuildVectorPagesPDFFontResources(b *testing.B) {
	for _, pageCount := range []int{4, 64, 256} {
		for _, unique := range []bool{false, true} {
			name := fmt.Sprintf("pages-%d/", pageCount)
			if unique {
				name += "unique-fonts-and-cmaps"
			} else {
				name += "repeated-fonts-and-cmaps"
			}
			b.Run(name, func(b *testing.B) {
				pages := make([]pdfVectorPage, pageCount)
				for pageIndex := range pages {
					cmap := []byte("begincmap\n1 begincodespacerange\n<00> <FF>\nendcodespacerange\nendcmap")
					if unique {
						cmap = []byte(fmt.Sprintf("begincmap\n%% page-specific-%03d\nendcmap", pageIndex))
					}
					fontName := fmt.Sprintf("F%03d", pageIndex+1)
					pages[pageIndex] = pdfVectorPage{
						content: []byte(fmt.Sprintf("BT /%s 12 Tf <41> Tj ET\n", fontName)),
						fonts: map[string]pdfFontResource{
							fontName: {BaseFont: "Helvetica", ToUnicode: cmap},
						},
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				var outputBytes int
				for iteration := 0; iteration < b.N; iteration++ {
					pdf, err := buildVectorPagesPDF(pages, 612, 792)
					if err != nil {
						b.Fatalf("buildVectorPagesPDF: %v", err)
					}
					outputBytes = len(pdf)
				}
				b.ReportMetric(float64(outputBytes), "pdf-bytes/op")
			})
		}
	}
}


func TestPDFFontResourceSerializationKeyExcludesToUnicodePayload(t *testing.T) {
	base := pdfFontResource{BaseFont: "Helvetica"}
	withCMap := base
	withCMap.ToUnicode = []byte("begincmap\nA\nendcmap")
	if got, want := pdfFontResourceSerializationKey(withCMap), pdfFontResourceSerializationKey(base); got != want {
		t.Fatalf("font dictionary key changed with ToUnicode payload: got %q, want %q", got, want)
	}
	encoded := base
	encoded.EncodingSet = true
	encoded.Encoding[65] = "A"
	if got, want := pdfFontResourceSerializationKey(encoded), pdfFontResourceSerializationKey(base); got == want {
		t.Fatalf("font dictionary key did not change with encoding: %q", got)
	}
}


func TestPDFImageResourceEqualityChecksCompletePayload(t *testing.T) {
	base := pdfImageResource{
		Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{1, 2, 3, 4, 5, 6}, Alpha: []byte{255, 128},
	}
	tests := []struct {
		name string
		edit func(*pdfImageResource)
		want bool
	}{
		{name: "identical payload", edit: func(*pdfImageResource) {}, want: true},
		{name: "different dimensions", edit: func(image *pdfImageResource) { image.Width++ }},
		{name: "different color space", edit: func(image *pdfImageResource) { image.ColorSpace = graphics.ImageColorSpaceGray }},
		{name: "different samples", edit: func(image *pdfImageResource) { image.RGB[0]++ }},
		{name: "different alpha", edit: func(image *pdfImageResource) { image.Alpha[0]-- }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := base
			candidate.RGB = append([]byte(nil), base.RGB...)
			candidate.Alpha = append([]byte(nil), base.Alpha...)
			test.edit(&candidate)
			if got := pdfImageResourcesEqual(base, candidate); got != test.want {
				t.Fatalf("pdfImageResourcesEqual() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPDFSoftMaskResourceEqualityChecksDimensionsAndPayload(t *testing.T) {
	base := pdfSoftMaskReference{width: 2, height: 1, alpha: []byte{255, 128}, object: 9}
	if !pdfSoftMaskResourcesEqual(base, 2, 1, []byte{255, 128}) {
		t.Fatal("identical soft-mask payload was not considered equal")
	}
	if pdfSoftMaskResourcesEqual(base, 1, 2, []byte{255, 128}) {
		t.Fatal("soft masks with different dimensions were considered equal")
	}
	if pdfSoftMaskResourcesEqual(base, 2, 1, []byte{255, 127}) {
		t.Fatal("soft masks with different alpha samples were considered equal")
	}
}


func TestPDFImageResourceDigestFromDigestsMatchesPayloadHelper(t *testing.T) {
	tests := []struct {
		name      string
		color     graphics.ImageColorSpace
		samples   []byte
		alpha     []byte
	}{
		{name: "rgb opaque", color: graphics.ImageColorSpaceRGB, samples: []byte{1, 2, 3, 4, 5, 6}},
		{name: "rgb alpha", color: graphics.ImageColorSpaceRGB, samples: []byte{1, 2, 3, 4, 5, 6}, alpha: []byte{255, 128}},
		{name: "gray opaque", color: graphics.ImageColorSpaceGray, samples: []byte{1, 2}},
		{name: "gray alpha", color: graphics.ImageColorSpaceGray, samples: []byte{1, 2}, alpha: []byte{255, 128}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sampleDigest := sha256.Sum256(test.samples)
			alphaDigest := sha256.Sum256(test.alpha)
			got := pdfImageResourceDigestFromDigests(2, 1, test.color, sampleDigest, alphaDigest, len(test.alpha) > 0)
			want := pdfImageResourceDigestWithColorSpace(2, 1, test.color, test.samples, test.alpha)
			if got != want {
				t.Fatalf("digest from precomputed parts = %x, want %x", got, want)
			}
		})
	}
}


func BenchmarkBuildVectorPagesPDFImageResourceIndex(b *testing.B) {
	const width, height = 64, 64
	baseSamples := make([]byte, width*height*3)
	for index := range baseSamples {
		baseSamples[index] = byte((index*37 + index/width*11) % 256)
	}
	for _, pageCount := range []int{4, 64, 256} {
		for _, uniqueImages := range []bool{false, true} {
			name := "repeated"
			if uniqueImages {
				name = "unique"
			}
			b.Run(fmt.Sprintf("pages-%03d/%s", pageCount, name), func(b *testing.B) {
				pages := make([]pdfVectorPage, pageCount)
				for pageIndex := range pages {
					samples := baseSamples
					if uniqueImages {
						samples = append([]byte(nil), baseSamples...)
						samples[pageIndex%len(samples)] ^= byte(pageIndex + 1)
					}
					pages[pageIndex] = pdfVectorPage{
						content: []byte("/Im001 Do\n"),
						width:   float64(width),
						height:  float64(height),
						images: []pdfImageResource{{
							Name: "Im001", Width: width, Height: height,
							RGB: samples, ColorSpace: graphics.ImageColorSpaceRGB,
						}},
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for iteration := 0; iteration < b.N; iteration++ {
					if _, err := buildVectorPagesPDF(pages, width, height); err != nil {
						b.Fatalf("buildVectorPagesPDF: %v", err)
					}
				}
			})
		}
	}
}

// BenchmarkBuildVectorPagesPDFCombinedResources measures cross-page allocation
// when font, ToUnicode, image, soft-mask, and alpha resources are shared or unique.
func BenchmarkBuildVectorPagesPDFCombinedResources(b *testing.B) {
	for _, pageCount := range []int{4, 64, 256} {
		for _, unique := range []bool{false, true} {
			name := "shared"
			if unique {
				name = "unique"
			}
			b.Run(fmt.Sprintf("pages-%03d/%s", pageCount, name), func(b *testing.B) {
				pages := make([]pdfVectorPage, pageCount)
				for pageIndex := range pages {
					fontName := fmt.Sprintf("F%03d", pageIndex+1)
					imageName := fmt.Sprintf("Im%03d", pageIndex+1)
					alpha := byte(128)
					cmap := []byte("begincmap\n1 begincodespacerange\n<00> <FF>\nendcodespacerange\nendcmap")
					rgb := []byte{32, 96, 160}
					if unique {
						alpha = byte(pageIndex)
						cmap = []byte(fmt.Sprintf("begincmap\n%% page-%03d\nendcmap", pageIndex))
						rgb = []byte{byte(pageIndex), byte(pageIndex >> 1), byte(pageIndex >> 2)}
					}
					pages[pageIndex] = pdfVectorPage{
						content: []byte(fmt.Sprintf("q\n/GS%03d gs\nBT /%s 12 Tf <41> Tj ET\n/%s Do\nQ\n", alpha, fontName, imageName)),
						fonts: map[string]pdfFontResource{
							fontName: {BaseFont: "Helvetica", ToUnicode: cmap},
						},
						images: []pdfImageResource{{
							Name: imageName, Width: 1, Height: 1,
							RGB: rgb, Alpha: []byte{alpha},
							ColorSpace: graphics.ImageColorSpaceRGB,
						}},
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				var outputBytes int
				for iteration := 0; iteration < b.N; iteration++ {
					pdf, err := buildVectorPagesPDF(pages, 612, 792)
					if err != nil {
						b.Fatalf("buildVectorPagesPDF: %v", err)
					}
					outputBytes = len(pdf)
				}
				b.ReportMetric(float64(outputBytes), "pdf-bytes/op")
			})
		}
	}
}

func TestRenderVectorBackendsPreserveRectStrokeArrayAndMatrix(t *testing.T) {
	arraySource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
0 0 1 setrgbcolor 1 setlinewidth
[1 1 4 4 8 1 4 4] rectstroke
`)
	matrixArraySource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
0 0 1 setrgbcolor 1 setlinewidth
[1 1 4 4 8 1 4 4] [2 0 0 2 0 0] rectstroke
`)

	var arraySVG, matrixSVG bytes.Buffer
	if _, err := RenderSVG(arraySource, &arraySVG, Options{}); err != nil {
		t.Fatalf("RenderSVG rectangle array rectstroke: %v", err)
	}
	if _, err := RenderSVG(matrixArraySource, &matrixSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG rectangle array with matrix: %v", err)
	}
	for name, svg := range map[string]string{"array": arraySVG.String(), "matrix array": matrixSVG.String()} {
		if !strings.Contains(svg, "<path ") || !strings.Contains(svg, "stroke=\"#0000ff\"") {
			t.Errorf("SVG %s rectstroke lost vector path or stroke color: %s", name, svg)
		}
		if got := strings.Count(svg, "M"); got < 2 {
			t.Errorf("SVG %s rectstroke contains %d move commands; want two rectangle contours: %s", name, got, svg)
		}
	}
	if !strings.Contains(matrixSVG.String(), `stroke-width="1.000000"`) ||
		!strings.Contains(matrixSVG.String(), `matrix(2.000000000 0.000000000 0.000000000 -2.000000000 0.000000000 16.000000000)`) {
		t.Fatalf("SVG rectangle-array stroke did not preserve its user-space width and optional scale matrix: %s", matrixSVG.String())
	}

	var arrayPDF, matrixPDF bytes.Buffer
	if _, err := RenderPDF(arraySource, &arrayPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF rectangle array rectstroke: %v", err)
	}
	if _, err := RenderPDF(matrixArraySource, &matrixPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF rectangle array with matrix: %v", err)
	}
	for name, pdf := range map[string]string{"array": arrayPDF.String(), "matrix array": matrixPDF.String()} {
		tokens := strings.Fields(pdf)
		moveCount, strokeCount := 0, 0
		for _, token := range tokens {
			switch token {
			case "m":
				moveCount++
			case "S":
				strokeCount++
			}
		}
		if moveCount < 2 || strokeCount != 1 {
			t.Errorf("PDF %s rectstroke has %d move operators and %d stroke operators; want at least two contours in one stroke: %s", name, moveCount, strokeCount, pdf)
		}
		if !strings.Contains(pdf, "0.000000 0.000000 1.000000 RG") {
			t.Errorf("PDF %s rectstroke lost blue stroke color: %s", name, pdf)
		}
	}
	if bytes.Equal(arrayPDF.Bytes(), matrixPDF.Bytes()) {
		t.Fatal("PDF output did not apply rectangle-array matrix")
	}
}


// TestRenderVectorBackendsPreserveRectFillArrayAcrossBackends verifies that
// rectfill's multiple rectangle contours survive rasterization and both vector
// serializers, including a non-axis-aligned current transformation matrix.
func TestRenderVectorBackendsPreserveRectFillArrayAcrossBackends(t *testing.T) {
	arraySource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
1 0 0 setrgbcolor
[1 1 4 4 8 1 4 4] rectfill
%%EOF
`)
	shearedSource := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 16
[1 0.5 0.5 1 2 0] concat
1 0 0 setrgbcolor
[1 1 4 4 8 1 4 4] rectfill
%%EOF
`)

	arrayRaster, _, err := Render(arraySource, Options{})
	if err != nil {
		t.Fatalf("Render rectangle-array rectfill: %v", err)
	}
	shearedRaster, _, err := Render(shearedSource, Options{})
	if err != nil {
		t.Fatalf("Render sheared rectangle-array rectfill: %v", err)
	}
	for _, point := range []image.Point{{X: 2, Y: 12}, {X: 9, Y: 12}} {
		got := arrayRaster.RGBA().RGBAAt(point.X, point.Y)
		if got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("raster pixel inside rectangle at %v = %+v; want opaque red", point, got)
		}
	}
	if got := arrayRaster.RGBA().RGBAAt(6, 12); got.A != 0 {
		t.Fatalf("raster pixel between rectangles = %+v; want transparent", got)
	}
	if bytes.Equal(arrayRaster.RGBA().Pix, shearedRaster.RGBA().Pix) {
		t.Fatal("raster output did not apply the sheared current transformation matrix")
	}

	var arraySVG, shearedSVG bytes.Buffer
	if _, err := RenderSVG(arraySource, &arraySVG, Options{}); err != nil {
		t.Fatalf("RenderSVG rectangle-array rectfill: %v", err)
	}
	if _, err := RenderSVG(shearedSource, &shearedSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG sheared rectangle-array rectfill: %v", err)
	}
	for name, svg := range map[string]string{"array": arraySVG.String(), "sheared array": shearedSVG.String()} {
		if !strings.Contains(svg, "<path ") || !strings.Contains(svg, "#ff0000") {
			t.Errorf("SVG %s rectfill lost vector geometry or fill color: %s", name, svg)
		}
		if got := strings.Count(svg, "M"); got < 2 {
			t.Errorf("SVG %s rectfill contains %d move commands; want two rectangle contours: %s", name, got, svg)
		}
		if !strings.Contains(svg, "fill-rule") || !strings.Contains(svg, "nonzero") {
			t.Errorf("SVG %s rectfill does not preserve PostScript nonzero fill rule: %s", name, svg)
		}
	}
	if bytes.Equal(arraySVG.Bytes(), shearedSVG.Bytes()) {
		t.Fatal("SVG output did not apply the sheared current transformation matrix")
	}

	var arrayPDF, shearedPDF bytes.Buffer
	if _, err := RenderPDF(arraySource, &arrayPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF rectangle-array rectfill: %v", err)
	}
	if _, err := RenderPDF(shearedSource, &shearedPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF sheared rectangle-array rectfill: %v", err)
	}
	for name, pdf := range map[string]string{"array": arrayPDF.String(), "sheared array": shearedPDF.String()} {
		operators, err := pdfContentOperators(pdf)
		if err != nil {
			t.Fatalf("read PDF %s rectfill operators: %v", name, err)
		}
		moveCount := 0
		for _, operator := range operators {
			if operator == "m" {
				moveCount++
			}
		}
		if moveCount < 2 || !containsString(operators, "f") {
			t.Errorf("PDF %s rectfill has %d move operators and fill operator present=%v; want two contours and one fill: %v", name, moveCount, containsString(operators, "f"), operators)
		}
		if !containsOperatorSequence(operators, "1.000000", "0.000000", "0.000000", "rg") {
			t.Errorf("PDF %s rectfill lost red fill color: %v", name, operators)
		}
	}
	if bytes.Equal(arrayPDF.Bytes(), shearedPDF.Bytes()) {
		t.Fatal("PDF output did not apply the sheared current transformation matrix")
	}
}


// TestRenderRectFillNegativeDimensionsAndRotatedCTMAcrossBackends verifies
// negative rectangle dimensions normalize to the same geometry and that a
// rotated current transformation matrix is honored by every output backend.
func TestRenderRectFillNegativeDimensionsAndRotatedCTMAcrossBackends(t *testing.T) {
	positive := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
1 0 0 setrgbcolor
2 2 5 4 rectfill
%%EOF
`)
	negative := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
1 0 0 setrgbcolor
7 6 -5 -4 rectfill
%%EOF
`)
	rotated := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
[0 1 -1 0 16 0] concat
1 0 0 setrgbcolor
2 2 5 4 rectfill
%%EOF
`)

	positiveRaster, _, err := Render(positive, Options{})
	if err != nil {
		t.Fatalf("Render positive rectfill: %v", err)
	}
	negativeRaster, _, err := Render(negative, Options{})
	if err != nil {
		t.Fatalf("Render negative-dimension rectfill: %v", err)
	}
	rotatedRaster, _, err := Render(rotated, Options{})
	if err != nil {
		t.Fatalf("Render rotated rectfill: %v", err)
	}
	if !bytes.Equal(positiveRaster.RGBA().Pix, negativeRaster.RGBA().Pix) {
		t.Fatal("negative rectangle dimensions changed rasterized fill geometry")
	}
	if bytes.Equal(positiveRaster.RGBA().Pix, rotatedRaster.RGBA().Pix) {
		t.Fatal("raster backend ignored the rotated current transformation matrix")
	}

	var positiveSVG, negativeSVG, rotatedSVG bytes.Buffer
	for _, item := range []struct {
		name string
		source []byte
		output *bytes.Buffer
	}{
		{"positive", positive, &positiveSVG},
		{"negative", negative, &negativeSVG},
		{"rotated", rotated, &rotatedSVG},
	} {
		if _, err := RenderSVG(item.source, item.output, Options{}); err != nil {
			t.Fatalf("RenderSVG %s rectfill: %v", item.name, err)
		}
		if !strings.Contains(item.output.String(), "<path ") || !strings.Contains(item.output.String(), "#ff0000") {
			t.Errorf("SVG %s rectfill lost vector path or red fill: %s", item.name, item.output.String())
		}
	}
	if !bytes.Equal(positiveSVG.Bytes(), negativeSVG.Bytes()) {
		t.Fatal("SVG backend did not normalize negative rectangle dimensions")
	}
	if bytes.Equal(positiveSVG.Bytes(), rotatedSVG.Bytes()) {
		t.Fatal("SVG backend ignored the rotated current transformation matrix")
	}

	var positivePDF, negativePDF, rotatedPDF bytes.Buffer
	for _, item := range []struct {
		name string
		source []byte
		output *bytes.Buffer
	}{
		{"positive", positive, &positivePDF},
		{"negative", negative, &negativePDF},
		{"rotated", rotated, &rotatedPDF},
	} {
		if _, err := RenderPDF(item.source, item.output, Options{}); err != nil {
			t.Fatalf("RenderPDF %s rectfill: %v", item.name, err)
		}
		operators, err := pdfContentOperators(item.output.String())
		if err != nil {
			t.Fatalf("read PDF %s rectfill operators: %v", item.name, err)
		}
		if !containsString(operators, "f") || !containsOperatorSequence(operators, "1.000000", "0.000000", "0.000000", "rg") {
			t.Errorf("PDF %s rectfill lost fill operator or red color: %v", item.name, operators)
		}
	}
	if !bytes.Equal(positivePDF.Bytes(), negativePDF.Bytes()) {
		t.Fatal("PDF backend did not normalize negative rectangle dimensions")
	}
	if bytes.Equal(positivePDF.Bytes(), rotatedPDF.Bytes()) {
		t.Fatal("PDF backend ignored the rotated current transformation matrix")
	}
}


// TestRenderRectStrokePreservesLineStyleAcrossBackends verifies that rectstroke
// carries the active width, cap, join, and miter limit into raster and vector
// output rather than treating rectangle outlines as a special unstyled path.
func TestRenderRectStrokePreservesLineStyleAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 20
4 setlinewidth
2 setlinecap
2 setlinejoin
3 setmiterlimit
0 0 1 setrgbcolor
3 3 12 10 rectstroke
%%EOF
`)

	surface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render styled rectstroke: %v", err)
	}
	pixels := surface.RGBA()
	// The 4-unit outline is centered on the rectangle boundary. These points
	// distinguish the requested width from a one-unit default stroke.
	for _, point := range []image.Point{{X: 3, Y: 12}, {X: 14, Y: 12}, {X: 8, Y: 7}} {
		got := pixels.RGBAAt(point.X, point.Y)
		if got != (color.RGBA{B: 255, A: 255}) {
			t.Errorf("styled rectstroke edge at %v = %+v; want opaque blue", point, got)
		}
	}
	if got := pixels.RGBAAt(8, 12); got.A != 0 {
		t.Fatalf("styled rectstroke interior = %+v; want unpainted interior", got)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG styled rectstroke: %v", err)
	}
	for _, fragment := range []string{
		`stroke-width="4.000000"`,
		`stroke-linecap="square"`,
		`stroke-linejoin="bevel"`,
		`stroke-miterlimit="3.000000"`,
		`stroke="#0000ff"`,
	} {
		if !strings.Contains(svg.String(), fragment) {
			t.Errorf("SVG styled rectstroke missing %q: %s", fragment, svg.String())
		}
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF styled rectstroke: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF styled rectstroke operators: %v", err)
	}
	for _, sequence := range [][]string{
		{"4.000000", "w"},
		{"2", "J"},
		{"2", "j"},
		{"3.000000", "M"},
		{"0.000000", "0.000000", "1.000000", "RG"},
		{"S"},
	} {
		if !containsOperatorSequence(operators, sequence...) {
			t.Errorf("PDF styled rectstroke missing operator sequence %v: %v", sequence, operators)
		}
	}
}

// TestRenderRectStrokePreservesDashPatternAcrossBackends verifies that rectstroke
// expands the active dash pattern consistently instead of emitting a solid outline.
func TestRenderEPSRoundDashedStrokeUnderReflectedNonUniformCTMAcrossBackends(t *testing.T) {
	makeSource := func(cap, join int) []byte {
		return []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 24 12
[-1 0 0 0.5 24 0] concat
4 setlinewidth
%d setlinecap
%d setlinejoin
[15 4] 0 setdash
newpath 2 8 moveto 10 8 lineto 10 0 lineto stroke
%%%%EOF
`, cap, join))
	}
	// The 15-unit on interval crosses the corner and ends at user-space
	// coordinate (10, 1), so both vector backends must preserve the exact
	// dash endpoint while applying the reflected, non-uniform CTM.
	roundSource := makeSource(1, 1)
	buttSource := makeSource(0, 0)

	roundRaster, _, err := Render(roundSource, Options{})
	if err != nil {
		t.Fatalf("Render round dashed EPS stroke: %v", err)
	}
	buttRaster, _, err := Render(buttSource, Options{})
	if err != nil {
		t.Fatalf("Render butt dashed EPS stroke: %v", err)
	}
	if bytes.Equal(roundRaster.RGBA().Pix, buttRaster.RGBA().Pix) {
		t.Fatal("raster output did not reflect round cap/join under reflected nonuniform CTM")
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(roundSource, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG round dashed EPS stroke: %v", err)
	}
	svgSource := svg.String()
	for _, fragment := range []string{`stroke-linecap="round"`, `stroke-linejoin="round"`, `transform="matrix(`} {
		if !strings.Contains(svgSource, fragment) {
			t.Errorf("SVG omitted round stroke style or reflected affine transform %q: %s", fragment, svgSource)
		}
	}
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG emitted native dash styling instead of explicit transformed runs: %s", svgSource)
	}
	if !strings.Contains(svgSource, `d="M 2.000000000 8.000000000 L 10.000000000 8.000000000 L 10.000000000 1.000000000"`) {
		t.Errorf("SVG did not preserve the exact 15-unit dash endpoint across the reflected non-uniform CTM: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(roundSource, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF round dashed EPS stroke: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsOperatorSequence(operators, "1", "J") {
		t.Errorf("PDF omitted round line cap operator: %v", operators)
	}
	if !containsOperatorSequence(operators, "1", "j") {
		t.Errorf("PDF omitted round line join operator: %v", operators)
	}
	if !containsString(operators, "cm") {
		t.Errorf("PDF omitted reflected nonuniform affine transform: %v", operators)
	}
	if strings.Contains(pdf.String(), "[15.000000 4.000000] 0.000000 d") {
		t.Fatalf("PDF emitted native dash styling instead of explicit transformed runs: %s", pdf.String())
	}
	if !containsOperatorSequence(operators,
		"2.000000", "8.000000", "m",
		"10.000000", "8.000000", "l",
		"10.000000", "1.000000", "l",
		"S") {
		t.Errorf("PDF did not preserve the exact 15-unit dash endpoint across the reflected non-uniform CTM: %v", operators)
	}
}

func TestRenderEPSDashedCornerPreservesCapJoinAndAffineCTMAcrossBackends(t *testing.T) {
	makeSource := func(cap, join int) []byte {
		return []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 24 20
[1 0.25 0.5 1 1 0] concat
2 setlinewidth
%d setlinecap
%d setlinejoin
[15 4] 0 setdash
newpath 2 8 moveto 10 8 lineto 10 2 lineto stroke
%%%%EOF
`, cap, join))
	}

	// The first dash spans the corner, so line-join semantics are observable
	// in addition to the cap style at the two exposed dash endpoints.
	squareBevel := makeSource(2, 2)
	buttMiter := makeSource(0, 0)
	squareSurface, _, err := Render(squareBevel, Options{})
	if err != nil {
		t.Fatalf("Render square/bevel EPS stroke: %v", err)
	}
	buttSurface, _, err := Render(buttMiter, Options{})
	if err != nil {
		t.Fatalf("Render butt/miter EPS stroke: %v", err)
	}
	if bytes.Equal(squareSurface.RGBA().Pix, buttSurface.RGBA().Pix) {
		t.Fatal("raster output did not reflect the EPS line cap/join changes")
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(squareBevel, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG square/bevel EPS stroke: %v", err)
	}
	svgSource := svg.String()
	for _, fragment := range []string{
		`stroke-linecap="square"`,
			`stroke-linejoin="bevel"`,
			`matrix(1.000000000 -0.250000000 0.500000000 -1.000000000 1.000000000 20.000000000)`,
	} {
		if !strings.Contains(svgSource, fragment) {
			t.Errorf("SVG omitted dashed stroke style or affine transform %q: %s", fragment, svgSource)
		}
	}
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG unexpectedly delegated explicit dash geometry to native dash styling: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(squareBevel, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF square/bevel EPS stroke: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF content operators: %v", err)
	}
	if !containsOperatorSequence(operators, "2", "J") {
		t.Errorf("PDF omitted square line cap operator: %v", operators)
	}
	if !containsOperatorSequence(operators, "2", "j") {
		t.Errorf("PDF omitted bevel line join operator: %v", operators)
	}
	if !containsOperatorSequence(operators, "1.000000", "-0.250000", "0.500000", "-1.000000", "1.000000", "20.000000", "cm") {
		t.Errorf("PDF omitted EPS affine CTM: %v", operators)
	}
	if strings.Contains(pdf.String(), "[15.000000 4.000000] 0.000000 d") {
		t.Fatalf("PDF unexpectedly emitted native dash operator instead of explicit runs: %v", operators)
	}
}

// TestRenderEPSAffineDashedCornerClipAcrossBackends verifies that a dash
// which spans an affine corner remains clipped consistently in raster and
// vector output. The clip is established before the CTM to exercise the
// device-space clip chain independently of the transformed stroke geometry.
func TestRenderEPSAffineDashedCornerClipAcrossBackends(t *testing.T) {
	makeSource := func(withClip bool) []byte {
		clip := ""
		if withClip {
			clip = "newpath 0 0 moveto 11 0 lineto 11 9 lineto 0 9 lineto closepath clip\n"
		}
		return []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
			"%%BoundingBox: 0 0 24 20\n" +
			clip +
			"[1 0.25 0.5 1 1 0] concat\n" +
			"2 setlinewidth\n" +
			"0 setlinecap\n" +
			"0 setlinejoin\n" +
			"[15 4] 0 setdash\n" +
			"newpath 2 8 moveto 10 8 lineto 10 2 lineto stroke\n" +
			"%%EOF\n")
	}

	clippedSource, unclippedSource := makeSource(true), makeSource(false)
	clipped, _, err := Render(clippedSource, Options{})
	if err != nil {
		t.Fatalf("Render clipped affine dashed corner: %v", err)
	}
	unclipped, _, err := Render(unclippedSource, Options{})
	if err != nil {
		t.Fatalf("Render unclipped affine dashed corner: %v", err)
	}
	clippedPixels, unclippedPixels := clipped.RGBA(), unclipped.RGBA()
	count := func(pixels *image.RGBA) int {
		n := 0
		for y := pixels.Bounds().Min.Y; y < pixels.Bounds().Max.Y; y++ {
			for x := pixels.Bounds().Min.X; x < pixels.Bounds().Max.X; x++ {
				if pixels.RGBAAt(x, y).A != 0 {
					n++
				}
			}
		}
		return n
	}
	if got, want := count(clippedPixels), count(unclippedPixels); got == 0 || got >= want {
		t.Fatalf("clipped affine corner painted %d pixels; want a nonempty strict subset of %d", got, want)
	}
	for y := clippedPixels.Bounds().Min.Y; y < clippedPixels.Bounds().Max.Y; y++ {
		for x := clippedPixels.Bounds().Min.X; x < clippedPixels.Bounds().Max.X; x++ {
			if clippedPixels.RGBAAt(x, y).A != 0 && unclippedPixels.RGBAAt(x, y).A == 0 {
				t.Fatalf("clipped affine dash introduced coverage at (%d,%d)", x, y)
			}
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(clippedSource, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG clipped affine dashed corner: %v", err)
	}
	svgText := svg.String()
	if !strings.Contains(svgText, "<clipPath") || !strings.Contains(svgText, "clip-path=") ||
		!strings.Contains(svgText, "stroke-linejoin=\"miter\"") {
		t.Fatalf("SVG omitted the clipped affine dashed-corner geometry: %s", svgText)
	}
	if strings.Contains(svgText, "stroke-dasharray=") {
		t.Fatalf("SVG delegated explicit dash geometry to native dash styling: %s", svgText)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(clippedSource, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF clipped affine dashed corner: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF clipped affine dashed-corner operators: %v", err)
	}
	clipIndex, strokeIndex := -1, -1
	for i := 0; i+1 < len(operators); i++ {
		if operators[i] == "W" && operators[i+1] == "n" && clipIndex < 0 {
			clipIndex = i
		}
		if operators[i] == "S" {
			strokeIndex = i
		}
	}
	if clipIndex < 0 || strokeIndex <= clipIndex {
		t.Fatalf("PDF did not apply the clip before the explicit dashed stroke: clip=%d stroke=%d operators=%v", clipIndex, strokeIndex, operators)
	}
	if strings.Contains(pdf.String(), "[15.000000 4.000000] 0.000000 d") {
		t.Fatalf("PDF delegated explicit dash geometry to native dash styling: %s", pdf.String())
	}
}

// TestRenderEPSAffineDashBoundaryAdjacentToCornerAcrossBackends distinguishes
// a dash ending just before a corner from one continuing just beyond it.
// This makes the cap-versus-join transition observable in all three backends.
func TestRenderEPSAffineDashBoundaryAdjacentToCornerAcrossBackends(t *testing.T) {
	makeSource := func(onLength float64) []byte {
		return []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 24 20
[1 0.25 0.5 1 1 0] concat
2 setlinewidth
0 setlinecap
0 setlinejoin
[%.1f 4] 0 setdash
newpath 2 8 moveto 10 8 lineto 10 2 lineto stroke
%%%%EOF
`, onLength))
	}
	beforeCorner, acrossCorner := makeSource(7.5), makeSource(8.5)
	beforeRaster, _, err := Render(beforeCorner, Options{})
	if err != nil {
		t.Fatalf("Render dash ending before affine corner: %v", err)
	}
	acrossRaster, _, err := Render(acrossCorner, Options{})
	if err != nil {
		t.Fatalf("Render dash continuing across affine corner: %v", err)
	}
	if bytes.Equal(beforeRaster.RGBA().Pix, acrossRaster.RGBA().Pix) {
		t.Fatal("raster output did not distinguish a dash cap before the corner from a continuous corner join")
	}

	var beforeSVG, acrossSVG bytes.Buffer
	if _, err := RenderSVG(beforeCorner, &beforeSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG dash ending before affine corner: %v", err)
	}
	if _, err := RenderSVG(acrossCorner, &acrossSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG dash continuing across affine corner: %v", err)
	}
	if beforeSVG.String() == acrossSVG.String() {
		t.Fatal("SVG output did not preserve the changed dash endpoint around the affine corner")
	}
	for name, output := range map[string]string{"before": beforeSVG.String(), "across": acrossSVG.String()} {
		if strings.Contains(output, "stroke-dasharray=") {
			t.Errorf("%s SVG delegated the dash to native styling: %s", name, output)
		}
		if !strings.Contains(output, "matrix(1.000000000 -0.250000000 0.500000000 -1.000000000 1.000000000 20.000000000)") {
			t.Errorf("%s SVG omitted the affine transform: %s", name, output)
		}
	}

	var beforePDF, acrossPDF bytes.Buffer
	if _, err := RenderPDF(beforeCorner, &beforePDF, Options{}); err != nil {
		t.Fatalf("RenderPDF dash ending before affine corner: %v", err)
	}
	if _, err := RenderPDF(acrossCorner, &acrossPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF dash continuing across affine corner: %v", err)
	}
	if beforePDF.String() == acrossPDF.String() {
		t.Fatal("PDF output did not preserve the changed dash endpoint around the affine corner")
	}
	for name, output := range map[string]string{"before": beforePDF.String(), "across": acrossPDF.String()} {
		if strings.Contains(output, "] 0.000000 d") {
			t.Errorf("%s PDF delegated the dash to a native dash operator: %s", name, output)
		}
		operators, err := pdfContentOperators(output)
		if err != nil {
			t.Fatalf("read %s PDF content operators: %v", name, err)
		}
		if !containsString(operators, "cm") || !containsString(operators, "S") {
			t.Errorf("%s PDF omitted affine stroke operators: %v", name, operators)
		}
	}
}

func TestRenderEPSZeroDashEntriesAtExactPhaseBoundaryAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
1 setlinewidth
0 setlinecap
[0 2 3 1] 2 setdash
newpath 0 8 moveto 12 8 lineto stroke
%%EOF
`)

	rasterSurface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render EPS zero-entry dashed stroke: %v", err)
	}
	// With phase 2, the initial zero-length on entry and first off interval
	// have been consumed. The next zero-length on entry joins adjacent off
	// intervals, leaving visible intervals [0,3) and [6,9).
	for x := 0; x < 12; x++ {
		wantOn := x < 3 || (x >= 6 && x < 9)
		painted := false
		for _, y := range []int{3, 4} {
			if rasterSurface.RGBA().RGBAAt(x, y).A != 0 {
				painted = true
			}
		}
		if painted != wantOn {
			t.Errorf("raster column %d painted=%t; want %t for exact phase boundary", x, painted, wantOn)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG EPS zero-entry dashed stroke: %v", err)
	}
	svg := svgOutput.String()
	if strings.Contains(svg, "stroke-dasharray=") || strings.Count(svg, "M ") != 2 {
		t.Fatalf("SVG should serialize exactly two explicit dash runs: %s", svg)
	}
	for _, coordinate := range []string{"0.000000", "3.000000", "6.000000", "9.000000"} {
		if !strings.Contains(svg, coordinate) {
			t.Errorf("SVG dash geometry is missing boundary coordinate %s: %s", coordinate, svg)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF EPS zero-entry dashed stroke: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Contains(pdf, "] 0.000000 d") || strings.Count(pdf, " m\n") != 2 {
		t.Fatalf("PDF should serialize exactly two explicit dash runs: %s", pdf)
	}
	for _, coordinate := range []string{"0.000000", "3.000000", "6.000000", "9.000000"} {
		if !strings.Contains(pdf, coordinate) {
			t.Errorf("PDF dash geometry is missing boundary coordinate %s: %s", coordinate, pdf)
		}
	}
}

func TestRenderEPSZeroLengthOffEntriesPreserveContinuousClosedStrokeAcrossBackends(t *testing.T) {
	makeSource := func(dash string) []byte {
		return []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 24 20
2 setlinewidth
0 setlinecap
0 setlinejoin
` + dash + `
newpath 2 2 moveto 18 2 lineto 18 14 lineto 2 14 lineto closepath stroke
%%EOF
`)
	}

	solid, _, err := Render(makeSource("[] 0 setdash"), Options{})
	if err != nil {
		t.Fatalf("render solid EPS reference: %v", err)
	}
	zeroGap, _, err := Render(makeSource("[1 0] 0 setdash"), Options{})
	if err != nil {
		t.Fatalf("render EPS stroke with zero-length off entries: %v", err)
	}
	if !bytes.Equal(solid.RGBA().Pix, zeroGap.RGBA().Pix) {
		t.Fatal("zero-length off entries changed raster coverage or introduced dash caps at closed-path vertices")
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(makeSource("[1 0] 0 setdash"), &svgOutput, Options{}); err != nil {
		t.Fatalf("render SVG zero-gap EPS: %v", err)
	}
	svg := svgOutput.String()
	if strings.Contains(svg, "stroke-dasharray=") || strings.Count(svg, "<path") != 1 || !strings.Contains(svg, " Z") {
		t.Fatalf("SVG should emit one explicitly closed continuous path without native dash delegation: %s", svg)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(makeSource("[1 0] 0 setdash"), &pdfOutput, Options{}); err != nil {
		t.Fatalf("render PDF zero-gap EPS: %v", err)
	}
	pdf := pdfOutput.String()
	if strings.Contains(pdf, "] 0.000000 d") {
		t.Fatalf("PDF delegated a zero-gap pattern to a native dash operator: %s", pdf)
	}
	operators, err := pdfContentOperators(pdf)
	if err != nil {
		t.Fatalf("read zero-gap PDF content operators: %v", err)
	}
	if !containsString(operators, "h") || !containsString(operators, "S") {
		t.Fatalf("PDF omitted the closed continuous stroke path: %v", operators)
	}
}

func TestRenderRectStrokePreservesDashPatternAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 16
1 setlinewidth
0 setlinecap
[3 2] 0 setdash
2 4 12 6 rectstroke
%%EOF
`)

	surface, _, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render dashed rectstroke: %v", err)
	}
	pixels := surface.RGBA()
	// The lower edge starts with a 3-unit on run, then a 2-unit gap.
	for _, x := range []int{3, 8, 13} {
		if got := pixels.RGBAAt(x, 12); got.A == 0 {
			t.Errorf("expected dash-on pixel at (%d,12), got transparent", x)
		}
	}
	for _, x := range []int{6, 11} {
		if got := pixels.RGBAAt(x, 12); got.A != 0 {
			t.Errorf("expected dash-off pixel at (%d,12), got %+v", x, got)
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(source, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG dashed rectstroke: %v", err)
	}
	svgSource := svg.String()
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG emitted a native dash array instead of explicit dash runs: %s", svgSource)
	}
	if strings.Count(svgSource, "M ") < 4 {
		t.Fatalf("SVG did not preserve multiple dashed rectangle edge runs: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF dashed rectstroke: %v", err)
	}
	pdfSource := pdf.String()
	if strings.Contains(pdfSource, "] 0.000000 d") {
		t.Fatalf("PDF emitted a native dash operator instead of explicit dash runs: %s", pdfSource)
	}
	if strings.Count(pdfSource, " m\n") < 4 {
		t.Fatalf("PDF did not preserve multiple dashed rectangle edge runs: %s", pdfSource)
	}
}

// TestRenderRectStrokeDashPatternWithOptionalMatrixAcrossBackends verifies that
// the temporary rectstroke matrix transforms dashed geometry in every backend.
func TestRenderRectStrokeDashPatternWithOptionalMatrixAcrossBackends(t *testing.T) {
	makeSource := func(dash, matrix string) []byte {
		return []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
1 setlinewidth
0 setlinecap
` + dash + `
1 1 12 8 ` + matrix + ` rectstroke
%%EOF
`)
	}
	rotation := "[2 0 0 2 0 0]"
	dashedSource := makeSource("[3 2] 0 setdash", rotation)
	solidSource := makeSource("[] 0 setdash", rotation)
	untransformedDashedSource := makeSource("[3 2] 0 setdash", "")

	dashedRaster, _, err := Render(dashedSource, Options{})
	if err != nil {
		t.Fatalf("Render matrix rectstroke with dash: %v", err)
	}
	solidRaster, _, err := Render(solidSource, Options{})
	if err != nil {
		t.Fatalf("Render matrix solid rectstroke: %v", err)
	}
	countPainted := func(img *image.RGBA) int {
		count := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if img.RGBAAt(x, y).A != 0 {
					count++
				}
			}
		}
		return count
	}
	dashedPixels := countPainted(dashedRaster.RGBA())
	solidPixels := countPainted(solidRaster.RGBA())
	if dashedPixels == 0 || dashedPixels >= solidPixels {
		t.Fatalf("matrix dashed rectstroke painted %d pixels; want a nonempty subset of solid outline (%d)", dashedPixels, solidPixels)
	}
	untransformedDashedRaster, _, err := Render(untransformedDashedSource, Options{})
	if err != nil {
		t.Fatalf("Render untransformed dashed rectstroke: %v", err)
	}
	if bytes.Equal(dashedRaster.RGBA().Pix, untransformedDashedRaster.RGBA().Pix) {
		t.Fatal("rectstroke optional matrix did not change dash geometry")
	}

	var dashedSVG, solidSVG bytes.Buffer
	if _, err := RenderSVG(dashedSource, &dashedSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG matrix dashed rectstroke: %v", err)
	}
	if _, err := RenderSVG(solidSource, &solidSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG matrix solid rectstroke: %v", err)
	}
	var untransformedDashedSVG bytes.Buffer
	if _, err := RenderSVG(untransformedDashedSource, &untransformedDashedSVG, Options{}); err != nil {
		t.Fatalf("RenderSVG untransformed dashed rectstroke: %v", err)
	}
	dashedSVGSource, solidSVGSource := dashedSVG.String(), solidSVG.String()
	if dashedSVGSource == untransformedDashedSVG.String() {
		t.Fatal("SVG backend ignored the rectstroke optional matrix's dash transform")
	}
	if strings.Contains(dashedSVGSource, "stroke-dasharray=") {
		t.Fatalf("SVG emitted native dash styling instead of transformed dash runs: %s", dashedSVGSource)
	}
	if strings.Count(dashedSVGSource, "M ") <= strings.Count(solidSVGSource, "M ") {
		t.Fatalf("SVG matrix dash pattern did not expand into additional path runs: dashed=%s solid=%s", dashedSVGSource, solidSVGSource)
	}

	var dashedPDF, solidPDF bytes.Buffer
	if _, err := RenderPDF(dashedSource, &dashedPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF matrix dashed rectstroke: %v", err)
	}
	if _, err := RenderPDF(solidSource, &solidPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF matrix solid rectstroke: %v", err)
	}
	var untransformedDashedPDF bytes.Buffer
	if _, err := RenderPDF(untransformedDashedSource, &untransformedDashedPDF, Options{}); err != nil {
		t.Fatalf("RenderPDF untransformed dashed rectstroke: %v", err)
	}
	dashedPDFSource, solidPDFSource := dashedPDF.String(), solidPDF.String()
	if dashedPDFSource == untransformedDashedPDF.String() {
		t.Fatal("PDF backend ignored the rectstroke optional matrix's dash transform")
	}
	if strings.Contains(dashedPDFSource, "] 0.000000 d") {
		t.Fatalf("PDF emitted native dash styling instead of transformed dash runs: %s", dashedPDFSource)
	}
	if strings.Count(dashedPDFSource, " m\n") <= strings.Count(solidPDFSource, " m\n") {
		t.Fatalf("PDF matrix dash pattern did not expand into additional path runs: dashed=%s solid=%s", dashedPDFSource, solidPDFSource)
	}
}



func TestRenderVectorPagesUseDocumentHiResFallbackAndPageOverride(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: 0.25 0.5 10.75 10.5
%%BoundingBox: 0 0 11 11
%%EndComments
%%Page: fallback 1
newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath 1 0 0 setrgbcolor fill
showpage
%%Page: explicit 2
%%PageBoundingBox: 20 30 30 40
newpath 21 31 moveto 29 31 lineto 29 39 lineto 21 39 lineto closepath 0 0 1 setrgbcolor fill
showpage
%%EOF
`)

	svgPages, _, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 2 {
		t.Fatalf("SVG page count = %d; want 2", len(svgPages))
	}
	for index, page := range svgPages {
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Fatalf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
	}
	if !strings.Contains(string(svgPages[0]), `width="10.5" height="10" viewBox="0 0 10.5 10"`) ||
		!strings.Contains(string(svgPages[0]), "translate(0.000000000 -29.500000000) scale(0.954545455 1.000000000)") {
		t.Fatalf("page without local DSC bounds did not retain document HiRes geometry: %s", svgPages[0])
	}
	if !strings.Contains(string(svgPages[1]), "<g transform=") || !strings.Contains(string(svgPages[1]), "translate(-") {
		t.Fatalf("page-local integer BoundingBox did not override document HiRes bounds: %s", svgPages[1])
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdfText := pdf.String()
	for _, mediaBox := range []string{
		"/MediaBox [0 0 10.500000 10.000000]",
		"/MediaBox [0 0 10.000000 10.000000]",
	} {
		if !strings.Contains(pdfText, mediaBox) {
			t.Errorf("PDF is missing page-specific MediaBox %q", mediaBox)
		}
	}
}


func TestRenderVectorPagesUseFractionalNegativeHiResBounds(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 1
%%HiResBoundingBox: 0 0 10 10
%%EndComments
%%Page: fractional 1
%%PageBoundingBox: -3 -2 8 9
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath 0 0 1 setrgbcolor fill
showpage
%%EOF
`)

	svgPages, _, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(svgPages) != 1 {
		t.Fatalf("SVG page count = %d; want 1", len(svgPages))
	}
	svg := string(svgPages[0])
	for _, fragment := range []string{
		`width="9.5" height="10" viewBox="0 0 9.5 10"`,
		`<g transform="translate(0.000000000 -1.500000000) scale(0.950000000 1.000000000)">`,
	} {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG is missing page-local HiRes geometry %q: %s", fragment, svg)
		}
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(source, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	pdfText := pdf.String()
	for _, fragment := range []string{
		"/MediaBox [0 0 9.500000 10.000000]",
		"0.950000 0 0 -1.000000 0 11.500000 cm",
	} {
		if !strings.Contains(pdfText, fragment) {
			t.Errorf("PDF is missing page-local HiRes geometry %q: %s", fragment, pdfText)
		}
	}
}


func TestSelectedVectorPagesPreserveFractionalNegativeHiResGeometry(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: -100 -100 100 100
%%BoundingBox: -100 -100 100 100
%%EndComments
%%Page: distant 1
%%PageBoundingBox: -90 -90 90 90
newpath -80 -80 moveto 80 -80 lineto 80 80 lineto -80 80 lineto closepath 1 0 0 setrgbcolor fill
showpage
%%Page: fractional 2
%%PageBoundingBox: -3 -2 8 9
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath 0 0 1 setrgbcolor fill
showpage
%%EOF
`)

	fullSVG, fullSVGInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, Options{}, "2")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection(2): %v", err)
	}
	if len(fullSVG) != 2 || fullSVGInfo.Pages != 2 ||
		len(selectedSVG) != 1 || selectedSVGInfo.Pages != 1 {
		t.Fatalf("SVG full/selected pages = %d/%d and %d/%d; want 2 and 1",
			len(fullSVG), fullSVGInfo.Pages, len(selectedSVG), selectedSVGInfo.Pages)
	}
	if !bytes.Equal(selectedSVG[0], fullSVG[1]) {
		t.Fatal("selected SVG page 2 differs from full-render page 2")
	}
	if !strings.Contains(string(selectedSVG[0]), `width="9.5" height="10" viewBox="0 0 9.5 10"`) ||
		!strings.Contains(string(selectedSVG[0]), "scale(0.950000000 1.000000000)") {
		t.Fatalf("selected SVG lost fractional page viewport or device-scale compensation: %s", selectedSVG[0])
	}

	var fullPDF, selectedPDF bytes.Buffer
	fullPDFInfo, err := RenderPDF(source, &fullPDF, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, Options{}, "2")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(2): %v", err)
	}
	if fullPDFInfo.Pages != 2 || strings.Count(fullPDF.String(), "/Type /Page /Parent") != 2 ||
		selectedPDFInfo.Pages != 1 || strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 {
		t.Fatalf("PDF full/selected pages = %d/%d and %d/%d; want 2 and 1",
			strings.Count(fullPDF.String(), "/Type /Page /Parent"), fullPDFInfo.Pages,
			strings.Count(selectedPDF.String(), "/Type /Page /Parent"), selectedPDFInfo.Pages)
	}
	if !strings.Contains(selectedPDF.String(), "/MediaBox [0 0 9.500000 10.000000]") {
		t.Fatalf("selected PDF lost fractional page MediaBox: %s", selectedPDF.String())
	}
	if !bytes.Equal(
		pdfPageContentForSelectionTest(t, selectedPDF.Bytes(), 3),
		pdfPageContentForSelectionTest(t, fullPDF.Bytes(), 5),
	) {
		t.Fatal("selected PDF page 2 content differs from full-render page 2")
	}
}

func TestSelectedVectorPagesPreserveHiResGeometryWithExplicitOutputSizing(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: -100 -100 100 100
%%BoundingBox: -100 -100 100 100
%%EndComments
%%Page: distant 1
%%PageBoundingBox: -90 -90 90 90
newpath -80 -80 moveto 80 -80 lineto 80 80 lineto -80 80 lineto closepath 1 0 0 setrgbcolor fill
showpage
%%Page: fractional 2
%%PageBoundingBox: -3 -2 8 9
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath 0 0 1 setrgbcolor fill
showpage
%%EOF
`)

	tests := []struct {
		name    string
		options Options
	}{
		{name: "explicit DPI", options: Options{DPI: 144}},
		{name: "explicit width", options: Options{Width: 192}},
		{name: "explicit height", options: Options{Height: 128}},
		{name: "explicit width and height", options: Options{Width: 192, Height: 128}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fullSVG, fullSVGInfo, err := RenderSVGPages(source, test.options)
			if err != nil {
				t.Fatalf("RenderSVGPages: %v", err)
			}
			selectedSVG, selectedSVGInfo, err := RenderSVGPageSelection(source, test.options, "2")
			if err != nil {
				t.Fatalf("RenderSVGPageSelection(2): %v", err)
			}
			if len(fullSVG) != 2 || fullSVGInfo.Pages != 2 ||
				len(selectedSVG) != 1 || selectedSVGInfo.Pages != 1 {
				t.Fatalf("SVG full/selected pages = %d/%d and %d/%d; want 2 and 1",
					len(fullSVG), fullSVGInfo.Pages, len(selectedSVG), selectedSVGInfo.Pages)
			}
			if !bytes.Equal(selectedSVG[0], fullSVG[1]) {
				t.Fatalf("selected SVG differs from full-render page 2 with options %+v", test.options)
			}

			var fullPDF, selectedPDF bytes.Buffer
			fullPDFInfo, err := RenderPDF(source, &fullPDF, test.options)
			if err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			selectedPDFInfo, err := RenderPDFPageSelection(source, &selectedPDF, test.options, "2")
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(2): %v", err)
			}
			if fullPDFInfo.Pages != 2 || selectedPDFInfo.Pages != 1 ||
				strings.Count(fullPDF.String(), "/Type /Page /Parent") != 2 ||
				strings.Count(selectedPDF.String(), "/Type /Page /Parent") != 1 {
				t.Fatalf("PDF full/selected page counts = %d/%d and %d/%d; want 2 and 1",
					strings.Count(fullPDF.String(), "/Type /Page /Parent"), fullPDFInfo.Pages,
					strings.Count(selectedPDF.String(), "/Type /Page /Parent"), selectedPDFInfo.Pages)
			}
			if !strings.Contains(selectedPDF.String(), "/MediaBox [0 0 9.500000 10.000000]") {
				t.Fatalf("selected PDF lost fractional page MediaBox with options %+v: %s",
					test.options, selectedPDF.String())
			}
			if !bytes.Equal(
				pdfPageContentForSelectionTest(t, selectedPDF.Bytes(), 3),
				pdfPageContentForSelectionTest(t, fullPDF.Bytes(), 5),
			) {
				t.Fatalf("selected PDF content differs from full-render page 2 with options %+v", test.options)
			}
		})
	}
}

func TestSelectedRasterPagesMatchFullRenderWithExplicitOutputSizing(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: 0 0 10 10
%%EndComments
%%Page: negative-fractional 1
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
1 0 0 setrgbcolor newpath -2.25 -1.5 moveto 7.25 -1.5 lineto 7.25 8.5 lineto -2.25 8.5 lineto closepath fill showpage
%%Page: positive-fractional 2
%%PageHiResBoundingBox: 20.5 30.25 30.75 40.5
0 0 1 setrgbcolor newpath 20.5 30.25 moveto 30.75 30.25 lineto 30.75 40.5 lineto 20.5 40.5 lineto closepath fill showpage
%%EOF
`)

	tests := []struct {
		name    string
		options Options
	}{
		{name: "explicit DPI", options: Options{DPI: 144}},
		{name: "explicit width", options: Options{Width: 20}},
		{name: "explicit height", options: Options{Height: 11}},
		{name: "explicit width and height", options: Options{Width: 20, Height: 11}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fullPNG, fullPNGInfo, err := RenderPNGPages(source, test.options)
			if err != nil {
				t.Fatalf("RenderPNGPages: %v", err)
			}
			selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, test.options, "2")
			if err != nil {
				t.Fatalf("RenderPNGPageSelection(2): %v", err)
			}
			if fullPNGInfo.Pages != 2 || len(fullPNG) != 2 ||
				selectedPNGInfo.Pages != 1 || len(selectedPNG) != 1 {
				t.Fatalf("PNG full/selected pages = %d/%d and %d/%d; want 2 and 1",
					len(fullPNG), fullPNGInfo.Pages, len(selectedPNG), selectedPNGInfo.Pages)
			}
			if !bytes.Equal(selectedPNG[0], fullPNG[1]) {
				t.Fatalf("selected PNG page 2 differs from full-render page with options %+v", test.options)
			}

			fullJPEG, fullJPEGInfo, err := RenderJPEGPages(source, 95, color.White, test.options)
			if err != nil {
				t.Fatalf("RenderJPEGPages: %v", err)
			}
			selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 95, color.White, test.options, "2")
			if err != nil {
				t.Fatalf("RenderJPEGPageSelection(2): %v", err)
			}
			if fullJPEGInfo.Pages != 2 || len(fullJPEG) != 2 ||
				selectedJPEGInfo.Pages != 1 || len(selectedJPEG) != 1 {
				t.Fatalf("JPEG full/selected pages = %d/%d and %d/%d; want 2 and 1",
					len(fullJPEG), fullJPEGInfo.Pages, len(selectedJPEG), selectedJPEGInfo.Pages)
			}
			if !bytes.Equal(selectedJPEG[0], fullJPEG[1]) {
				t.Fatalf("selected JPEG page 2 differs from full-render page with options %+v", test.options)
			}
		})
	}
}

func TestSelectedRasterPagesPreserveExplicitSizingWithCompactAbsoluteOrigin(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: -11 -6 1031 36
%%EndComments
%%Page: distant 1
%%PageBoundingBox: 1004 -3 1026 19
%%PageHiResBoundingBox: 1004.75 -2.25 1025.25 18.25
gsave
newpath 1006 8 moveto 1018 8 lineto 1018 19 lineto 1006 19 lineto closepath clip
1 0 0 setrgbcolor 2 2 true [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 994.1538461538462 3.6923076923076925] <8040> imagemask
grestore
showpage
%%Page: selected 2
%%PageBoundingBox: -6 -3 16 19
%%PageHiResBoundingBox: -5.25 -2.25 15.25 18.25
gsave
newpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip
0 0 1 setrgbcolor 2 2 false [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 0.15384615384615385 2.6923076923076925] <8040> imagemask
grestore
showpage
%%EOF
`)

	fullOptions := Options{Width: 44, Height: 44}
	selectedOptions := fullOptions
	// The outward-rounded compact device rectangle is 45x45 (2,025 pixels),
	// even though the final page-local output is resampled to 44x44.
	// The complete document canvas remains far larger and must be compacted.
	selectedOptions.MaxPixels = 45 * 45

	selectedPNG, selectedPNGInfo, err := RenderPNGPageSelection(source, selectedOptions, "2")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection(2) with compact explicit sizing: %v", err)
	}
	fullPNG, fullPNGInfo, err := RenderPNGPages(source, fullOptions)
	if err != nil {
		t.Fatalf("RenderPNGPages explicit sizing reference: %v", err)
	}
	if selectedPNGInfo.Pages != 1 || len(selectedPNG) != 1 ||
		fullPNGInfo.Pages != 2 || len(fullPNG) != 2 {
		t.Fatalf("PNG selected/full counts = %d/%d and %d/%d; want 1 and 2",
			len(selectedPNG), selectedPNGInfo.Pages, len(fullPNG), fullPNGInfo.Pages)
	}
	if !bytes.Equal(selectedPNG[0], fullPNG[1]) {
		t.Fatal("compact selected PNG with explicit sizing differs from full-render page 2")
	}

	selectedJPEG, selectedJPEGInfo, err := RenderJPEGPageSelection(source, 100, color.White, selectedOptions, "2")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection(2) with compact explicit sizing: %v", err)
	}
	fullJPEG, fullJPEGInfo, err := RenderJPEGPages(source, 100, color.White, fullOptions)
	if err != nil {
		t.Fatalf("RenderJPEGPages explicit sizing reference: %v", err)
	}
	if selectedJPEGInfo.Pages != 1 || len(selectedJPEG) != 1 ||
		fullJPEGInfo.Pages != 2 || len(fullJPEG) != 2 {
		t.Fatalf("JPEG selected/full counts = %d/%d and %d/%d; want 1 and 2",
			len(selectedJPEG), selectedJPEGInfo.Pages, len(fullJPEG), fullJPEGInfo.Pages)
	}
	if !bytes.Equal(selectedJPEG[0], fullJPEG[1]) {
		t.Fatal("compact selected JPEG with explicit sizing differs from full-render page 2")
	}
}

func TestPageBoundsToDeviceRectRoundsOutwardAtPixelEdges(t *testing.T) {
	grid := document.Box{LLX: -10, LLY: -5, URX: 40, URY: 35}
	tests := []struct {
		name   string
		bounds document.Box
		scaleX float64
		scaleY float64
		want   image.Rectangle
	}{
		{
			name:   "exact pixel edges",
			bounds: document.Box{LLX: -5, LLY: 0, URX: 5, URY: 10},
			scaleX: 2,
			scaleY: 2,
			want:   image.Rect(10, 50, 30, 70),
		},
		{
			name:   "fractional edges expand outward",
			bounds: document.Box{LLX: -4.75, LLY: -0.25, URX: 5.25, URY: 10.25},
			scaleX: 2,
			scaleY: 2,
			want:   image.Rect(10, 49, 31, 71),
		},
		{
			name:   "negative fractional origin",
			bounds: document.Box{LLX: -10.25, LLY: -5.25, URX: -0.25, URY: 4.75},
			scaleX: 1.5,
			scaleY: 1.5,
			want:   image.Rect(-1, 45, 15, 61),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := pageBoundsToDeviceRect(test.bounds, grid, test.scaleX, test.scaleY)
			if err != nil {
				t.Fatalf("pageBoundsToDeviceRect: %v", err)
			}
			if got != test.want {
				t.Fatalf("device bounds = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPageBoundsToDeviceRectRejectsInvalidAndOverflowingGeometry(t *testing.T) {
	validGrid := document.Box{LLX: 0, LLY: 0, URX: 10, URY: 10}
	tests := []struct {
		name   string
		bounds document.Box
		grid   document.Box
		scaleX float64
		scaleY float64
	}{
		{
			name:   "zero width bounds",
			bounds: document.Box{LLX: 1, LLY: 1, URX: 1, URY: 2},
			grid:   validGrid,
			scaleX: 1,
			scaleY: 1,
		},
		{
			name:   "non-finite coordinate",
			bounds: document.Box{LLX: 0, LLY: 0, URX: math.Inf(1), URY: 2},
			grid:   validGrid,
			scaleX: 1,
			scaleY: 1,
		},
		{
			name:   "non-positive scale",
			bounds: document.Box{LLX: 1, LLY: 1, URX: 2, URY: 2},
			grid:   validGrid,
			scaleX: 0,
			scaleY: 1,
		},
		{
			name:   "device coordinate overflows int",
			bounds: document.Box{LLX: -1e308, LLY: 1, URX: 1, URY: 2},
			grid:   validGrid,
			scaleX: 2,
			scaleY: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, err := pageBoundsToDeviceRect(test.bounds, test.grid, test.scaleX, test.scaleY); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("pageBoundsToDeviceRect = %v, %v; want ErrInvalidOptions", got, err)
			}
		})
	}
}

func TestSelectedRasterPagesEnforcesCompactCanvasPixelBudgetAtBoundary(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 110 10
%%EndComments
%%Page: distant 1
%%PageBoundingBox: 0 0 10 10
1 0 0 setrgbcolor newpath 0 0 moveto 10 0 lineto 10 10 lineto 0 10 lineto closepath fill showpage
%%Page: selected 2
%%PageBoundingBox: 100 0 110 10
0 0 1 setrgbcolor newpath 100 0 moveto 110 0 lineto 110 10 lineto 100 10 lineto closepath fill showpage
%%EOF
`)
	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("document.Parse: %v", err)
	}
	documentBounds, ok := metadata.PageBounds()
	if !ok {
		t.Fatal("document has no page bounds")
	}
	selection, err := parsePageSelection("2")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	fullBounds := expandedPageBounds(metadata, documentBounds)
	selectedBounds := expandedPageBoundsForSelection(metadata, documentBounds, selection)
	scaleX, scaleY, err := pageRasterScale(metadata, documentBounds, Options{})
	if err != nil {
		t.Fatalf("pageRasterScale: %v", err)
	}
	deviceBounds, err := pageBoundsToDeviceRect(selectedBounds, fullBounds, scaleX, scaleY)
	if err != nil {
		t.Fatalf("pageBoundsToDeviceRect: %v", err)
	}
	exactPixelBudget := int64(deviceBounds.Dx()) * int64(deviceBounds.Dy())
	if exactPixelBudget <= 1 {
		t.Fatalf("derived compact canvas pixel budget = %d; want > 1", exactPixelBudget)
	}
	fullWidth, err := scaledRasterDimension(fullBounds.Width() * scaleX)
	if err != nil {
		t.Fatalf("full canvas width: %v", err)
	}
	fullHeight, err := scaledRasterDimension(fullBounds.Height() * scaleY)
	if err != nil {
		t.Fatalf("full canvas height: %v", err)
	}
	if int64(fullWidth) <= exactPixelBudget/int64(fullHeight) {
		t.Fatalf("fixture full canvas %dx%d does not exceed compact budget %d",
			fullWidth, fullHeight, exactPixelBudget)
	}

	pages, info, err := RenderPNGPageSelection(source, Options{MaxPixels: exactPixelBudget}, "2")
	if err != nil {
		t.Fatalf("selected page at exact compact pixel budget %d: %v", exactPixelBudget, err)
	}
	if len(pages) != 1 || info.Pages != 1 {
		t.Fatalf("selected page count = %d, info.Pages = %d; want 1", len(pages), info.Pages)
	}
	decodedConfig, err := png.DecodeConfig(bytes.NewReader(pages[0]))
	if err != nil {
		t.Fatalf("decode selected PNG config: %v", err)
	}
	if got := image.Pt(decodedConfig.Width, decodedConfig.Height); got != image.Pt(deviceBounds.Dx(), deviceBounds.Dy()) {
		t.Fatalf("selected raster size = %v, want compact canvas size %v",
			got, deviceBounds.Size())
	}

	decodedPNG, err := png.Decode(bytes.NewReader(pages[0]))
	if err != nil {
		t.Fatalf("decode selected PNG: %v", err)
	}
	pngCenter := color.RGBAModel.Convert(decodedPNG.At(decodedConfig.Width/2, decodedConfig.Height/2)).(color.RGBA)
	if pngCenter != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("selected PNG center pixel = %+v; want opaque blue", pngCenter)
	}

	if _, _, err := RenderPNGPageSelection(source, Options{MaxPixels: exactPixelBudget - 1}, "2"); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Fatalf("selected page below compact pixel budget error = %v; want raster.ErrImageTooLarge", err)
	}

	jpegPages, jpegInfo, err := RenderJPEGPageSelection(source, 100, color.White, Options{MaxPixels: exactPixelBudget}, "2")
	if err != nil {
		t.Fatalf("selected JPEG page at exact compact pixel budget %d: %v", exactPixelBudget, err)
	}
	if len(jpegPages) != 1 || jpegInfo.Pages != 1 {
		t.Fatalf("selected JPEG page count = %d, info.Pages = %d; want 1", len(jpegPages), jpegInfo.Pages)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegPages[0]))
	if err != nil {
		t.Fatalf("decode selected JPEG: %v", err)
	}
	if got := decodedJPEG.Bounds().Size(); got != deviceBounds.Size() {
		t.Fatalf("selected JPEG size = %v, want compact canvas size %v", got, deviceBounds.Size())
	}

	jpegCenter := color.RGBAModel.Convert(decodedJPEG.At(deviceBounds.Dx()/2, deviceBounds.Dy()/2)).(color.RGBA)
	if jpegCenter.R > 10 || jpegCenter.G > 10 || jpegCenter.B < 245 {
		t.Fatalf("selected JPEG center pixel = %+v; want blue within JPEG tolerance", jpegCenter)
	}
	if _, _, err := RenderJPEGPageSelection(source, 100, color.White, Options{MaxPixels: exactPixelBudget - 1}, "2"); !errors.Is(err, raster.ErrImageTooLarge) {
		t.Fatalf("selected JPEG page below compact pixel budget error = %v; want raster.ErrImageTooLarge", err)
	}
}

// FuzzValidatePDFCrossReferenceRejectsMalformedDataWithoutPanic exercises the
// cross-reference validator with arbitrary serialized bytes and offsets. The
// valid seed ensures mutations start from a structurally correct classic xref
// table; additional seeds cover invalid boundaries and negative offsets.
func FuzzValidatePDFCrossReferenceRejectsMalformedDataWithoutPanic(f *testing.F) {
	offsets := []int{0, 9, 29, 49}
	var valid bytes.Buffer
	fmt.Fprintf(&valid, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for number := 1; number < len(offsets); number++ {
		fmt.Fprintf(&valid, "%010d 00000 n \n", offsets[number])
	}
	xrefOffset := 128
	fmt.Fprintf(&valid, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xrefOffset)
	validOutput := append(make([]byte, xrefOffset), valid.Bytes()...)
	f.Add(validOutput, uint16(xrefOffset), int32(9), int32(29), int32(49))
	f.Add([]byte("xref\n0 4\n"), uint16(0), int32(-1), int32(1), int32(2))
	f.Add([]byte("startxref\n65535\n%%EOF"), ^uint16(0), int32(0), int32(0), int32(0))

	f.Fuzz(func(t *testing.T, output []byte, xrefOffset uint16, first, second, third int32) {
		candidateOffsets := []int{0, int(first), int(second), int(third)}
		_ = validatePDFCrossReference(output, candidateOffsets, int(xrefOffset))
	})
}

// FuzzValidatePDFResourceObjectTypesRejectsMalformedDataWithoutPanic feeds
// arbitrary PDF object tables and resource metadata to the structural
// validator. A generated valid vector PDF is the primary seed so mutations
// exercise parsing beyond the initial argument checks.
func FuzzValidatePDFResourceObjectTypesRejectsMalformedDataWithoutPanic(f *testing.F) {
	validPDF, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		f.Fatalf("build valid PDF fuzz seed: %v", err)
	}
	xrefOffset := bytes.LastIndex(validPDF, []byte("xref\n0 "))
	if xrefOffset < 0 {
		f.Fatal("valid PDF fuzz seed has no classic xref table")
	}
	offsets := make([]int, 5)
	for number := 1; number < len(offsets); number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(validPDF[:xrefOffset], header)
		if offsets[number] < 0 {
			f.Fatalf("valid PDF fuzz seed is missing object %d", number)
		}
	}
	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
	f.Add(validPDF, uint16(xrefOffset), int32(offsets[1]), int32(offsets[2]), int32(offsets[3]), int32(offsets[4]))
	f.Add([]byte("1 0 obj\n<< /Type /Catalog >>\nendobj\n"), uint16(0), int32(-1), int32(0), int32(0), int32(0))
	f.Add([]byte("%PDF-1.7\n"), ^uint16(0), int32(1), int32(2), int32(3), int32(4))

	f.Fuzz(func(t *testing.T, output []byte, xref uint16, first, second, third, fourth int32) {
		candidateOffsets := []int{0, int(first), int(second), int(third), int(fourth)}
		_ = validatePDFResourceObjectTypes(output, candidateOffsets, resources, int(xref))
	})
}

func TestDecodePDFFlateSamplesRequiresExactBoundedPayload(t *testing.T) {
	compress := func(t *testing.T, payload []byte) []byte {
		t.Helper()
		var encoded bytes.Buffer
		writer := zlib.NewWriter(&encoded)
		if _, err := writer.Write(payload); err != nil {
			t.Fatalf("compress fixture: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("finish compressed fixture: %v", err)
		}
		return encoded.Bytes()
	}

	payload := []byte{0x10, 0x20, 0x30, 0x40}
	valid := compress(t, payload)
	tests := []struct {
		name           string
		compressed     []byte
		expectedLength int
		wantErr        bool
	}{
		{name: "exact payload", compressed: valid, expectedLength: len(payload)},
		{name: "decoded payload shorter than declared", compressed: valid, expectedLength: len(payload) + 1, wantErr: true},
		{name: "decoded payload longer than declared", compressed: valid, expectedLength: len(payload) - 1, wantErr: true},
		{name: "trailing compressed bytes", compressed: append(append([]byte(nil), valid...), 0x00), expectedLength: len(payload), wantErr: true},
		{name: "invalid zlib data", compressed: []byte("not a zlib stream"), expectedLength: len(payload), wantErr: true},
		{name: "negative expected length", compressed: valid, expectedLength: -1, wantErr: true},
		{name: "empty payload", compressed: compress(t, nil), expectedLength: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decoded, err := decodePDFFlateSamples(test.compressed, test.expectedLength)
			if test.wantErr {
				if err == nil {
					t.Fatalf("decodePDFFlateSamples() unexpectedly succeeded with %d decoded bytes", len(decoded))
				}
				return
			}
			if err != nil {
				t.Fatalf("decodePDFFlateSamples() error = %v", err)
			}
			if !bytes.Equal(decoded, payloadForDecodeFixture(test.name, payload)) {
				t.Fatalf("decoded payload = %v; want fixture for %q", decoded, test.name)
			}
		})
	}
}

func payloadForDecodeFixture(name string, payload []byte) []byte {
	if name == "empty payload" {
		return nil
	}
	return payload
}

func TestValidatePDFImageResourcesRejectsInvalidSampleLayouts(t *testing.T) {
	validRGB := pdfImageResource{
		Name: "ImRGB", Width: 2, Height: 1,
		ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{1, 2, 3, 4, 5, 6},
		Alpha: []byte{0xff, 0x80},
	}
	validGray := pdfImageResource{
		Name: "ImGray", Width: 2, Height: 1,
		ColorSpace: graphics.ImageColorSpaceGray,
		Gray: []byte{0x20, 0x40},
		Alpha: []byte{0xff, 0x80},
	}
	tests := []struct {
		name   string
		images []pdfImageResource
		wantErr bool
	}{
		{name: "valid RGB with alpha", images: []pdfImageResource{validRGB}},
		{name: "valid gray with alpha", images: []pdfImageResource{validGray}},
		{name: "short RGB samples", images: []pdfImageResource{{Name: "Im1", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3}}}, wantErr: true},
		{name: "gray resource with RGB samples", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceGray, Gray: []byte{1}, RGB: []byte{1, 2, 3}}}, wantErr: true},
		{name: "short alpha samples", images: []pdfImageResource{{Name: "Im1", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3, 4, 5, 6}, Alpha: []byte{0xff}}}, wantErr: true},
		{name: "zero width", images: []pdfImageResource{{Name: "Im1", Width: 0, Height: 1, ColorSpace: graphics.ImageColorSpaceGray, Gray: []byte{1}}}, wantErr: true},
		{name: "sample count overflow", images: []pdfImageResource{{Name: "Im1", Width: int(^uint(0) >> 1), Height: 2, ColorSpace: graphics.ImageColorSpaceGray}}, wantErr: true},
		{name: "duplicate resource names", images: []pdfImageResource{validRGB, validRGB}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFImageResources(test.images)
			if test.wantErr && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("validatePDFImageResources() error = %v; want ErrInvalidOptions", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validatePDFImageResources() error = %v", err)
			}
		})
	}
}

func TestPDFImageSampleSharingKeepsDistinctAlphaPlanesSeparate(t *testing.T) {
	rgb := []byte{20, 40, 60}
	first := pdfVectorPage{images: []pdfImageResource{{
		Name: "Im1", Width: 1, Height: 1, RGB: append([]byte(nil), rgb...),
		Alpha: []byte{64}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Name: "Im2", Width: 1, Height: 1, RGB: append([]byte(nil), rgb...),
		Alpha: []byte{192}, ColorSpace: graphics.ImageColorSpaceRGB,
	}}}

	set := newPDFPageImageSampleSet()
	set.sharePage(&first)
	set.sharePage(&second)
	if &first.images[0].RGB[0] != &second.images[0].RGB[0] {
		t.Fatal("identical RGB planes were not shared independently of their alpha masks")
	}
	if &first.images[0].Alpha[0] == &second.images[0].Alpha[0] {
		t.Fatal("images with different alpha planes unexpectedly shared alpha samples")
	}
	if first.images[0].Alpha[0] != 64 || second.images[0].Alpha[0] != 192 {
		t.Fatalf("alpha samples changed during sharing: %d and %d", first.images[0].Alpha[0], second.images[0].Alpha[0])
	}
	if samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes) != 3 {
		t.Fatalf("distinct sample plane count = %d; want 3", samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes))
	}
}

func TestBuildVectorPagesPDFKeepsIdenticalRGBWithDifferentAlphaDistinct(t *testing.T) {
	rgb := []byte{20, 40, 60}
	pages := []pdfVectorPage{
		{
			content: []byte("/Im1 Do\n"),
			images: []pdfImageResource{{
				Name: "Im1", Width: 1, Height: 1, RGB: append([]byte(nil), rgb...),
				Alpha: []byte{64}, ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			content: []byte("/Im2 Do\n"),
			images: []pdfImageResource{{
				Name: "Im2", Width: 1, Height: 1, RGB: append([]byte(nil), rgb...),
				Alpha: []byte{192}, ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}
	if got := strings.Count(string(pdf), "/Subtype /Image"); got != 4 {
		t.Fatalf("image and soft-mask objects = %d; want two RGB images and two independent soft masks", got)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("decoded RGB streams = %d; want 2", len(rgbStreams))
	}
	for index, samples := range rgbStreams {
		if !bytes.Equal(samples, rgb) {
			t.Fatalf("RGB stream %d = %v; want %v", index, samples, rgb)
		}
	}
	alphaStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(alphaStreams) != 2 {
		t.Fatalf("decoded soft-mask streams = %d; want 2", len(alphaStreams))
	}
	if !bytes.Equal(alphaStreams[0], []byte{64}) || !bytes.Equal(alphaStreams[1], []byte{192}) {
		t.Fatalf("soft-mask streams = %v; want [[64] [192]]", alphaStreams)
	}
}

func TestPDFImageSampleSharingCanonicalizesGrayAndAlphaPlanesIndependently(t *testing.T) {
	first := pdfVectorPage{images: []pdfImageResource{{
		Name: "GrayA", Width: 1, Height: 1, Gray: []byte{31}, Alpha: []byte{200},
		ColorSpace: graphics.ImageColorSpaceGray,
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Name: "GrayB", Width: 1, Height: 1, Gray: []byte{47}, Alpha: []byte{200},
		ColorSpace: graphics.ImageColorSpaceGray,
	}}}

	set := newPDFPageImageSampleSet()
	set.sharePage(&first)
	set.sharePage(&second)
	if &first.images[0].Gray[0] == &second.images[0].Gray[0] {
		t.Fatal("different Gray planes unexpectedly share a buffer")
	}
	if &first.images[0].Alpha[0] != &second.images[0].Alpha[0] {
		t.Fatal("identical alpha planes were not shared across distinct Gray images")
	}
	if first.images[0].Gray[0] != 31 || second.images[0].Gray[0] != 47 {
		t.Fatalf("Gray samples changed during sharing: %d and %d", first.images[0].Gray[0], second.images[0].Gray[0])
	}
	if first.images[0].Alpha[0] != 200 || second.images[0].Alpha[0] != 200 {
		t.Fatal("shared alpha samples changed")
	}
	if samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes) != 3 {
		t.Fatalf("distinct sample plane count = %d; want 3", samplePlaneReferenceCount(set.rgbPlanes)+samplePlaneReferenceCount(set.grayPlanes)+samplePlaneReferenceCount(set.alphaPlanes))
	}
}

func TestPDFImageSampleSharingKeepsDimensionsInPlaneIdentity(t *testing.T) {
	first := pdfVectorPage{images: []pdfImageResource{{
		Name: "Small", Width: 1, Height: 2, Gray: []byte{17, 34},
		ColorSpace: graphics.ImageColorSpaceGray,
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Name: "Wide", Width: 2, Height: 1, Gray: []byte{17, 34},
		ColorSpace: graphics.ImageColorSpaceGray,
	}}}

	set := newPDFPageImageSampleSet()
	set.sharePage(&first)
	set.sharePage(&second)
	if &first.images[0].Gray[0] == &second.images[0].Gray[0] {
		t.Fatal("identical bytes with different dimensions unexpectedly share a sample buffer")
	}
	if first.images[0].Width != 1 || first.images[0].Height != 2 ||
		second.images[0].Width != 2 || second.images[0].Height != 1 {
		t.Fatalf("image dimensions changed during sharing: first=%dx%d second=%dx%d",
			first.images[0].Width, first.images[0].Height,
			second.images[0].Width, second.images[0].Height)
	}
	if !bytes.Equal(first.images[0].Gray, []byte{17, 34}) ||
		!bytes.Equal(second.images[0].Gray, []byte{17, 34}) {
		t.Fatal("sample bytes changed during dimension-aware sharing")
	}
	if got := samplePlaneReferenceCount(set.grayPlanes); got != 2 {
		t.Fatalf("canonical Gray plane count = %d; want 2", got)
	}
}

func BenchmarkSharePDFPageImageSamplesDistinctAlpha(b *testing.B) {
	for _, pageCount := range []int{4, 64, 256} {
		b.Run(fmt.Sprintf("pages-%d/shared-rgb-distinct-alpha", pageCount), func(b *testing.B) {
			const width, height = 256, 128
			rgb := make([]byte, width*height*3)
			for i := range rgb {
				rgb[i] = byte((i*31 + 7) % 256)
			}
			pages := make([]pdfVectorPage, pageCount)
			originalRGB := make([][]byte, pageCount)
			originalAlpha := make([][]byte, pageCount)
			for pageIndex := range pages {
				originalRGB[pageIndex] = append([]byte(nil), rgb...)
				alpha := make([]byte, width*height)
				for i := range alpha {
					alpha[i] = byte((i*13 + pageIndex*29) % 256)
				}
				originalAlpha[pageIndex] = alpha
				pages[pageIndex].images = []pdfImageResource{{
					Name: fmt.Sprintf("Im%d", pageIndex+1), Width: width, Height: height,
					RGB: originalRGB[pageIndex], Alpha: alpha, ColorSpace: graphics.ImageColorSpaceRGB,
				}}
			}
			b.ReportAllocs()
			b.SetBytes(int64(pageCount * (len(rgb) + width*height)))
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				for pageIndex := range pages {
					pages[pageIndex].images[0].RGB = originalRGB[pageIndex]
					pages[pageIndex].images[0].Alpha = originalAlpha[pageIndex]
				}
				sharePDFPageImageSamples(pages)
			}
		})
	}
}

// TestRenderEPSAffineDashedStrokeClipAcrossBackends combines an EPS affine CTM,
// a transformed rectangular clip, and a dashed corner stroke. It checks the
// same document through the raster, SVG, and PDF backends so that clipping
// cannot silently discard or rewrite the vector dash geometry.
func TestRenderEPSAffineClosedDashSeamClipAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 48 40
[1 0.25 0.5 1 2 0] concat
2 setlinewidth
1 setlinecap
0 setlinejoin
[3 2] 0 setdash
newpath 4 4 moveto 12 4 lineto 12 12 lineto 4 12 lineto closepath stroke
%%EOF
`)
	clippedSource := []byte(strings.Replace(string(source),
		"2 setlinewidth\n",
		"2 setlinewidth\n5 3 5 5 rectclip\n",
		1))
	unclipped, _, err := Render(source, Options{})
	if err != nil {
		t.Fatalf("Render unclipped affine closed dashed EPS stroke: %v", err)
	}
	clipped, _, err := Render(clippedSource, Options{})
	if err != nil {
		t.Fatalf("Render clipped affine closed dashed EPS stroke: %v", err)
	}
	fullPixels, clippedPixels := unclipped.RGBA(), clipped.RGBA()
	fullCount, clippedCount := 0, 0
	for y := clippedPixels.Bounds().Min.Y; y < clippedPixels.Bounds().Max.Y; y++ {
		for x := clippedPixels.Bounds().Min.X; x < clippedPixels.Bounds().Max.X; x++ {
			full := fullPixels.RGBAAt(x, y).A != 0
			got := clippedPixels.RGBAAt(x, y).A != 0
			if full { fullCount++ }
			if got {
				clippedCount++
				if !full {
					t.Fatalf("clipped closed dash seam introduced pixel outside unclipped stroke at (%d,%d)", x, y)
				}
			}
		}
	}
	if clippedCount == 0 || clippedCount >= fullCount {
		t.Fatalf("affine seam clip retained %d pixels; want nonempty strict subset of %d", clippedCount, fullCount)
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(clippedSource, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG clipped affine closed dashed EPS stroke: %v", err)
	}
	svgSource := svg.String()
	if err := xml.Unmarshal([]byte(svgSource), new(struct{})); err != nil {
		t.Fatalf("clipped affine closed-seam SVG is not well-formed XML: %v; SVG: %s", err, svgSource)
	}
	for _, fragment := range []string{"<clipPath", `clip-path="url(#`,
		`stroke-linecap="round"`, `stroke-linejoin="miter"`,
		"matrix(1.000000000 -0.250000000 0.500000000 -1.000000000 2.000000000 40.000000000)"} {
		if !strings.Contains(svgSource, fragment) {
			t.Errorf("SVG omitted closed-seam affine clip fragment %q: %s", fragment, svgSource)
		}
	}
	decoder := xml.NewDecoder(strings.NewReader(svgSource))
	strokeSubpaths, strokePathClipped := 0, false
	for {
		token, decodeErr := decoder.Token()
		if decodeErr == io.EOF {
			break
		}
		if decodeErr != nil {
			t.Fatalf("decode clipped affine closed-seam SVG: %v", decodeErr)
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "path" {
			continue
		}
		attributes := make(map[string]string, len(start.Attr))
		for _, attribute := range start.Attr {
			attributes[attribute.Name.Local] = attribute.Value
		}
		if attributes["fill"] != "none" || attributes["stroke"] == "" {
			continue
		}
		strokeSubpaths = strings.Count(attributes["d"], "M ")
		strokePathClipped = attributes["clip-path"] != ""
	}
	if strokeSubpaths < 2 || !strokePathClipped {
		t.Errorf("SVG stroke path has %d explicit dash subpaths and clipped=%t; want multiple explicit dash runs attached to the clip: %s", strokeSubpaths, strokePathClipped, svgSource)
	}
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Errorf("SVG delegated clipped affine closed dash to native dash styling: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(clippedSource, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF clipped affine closed dashed EPS stroke: %v", err)
	}
	operators, err := pdfContentOperators(pdf.String())
	if err != nil {
		t.Fatalf("read PDF clipped affine closed-seam operators: %v", err)
	}
	clipIndex, strokeIndex := -1, -1
	for index, operator := range operators {
		if index+1 < len(operators) && operator == "W" && operators[index+1] == "n" && clipIndex < 0 {
			clipIndex = index
		}
		if operator == "S" && strokeIndex < 0 {
			strokeIndex = index
		}
	}
	strokeMoveCount := 0
	if clipIndex >= 0 && strokeIndex > clipIndex {
		for _, operator := range operators[clipIndex+2 : strokeIndex] {
			if operator == "m" {
				strokeMoveCount++
			}
		}
	}
	if !containsOperatorSequence(operators, "W", "n") ||
		!containsOperatorSequence(operators, "1.000000", "-0.250000", "0.500000", "-1.000000", "2.000000", "40.000000", "cm") {
		t.Errorf("PDF omitted affine clip or EPS transform around closed dash seam: %v", operators)
	}
	if clipIndex < 0 || strokeIndex <= clipIndex {
		t.Errorf("PDF did not apply its clip before stroking the dashed contour: clip operator index %d, stroke index %d; operators: %v", clipIndex, strokeIndex, operators)
	}
	if strokeMoveCount < 2 {
		t.Errorf("PDF stroke path contains only %d explicit dash subpaths after clipping; want multiple dash runs: %v", strokeMoveCount, operators)
	}
	if strings.Contains(pdf.String(), "[3.000000 2.000000] 0.000000 d") {
		t.Errorf("PDF delegated clipped affine closed dash to native dash styling: %s", pdf.String())
	}
}

func TestRenderEPSAffineDashedStrokeClipAcrossBackends(t *testing.T) {
	makeSource := func(withClip bool) []byte {
		clip := ""
		if withClip {
			clip = "2 2 6 14 rectclip\n" + "5 5 4 8 rectclip\n"
		}
		return []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
			"%%BoundingBox: 0 0 24 20\n" +
			"[1 0.25 0.5 1 1 0] concat\n" +
			clip +
			"2 setlinewidth\n" +
			"1 setlinecap\n" +
			"1 setlinejoin\n" +
			"[15 4] 0 setdash\n" +
			"newpath 2 8 moveto 10 8 lineto 10 0 lineto stroke\n" +
			"%%EOF\n")
	}

	clippedSource := makeSource(true)
	unclippedSource := makeSource(false)
	countPainted := func(pixels *image.RGBA) int {
		count := 0
		for y := pixels.Bounds().Min.Y; y < pixels.Bounds().Max.Y; y++ {
			for x := pixels.Bounds().Min.X; x < pixels.Bounds().Max.X; x++ {
				if pixels.RGBAAt(x, y).A != 0 {
					count++
				}
			}
		}
		return count
	}

	clippedRaster, _, err := Render(clippedSource, Options{})
	if err != nil {
		t.Fatalf("Render clipped affine dashed EPS stroke: %v", err)
	}
	unclippedRaster, _, err := Render(unclippedSource, Options{})
	if err != nil {
		t.Fatalf("Render unclipped affine dashed EPS stroke: %v", err)
	}
	clippedImage := clippedRaster.RGBA()
	unclippedImage := unclippedRaster.RGBA()
	clippedPixels := countPainted(clippedImage)
	unclippedPixels := countPainted(unclippedImage)
	if clippedPixels == 0 || clippedPixels >= unclippedPixels {
		t.Fatalf("affine clip painted %d pixels; want a nonempty strict subset of the unclipped stroke (%d)", clippedPixels, unclippedPixels)
	}
	for y := clippedImage.Bounds().Min.Y; y < clippedImage.Bounds().Max.Y; y++ {
		for x := clippedImage.Bounds().Min.X; x < clippedImage.Bounds().Max.X; x++ {
			if clippedImage.RGBAAt(x, y).A != 0 && unclippedImage.RGBAAt(x, y).A == 0 {
				t.Fatalf("clipped affine stroke introduced a pixel absent from unclipped output at (%d,%d)", x, y)
			}
		}
	}

	var svg bytes.Buffer
	if _, err := RenderSVG(clippedSource, &svg, Options{}); err != nil {
		t.Fatalf("RenderSVG clipped affine dashed EPS stroke: %v", err)
	}
	svgSource := svg.String()
	for _, fragment := range []string{
		"<clipPath",
		`clip-path="url(#`,
		"matrix(1.000000000 -0.250000000 0.500000000 -1.000000000 1.000000000 20.000000000)",
		`d="M 2.000000000 8.000000000 L 10.000000000 8.000000000 L 10.000000000 1.000000000"`,
		`stroke-linecap="round"`,
		`stroke-linejoin="round"`,
	} {
		if !strings.Contains(svgSource, fragment) {
			t.Errorf("SVG omitted affine clip/stroke fragment %q: %s", fragment, svgSource)
		}
	}
	if got := strings.Count(svgSource, "<clipPath"); got != 2 {
		t.Errorf("SVG emitted %d clip paths; want two intersecting clip levels: %s", got, svgSource)
	}
	if got := strings.Count(svgSource, `clip-path="url(#`); got < 1 {
		t.Errorf("SVG did not chain the second clip to the first: %s", svgSource)
	}
	if strings.Contains(svgSource, "stroke-dasharray=") {
		t.Fatalf("SVG delegated the clipped affine dash to native dash styling: %s", svgSource)
	}

	var pdf bytes.Buffer
	if _, err := RenderPDF(clippedSource, &pdf, Options{}); err != nil {
		t.Fatalf("RenderPDF clipped affine dashed EPS stroke: %v", err)
	}
	pdfSource := pdf.String()
	operators, err := pdfContentOperators(pdfSource)
	if err != nil {
		t.Fatalf("read PDF clipped affine dashed EPS operators: %v", err)
	}
	if !containsOperatorSequence(operators, "W", "n") {
		t.Errorf("PDF omitted the active transformed clip: %v", operators)
	}
	clipOperations := 0
	for index := 0; index+1 < len(operators); index++ {
		if operators[index] == "W" && operators[index+1] == "n" {
			clipOperations++
		}
	}
	if clipOperations != 2 {
		t.Errorf("PDF emitted %d nonzero clip operations; want two intersecting clip levels: %v", clipOperations, operators)
	}
	if !containsOperatorSequence(operators, "1.000000", "-0.250000", "0.500000", "-1.000000", "1.000000", "20.000000", "cm") {
		t.Errorf("PDF omitted the EPS affine transform: %v", operators)
	}
	if !containsOperatorSequence(operators,
		"2.000000", "8.000000", "m",
		"10.000000", "8.000000", "l",
		"10.000000", "1.000000", "l",
		"S") {
		t.Errorf("PDF did not preserve the exact 15-unit dash endpoint under clipping: %v", operators)
	}
	if strings.Contains(pdfSource, "[15.000000 4.000000] 0.000000 d") {
		t.Fatalf("PDF delegated the clipped affine dash to native dash styling: %s", pdfSource)
	}
}

func TestWriteSVGPNGDataURIStreamsTransparentImage(t *testing.T) {
	pixels := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	pixels.SetNRGBA(0, 0, color.NRGBA{R: 240, G: 30, B: 60, A: 255})
	pixels.SetNRGBA(1, 0, color.NRGBA{R: 20, G: 180, B: 90, A: 96})

	var output strings.Builder
	if err := writeSVGPNGDataURI(&output, pixels); err != nil {
		t.Fatalf("writeSVGPNGDataURI() error = %v", err)
	}
	const prefix = `href="data:image/png;base64,`
	value := output.String()
	if !strings.HasPrefix(value, prefix) || !strings.HasSuffix(value, `"`) {
		t.Fatalf("invalid SVG PNG data URI framing: %q", value)
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(value, prefix), `"`)
	encoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("decode base64 PNG payload: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	if decoded.Bounds().Dx() != 2 || decoded.Bounds().Dy() != 1 {
		t.Fatalf("decoded PNG bounds = %v; want 2x1", decoded.Bounds())
	}
	for x := 0; x < 2; x++ {
		got := color.NRGBAModel.Convert(decoded.At(x, 0)).(color.NRGBA)
		want := pixels.NRGBAAt(x, 0)
		if got != want {
			t.Errorf("decoded pixel %d = %#v; want %#v", x, got, want)
		}
	}
}

var svgPathDataBenchmarkSink string

func TestSVGPathDataPreservesCommandsAndFormatting(t *testing.T) {
	path := []graphics.Subpath{
		{
			Points: []graphics.Point{{X: 1, Y: 2}, {X: 3, Y: 4}},
			Segments: []graphics.PathSegment{
				{Command: graphics.PathSegmentLine, End: graphics.Point{X: 3, Y: 4}},
				{Command: graphics.PathSegmentCubic, Control1: graphics.Point{X: 5, Y: 6}, Control2: graphics.Point{X: 7, Y: 8}, End: graphics.Point{X: 9, Y: 10}},
			},
			Closed: true,
		},
		{Points: []graphics.Point{{X: -1.25, Y: 0.5}}},
	}
	got, err := svgPathData(path)
	if err != nil { t.Fatalf("svgPathData() error = %v", err) }
	want := "M 1.000000000 2.000000000 L 3.000000000 4.000000000 C 5.000000000 6.000000000 7.000000000 8.000000000 9.000000000 10.000000000 Z M -1.250000000 0.500000000"
	if got != want { t.Fatalf("svgPathData() = %q, want %q", got, want) }
}

func TestSVGPathDataPreservesSubMicroUnitCoordinates(t *testing.T) {
	path := []graphics.Subpath{{
		Points: []graphics.Point{{X: 0.000000123, Y: -0.000000234}},
		Segments: []graphics.PathSegment{{
			Command: graphics.PathSegmentCubic,
			Control1: graphics.Point{X: 1.234567891, Y: 2.345678912},
			Control2: graphics.Point{X: -3.456789123, Y: -4.567891234},
			End: graphics.Point{X: 5.678912345, Y: -6.789123456},
		}},
	}}
	got, err := svgPathData(path)
	if err != nil {
		t.Fatalf("svgPathData() error = %v", err)
	}
	want := "M 0.000000123 -0.000000234 C 1.234567891 2.345678912 -3.456789123 -4.567891234 5.678912345 -6.789123456"
	if got != want {
		t.Fatalf("svgPathData() = %q, want %q", got, want)
	}
}

func TestSVGPathDataRejectsNonFiniteCoordinates(t *testing.T) {
	_, err := svgPathData([]graphics.Subpath{{Points: []graphics.Point{{X: math.NaN(), Y: 1}}}})
	if !errors.Is(err, ErrInvalidOptions) { t.Fatalf("svgPathData() error = %v, want ErrInvalidOptions", err) }
}

func benchmarkSVGPathFixture() []graphics.Subpath {
	path := make([]graphics.Subpath, 128)
	for i := range path {
		path[i] = graphics.Subpath{Points: []graphics.Point{{X: float64(i), Y: 1}, {X: float64(i)+0.5, Y: 2}, {X: float64(i)+1, Y: 3}, {X: float64(i)+1.5, Y: 4}}, Closed: i%2 == 0}
	}
	return path
}

func svgPathDataFmtReference(subpaths []graphics.Subpath) (string, error) {
	var path strings.Builder
	for _, subpath := range subpaths {
		if len(subpath.Points) == 0 { continue }
		if !finite(subpath.Points[0].X, subpath.Points[0].Y) { return "", ErrInvalidOptions }
		if path.Len() > 0 { path.WriteByte(' ') }
		fmt.Fprintf(&path, "M %.9f %.9f", subpath.Points[0].X, subpath.Points[0].Y)
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				switch segment.Command {
				case graphics.PathSegmentLine:
					if !finite(segment.End.X, segment.End.Y) { return "", ErrInvalidOptions }
					fmt.Fprintf(&path, " L %.9f %.9f", segment.End.X, segment.End.Y)
				case graphics.PathSegmentCubic:
					if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) { return "", ErrInvalidOptions }
					fmt.Fprintf(&path, " C %.9f %.9f %.9f %.9f %.9f %.9f", segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y)
				default: return "", ErrInvalidOptions
				}
			}
		} else {
			for _, point := range subpath.Points[1:] {
				if !finite(point.X, point.Y) { return "", ErrInvalidOptions }
				fmt.Fprintf(&path, " L %.9f %.9f", point.X, point.Y)
			}
		}
		if subpath.Closed { path.WriteString(" Z") }
	}
	return path.String(), nil
}

func BenchmarkSVGPathData(b *testing.B) {
	path := benchmarkSVGPathFixture()
	for _, benchmark := range []struct {
		name string
		encode func([]graphics.Subpath) (string, error)
	}{
		{name: "append", encode: svgPathData},
		{name: "fmt_reference", encode: svgPathDataFmtReference},
	} {
		b.Run(benchmark.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				value, err := benchmark.encode(path)
				if err != nil { b.Fatal(err) }
				svgPathDataBenchmarkSink = value
			}
		})
	}
}

func TestSVGPathDataCubicHeavyMatchesReference(t *testing.T) {
	path := benchmarkSVGCurvePathFixture()
	got, err := svgPathData(path)
	if err != nil {
		t.Fatalf("svgPathData() error = %v", err)
	}
	want, err := svgPathDataFmtReference(path)
	if err != nil {
		t.Fatalf("svgPathDataFmtReference() error = %v", err)
	}
	if got != want {
		t.Fatalf("cubic-heavy SVG path differs from reference serializer")
	}
}

func BenchmarkSVGPathDataCubicHeavy(b *testing.B) {
	path := benchmarkSVGCurvePathFixture()
	for _, benchmark := range []struct {
		name string
		encode func([]graphics.Subpath) (string, error)
	}{
		{name: "append", encode: svgPathData},
		{name: "fmt_reference", encode: svgPathDataFmtReference},
	} {
		b.Run(benchmark.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				value, err := benchmark.encode(path)
				if err != nil {
					b.Fatal(err)
				}
				svgPathDataBenchmarkSink = value
			}
		})
	}
}

func benchmarkSVGCurvePathFixture() []graphics.Subpath {
	path := make([]graphics.Subpath, 128)
	for i := range path {
		start := float64(i)
		segments := make([]graphics.PathSegment, 8)
		for j := range segments {
			x := start + float64(j)*3
			segments[j] = graphics.PathSegment{
				Command: graphics.PathSegmentCubic,
				Control1: graphics.Point{X: x + 0.5, Y: 1.25},
				Control2: graphics.Point{X: x + 1.5, Y: 2.75},
				End: graphics.Point{X: x + 2.5, Y: 3.5},
			}
		}
		path[i] = graphics.Subpath{
			Points: []graphics.Point{{X: start, Y: 0}},
			Segments: segments,
			Closed: i%2 == 0,
		}
	}
	return path
}

func TestWriteSVGDocumentPreservesWriterErrorOverLaterValidationError(t *testing.T) {
	writerErr := errors.New("header write failed")
	events := []paintEvent{{text: &graphics.TextOperation{}}}
	err := writeSVGDocumentWithViewport(failingSVGWriter{err: writerErr}, events, 10, 10, "", 10)
	if !errors.Is(err, writerErr) {
		t.Fatalf("writeSVGDocumentWithViewport() error = %v; want original writer error %v", err, writerErr)
	}
}

func TestRenderSVGStreamsAndPropagatesWriterErrors(t *testing.T) {
	data := []byte("%!PS-Adobe-3.0\n%%BoundingBox: 0 0 10 10\nnewpath 1 1 moveto 9 9 lineto stroke\nshowpage\n")
	var got bytes.Buffer
	if _, err := RenderSVG(data, &got, Options{}); err != nil { t.Fatalf("RenderSVG() error = %v", err) }
	if !strings.Contains(got.String(), "<svg ") || !strings.Contains(got.String(), "</svg>") { t.Fatalf("incomplete SVG: %q", got.String()) }
	writerErr := errors.New("writer failed")
	if _, err := RenderSVG(data, failingSVGWriter{err: writerErr}, Options{}); !errors.Is(err, writerErr) {
		t.Fatalf("RenderSVG() writer error = %v; want %v", err, writerErr)
	}
	if _, err := RenderSVG(data, shortSVGWriter{}, Options{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("RenderSVG() short-write error = %v; want %v", err, io.ErrShortWrite)
	}
	var partial bytes.Buffer
	if _, err := RenderSVG(data, partialSVGWriter{target: &partial}, Options{}); err != nil {
		t.Fatalf("RenderSVG() partial-write error = %v", err)
	}
	if !strings.Contains(partial.String(), "</svg>") { t.Fatal("partial writer did not receive complete SVG") }
	stringWriter := &observedSVGStringWriter{}
	if _, err := RenderSVG(data, stringWriter, Options{}); err != nil {
		t.Fatalf("RenderSVG() string-writer error = %v", err)
	}
	if stringWriter.stringWrites == 0 || !strings.Contains(stringWriter.target.String(), "</svg>") {
		t.Fatalf("RenderSVG() did not use io.StringWriter or produce a complete document: writes=%d", stringWriter.stringWrites)
	}
}
type failingSVGWriter struct { err error }
func (w failingSVGWriter) Write([]byte) (int, error) { return 0, w.err }
type shortSVGWriter struct{}
func (shortSVGWriter) Write(data []byte) (int, error) { return len(data)-1, nil }
type observedSVGStringWriter struct {
	target bytes.Buffer
	stringWrites int
}
func (w *observedSVGStringWriter) Write(data []byte) (int, error) { return w.target.Write(data) }
func (w *observedSVGStringWriter) WriteString(value string) (int, error) {
	w.stringWrites++
	return w.target.WriteString(value)
}
type partialSVGWriter struct { target *bytes.Buffer }
func (w partialSVGWriter) Write(data []byte) (int, error) {
	if len(data) > 7 { data = data[:7] }
	return w.target.Write(data)
}

func TestSVGOutputWriterRejectsInvalidWriteCounts(t *testing.T) {
	for _, count := range []int{-1, 2} {
		t.Run(fmt.Sprintf("Write/count_%d", count), func(t *testing.T) {
			underlying := &invalidCountSVGWriter{count: count}
			writer := &svgOutputWriter{writer: underlying}
			if n, err := writer.Write([]byte("x")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("Write() = (%d, %v); want (0, %v)", n, err, io.ErrShortWrite)
			}
			if n, err := writer.Write([]byte("y")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("subsequent Write() = (%d, %v); want sticky (0, %v)", n, err, io.ErrShortWrite)
			}
			if underlying.calls != 1 {
				t.Fatalf("underlying Write called %d times; want 1 after sticky error", underlying.calls)
			}
		})
	}
}

type invalidCountSVGWriter struct {
	count int
	calls int
}

func (w *invalidCountSVGWriter) Write([]byte) (int, error) {
	w.calls++
	return w.count, nil
}

func TestSVGOutputWriterRejectsInvalidStringWriteCounts(t *testing.T) {
	for _, count := range []int{-1, 2} {
		t.Run(fmt.Sprintf("WriteString/count_%d", count), func(t *testing.T) {
			underlying := &invalidCountSVGStringWriter{count: count}
			writer := &svgOutputWriter{writer: underlying}
			if n, err := writer.WriteString("x"); n != 0 || !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("WriteString() = (%d, %v); want (0, %v)", n, err, io.ErrShortWrite)
			}
			if n, err := writer.WriteString("y"); n != 0 || !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("subsequent WriteString() = (%d, %v); want sticky (0, %v)", n, err, io.ErrShortWrite)
			}
			if underlying.calls != 1 {
				t.Fatalf("underlying WriteString called %d times; want 1 after sticky error", underlying.calls)
			}
		})
	}
}

type invalidCountSVGStringWriter struct {
	count int
	calls int
}

func (w *invalidCountSVGStringWriter) Write([]byte) (int, error) {
	panic("Write should not be used when WriteString is available")
}

func (w *invalidCountSVGStringWriter) WriteString(string) (int, error) {
	w.calls++
	return w.count, nil
}

func TestWriteSVGPNGDataURIRejectsNilInputs(t *testing.T) {
	var output strings.Builder
	if err := writeSVGPNGDataURI(&output, nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil image error = %v; want ErrInvalidOptions", err)
	}
	if err := writeSVGPNGDataURI(nil, image.NewRGBA(image.Rect(0, 0, 1, 1))); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil writer error = %v; want ErrInvalidOptions", err)
	}
}

// svgPNGDataURIBenchmarkSink keeps the complete serialized output observable
// so the compiler cannot discard the final document construction.
var svgPNGDataURIBenchmarkSink string

// BenchmarkWriteSVGPNGDataURI compares the streaming implementation with the
// former PNG-buffer-plus-base64-string approach. Both paths include the final
// SVG attribute value so allocation counts reflect the full serialization step.
func BenchmarkWriteSVGPNGDataURI(b *testing.B) {
	pixels := image.NewNRGBA(image.Rect(0, 0, 768, 512))
	for y := 0; y < pixels.Bounds().Dy(); y++ {
		for x := 0; x < pixels.Bounds().Dx(); x++ {
			pixels.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x*31 + y*17),
				G: uint8(x*13 + y*29),
				B: uint8(x*7 + y*43),
				A: uint8(96 + (x+y)%160),
			})
		}
	}
	b.ResetTimer()

	b.Run("streamed", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(pixels.Bounds().Dx() * pixels.Bounds().Dy() * 4))
		for i := 0; i < b.N; i++ {
			var output strings.Builder
			if err := writeSVGPNGDataURI(&output, pixels); err != nil {
				b.Fatal(err)
			}
			svgPNGDataURIBenchmarkSink = output.String()
		}
	})
	b.Run("buffered_reference", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(pixels.Bounds().Dx() * pixels.Bounds().Dy() * 4))
		for i := 0; i < b.N; i++ {
			var encoded bytes.Buffer
			if err := png.Encode(&encoded, pixels); err != nil {
				b.Fatal(err)
			}
			payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
			var output strings.Builder
			output.WriteString(`href="data:image/png;base64,`)
			output.WriteString(payload)
			output.WriteByte('"')
			svgPNGDataURIBenchmarkSink = output.String()
		}
	})
}

func TestRenderPageTrailerBoundsAtEndAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: -10 -10 40 50
%%HiResBoundingBox: -10 -10 40 50
%%EndComments
%%Page: first 1
%%PageBoundingBox: (atend)
%%PageHiResBoundingBox: (atend)
1 0 0 setrgbcolor
newpath -2.5 -1.5 moveto 7.5 -1.5 lineto 7.5 8.5 lineto -2.5 8.5 lineto closepath fill
showpage
%%PageTrailer
%%PageBoundingBox: -3 -2 8 9
%%PageHiResBoundingBox: -2.5 -1.5 7.5 8.5
%%Page: second 2
%%PageBoundingBox: (atend)
%%PageHiResBoundingBox: (atend)
0 0 1 setrgbcolor
newpath 20.25 30.5 moveto 32.75 30.5 lineto 32.75 42.5 lineto 20.25 42.5 lineto closepath fill
showpage
%%PageTrailer
%%PageBoundingBox: 20 30 33 43
%%PageHiResBoundingBox: 20.25 30.5 32.75 42.5
%%Trailer
%%EOF
`)
	metadata, err := document.Parse(source)
	if err != nil {
		t.Fatalf("document.Parse: %v", err)
	}
	wantBounds := []document.Box{
		{LLX: -2.5, LLY: -1.5, URX: 7.5, URY: 8.5},
		{LLX: 20.25, LLY: 30.5, URX: 32.75, URY: 42.5},
	}
	for index, want := range wantBounds {
		got, ok := metadata.PageBoundsAt(index)
		if !ok || got != want {
			t.Fatalf("page %d bounds = %+v, %t; want %+v", index+1, got, ok, want)
		}
	}

	rasterPages, info, err := RenderPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderPages: %v", err)
	}
	wantSizes := []image.Point{{X: 10, Y: 10}, {X: 13, Y: 12}}
	wantColors := []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}}
	if info.Pages != 2 || len(rasterPages) != 2 {
		t.Fatalf("raster pages = %d, info.Pages = %d; want 2", len(rasterPages), info.Pages)
	}
	for index, page := range rasterPages {
		if got := page.Bounds().Size(); got != wantSizes[index] {
			t.Errorf("raster page %d size = %v; want %v", index+1, got, wantSizes[index])
			continue
		}
		if got := page.RGBA().RGBAAt(page.Bounds().Dx()/2, page.Bounds().Dy()/2); got != wantColors[index] {
			t.Errorf("raster page %d center pixel = %+v; want %+v", index+1, got, wantColors[index])
		}
	}

	svgPages, svgInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if svgInfo.Pages != 2 || len(svgPages) != 2 {
		t.Fatalf("SVG pages = %d, info.Pages = %d; want 2", len(svgPages), svgInfo.Pages)
	}
	for index, page := range svgPages {
		output := string(page)
		if err := xml.Unmarshal(page, new(struct{})); err != nil {
			t.Fatalf("SVG page %d is not well-formed XML: %v", index+1, err)
		}
		if !strings.Contains(output, `viewBox="0 0 `+strconv.FormatFloat(wantBounds[index].Width(), 'f', -1, 64)+` `+strconv.FormatFloat(wantBounds[index].Height(), 'f', -1, 64)+`"`) {
			t.Errorf("SVG page %d does not use its deferred HiRes bounds: %s", index+1, output)
		}
	}

	var pdf bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdf, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if pdfInfo.Pages != 2 {
		t.Fatalf("PDF pages = %d; want 2", pdfInfo.Pages)
	}
	for _, mediaBox := range []string{
		"/MediaBox [0 0 10.000000 10.000000]",
		"/MediaBox [0 0 12.500000 12.000000]",
	} {
		if !strings.Contains(pdf.String(), mediaBox) {
			t.Errorf("PDF is missing page-trailer MediaBox %q", mediaBox)
		}
	}
}


func TestSVGPathDataRejectsInvalidSegmentCoordinates(t *testing.T) {
	tests := []struct {
		name string
		path []graphics.Subpath
	}{
		{
			name: "line endpoint",
			path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}},
				Segments: []graphics.PathSegment{{
					Command: graphics.PathSegmentLine,
					End: graphics.Point{X: math.Inf(1), Y: 1},
				}},
			}},
		},
		{
			name: "cubic first control",
			path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}},
				Segments: []graphics.PathSegment{{
					Command: graphics.PathSegmentCubic,
					Control1: graphics.Point{X: 1, Y: math.NaN()},
					Control2: graphics.Point{X: 2, Y: 2},
					End: graphics.Point{X: 3, Y: 3},
				}},
			}},
		},
		{
			name: "cubic second control",
			path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}},
				Segments: []graphics.PathSegment{{
					Command: graphics.PathSegmentCubic,
					Control1: graphics.Point{X: 1, Y: 1},
					Control2: graphics.Point{X: math.Inf(-1), Y: 2},
					End: graphics.Point{X: 3, Y: 3},
				}},
			}},
		},
		{
			name: "cubic endpoint",
			path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}},
				Segments: []graphics.PathSegment{{
					Command: graphics.PathSegmentCubic,
					Control1: graphics.Point{X: 1, Y: 1},
					Control2: graphics.Point{X: 2, Y: 2},
					End: graphics.Point{X: 3, Y: math.NaN()},
				}},
			}},
		},
		{
			name: "unknown segment command",
			path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 0, Y: 0}},
				Segments: []graphics.PathSegment{{Command: 255}},
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := svgPathData(test.path); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("svgPathData() error = %v, want ErrInvalidOptions", err)
			}
		})
	}
}

func TestSVGPathDataSkipsEmptySubpaths(t *testing.T) {
	path := []graphics.Subpath{
		{},
		{Points: []graphics.Point{{X: 1, Y: 2}}},
		{},
	}
	got, err := svgPathData(path)
	if err != nil {
		t.Fatalf("svgPathData() error = %v", err)
	}
	want := "M 1.000000000 2.000000000"
	if got != want {
		t.Fatalf("svgPathData() = %q, want %q", got, want)
	}
}


// FuzzSVGPathDataHandlesArbitraryFloatBitsWithoutPanicking exercises the
// vector serializer with finite, non-finite, subnormal, and extreme float
// encodings. Invalid geometry may be rejected, but must never panic.
func FuzzSVGPathDataHandlesArbitraryFloatBitsWithoutPanicking(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 0, 0, 240, 63, 0, 0, 0, 0, 0, 0, 0, 64, byte(graphics.PathSegmentLine)})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 128, byte(graphics.PathSegmentCubic)})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 240, 127, 0, 0, 0, 0, 0, 0, 240, 127, 255})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 17 {
			return
		}
		readFloat := func(offset int) float64 {
			var bits uint64
			for index := 0; index < 8; index++ {
				bits |= uint64(data[offset+index]) << (8 * index)
			}
			return math.Float64frombits(bits)
		}
		start := graphics.Point{X: readFloat(0), Y: readFloat(8)}
		segment := graphics.PathSegment{
			Command: data[16],
			End: graphics.Point{X: readFloat(0), Y: readFloat(8)},
			Control1: graphics.Point{X: readFloat(8), Y: readFloat(0)},
			Control2: graphics.Point{X: readFloat(0), Y: readFloat(8)},
		}
		_, _ = svgPathData([]graphics.Subpath{{
			Points: []graphics.Point{start},
			Segments: []graphics.PathSegment{segment},
		}})
	})
}

func TestSVGPathDataPreservesSignedZero(t *testing.T) {
	path := []graphics.Subpath{{
		Points: []graphics.Point{{X: math.Copysign(0, -1), Y: 0}},
	}}
	got, err := svgPathData(path)
	if err != nil {
		t.Fatalf("svgPathData() error = %v", err)
	}
	want := "M -0.000000000 0.000000000"
	if got != want {
		t.Fatalf("svgPathData() = %q, want %q", got, want)
	}
}


// renderTestDOSBinaryEPS wraps a small ASCII EPS program in the 30-byte DOS
// EPS header. The checksum sentinel disables checksum validation as permitted
// by the DOS EPS format.
func renderTestDOSBinaryEPS(postScript []byte) []byte {
	data := make([]byte, 30+len(postScript))
	copy(data[:4], []byte{0xC5, 0xD0, 0xD3, 0xC6})
	data[4] = 30 // PostScript section offset, little-endian uint32.
	length := uint32(len(postScript))
	data[8] = byte(length)
	data[9] = byte(length >> 8)
	data[10] = byte(length >> 16)
	data[11] = byte(length >> 24)
	data[28], data[29] = 0xFF, 0xFF
	copy(data[30:], postScript)
	return data
}

func TestRenderDOSBinaryEPSAcrossAllBackends(t *testing.T) {
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n" +
		"1 0 0 setrgbcolor\n0 0 8 8 rectfill\nshowpage\n")
	source := renderTestDOSBinaryEPS(postScript)

	var pngOutput bytes.Buffer
	pngInfo, err := RenderPNG(source, &pngOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPNG DOS EPS: %v", err)
	}
	if pngInfo.Format != document.FormatEPS {
		t.Fatalf("PNG source format = %v, want EPS", pngInfo.Format)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DOS EPS PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 8, Y: 8}) {
		t.Fatalf("DOS EPS PNG dimensions = %v, want 8x8", got)
	}
	if got := color.RGBAModel.Convert(pngImage.At(4, 4)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("DOS EPS PNG center pixel = %+v, want opaque red", got)
	}
	if got := color.RGBAModel.Convert(pngImage.At(0, 0)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("DOS EPS PNG corner pixel = %+v, want opaque red from full-page rectfill", got)
	}

	var jpegOutput bytes.Buffer
	jpegInfo, err := RenderJPEG(source, &jpegOutput, 85, nil, Options{})
	if err != nil {
		t.Fatalf("RenderJPEG DOS EPS: %v", err)
	}
	if jpegInfo.Format != document.FormatEPS {
		t.Fatalf("JPEG source format = %v, want EPS", jpegInfo.Format)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DOS EPS JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 8, Y: 8}) {
		t.Fatalf("DOS EPS JPEG dimensions = %v, want 8x8", got)
	}
	if got := color.NRGBAModel.Convert(jpegImage.At(4, 4)).(color.NRGBA); got.R < 240 || got.G > 20 || got.B > 20 {
		t.Fatalf("DOS EPS JPEG center pixel = %+v, want lossy-compressed red", got)
	}

	var svgOutput bytes.Buffer
	svgInfo, err := RenderSVG(source, &svgOutput, Options{})
	if err != nil {
		t.Fatalf("RenderSVG DOS EPS: %v", err)
	}
	if svgInfo.Format != document.FormatEPS || !strings.Contains(svgOutput.String(), "<svg") {
		t.Fatalf("DOS EPS SVG output: format=%v, body=%q", svgInfo.Format, svgOutput.String())
	}
	if !strings.Contains(svgOutput.String(), `viewBox="0 0 8 8"`) ||
		!strings.Contains(svgOutput.String(), `fill="#ff0000"`) {
		t.Fatalf("DOS EPS SVG omitted its 8x8 page geometry or red vector paint: %s", svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	pdfInfo, err := RenderPDF(source, &pdfOutput, Options{})
	if err != nil {
		t.Fatalf("RenderPDF DOS EPS: %v", err)
	}
	if pdfInfo.Format != document.FormatEPS || !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("DOS EPS PDF output: format=%v, header=%q", pdfInfo.Format, pdfOutput.Bytes()[:min(len(pdfOutput.Bytes()), 8)])
	}
	pdfSource := pdfOutput.String()
	if !strings.Contains(pdfSource, "/MediaBox [0 0 8.000000 8.000000]") ||
		!strings.Contains(pdfSource, "1.000000 0.000000 0.000000 rg") {
		t.Fatalf("DOS EPS PDF omitted its 8x8 page geometry or red vector paint: %s", pdfSource)
	}
}


func TestMalformedDOSEPSIsRejectedBeforeAnyBackendOutput(t *testing.T) {
	// DOS EPS magic followed by a structurally plausible PostScript section
	// descriptor but an intentionally incorrect checksum.
	malformed := []byte{
		0xC5, 0xD0, 0xD3, 0xC6,
		0x1E, 0x00, 0x00, 0x00,
		0x04, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00,
	}
	if got := document.Detect(malformed); got != document.FormatEPS {
		t.Fatalf("Detect(malformed DOS EPS) = %v, want EPS", got)
	}

	t.Run("Render", func(t *testing.T) {
		surface, info, err := Render(malformed, Options{})
		if !errors.Is(err, document.ErrInvalidEPSHeader) {
			t.Fatalf("Render() error = %v, want ErrInvalidEPSHeader", err)
		}
		if surface != nil {
			t.Fatalf("Render() surface = %v, want nil", surface)
		}
		if info.Format != document.FormatEPS {
			t.Fatalf("Render() format = %v, want EPS", info.Format)
		}
	})

	writerBackends := []struct {
		name string
		render func(io.Writer) error
	}{
		{"PNG", func(w io.Writer) error { _, err := RenderPNG(malformed, w, Options{}); return err }},
		{"JPEG", func(w io.Writer) error { _, err := RenderJPEG(malformed, w, 85, nil, Options{}); return err }},
		{"SVG", func(w io.Writer) error { _, err := RenderSVG(malformed, w, Options{}); return err }},
		{"PDF", func(w io.Writer) error { _, err := RenderPDF(malformed, w, Options{}); return err }},
		{"PDF page selection", func(w io.Writer) error { _, err := RenderPDFPageSelection(malformed, w, Options{}, "1"); return err }},
	}
	for _, backend := range writerBackends {
		t.Run(backend.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := backend.render(&output); !errors.Is(err, document.ErrInvalidEPSHeader) {
				t.Fatalf("backend error = %v, want ErrInvalidEPSHeader", err)
			}
			if output.Len() != 0 {
				t.Fatalf("backend wrote %d bytes before rejecting malformed input", output.Len())
			}
		})
	}

	pageBackends := []struct {
		name string
		render func() error
	}{
		{"PNG pages", func() error { pages, _, err := RenderPNGPages(malformed, Options{}); if pages != nil { return fmt.Errorf("returned %d PNG pages", len(pages)) }; return err }},
		{"JPEG pages", func() error { pages, _, err := RenderJPEGPages(malformed, 85, nil, Options{}); if pages != nil { return fmt.Errorf("returned %d JPEG pages", len(pages)) }; return err }},
		{"SVG pages", func() error { pages, _, err := RenderSVGPages(malformed, Options{}); if pages != nil { return fmt.Errorf("returned %d SVG pages", len(pages)) }; return err }},
	}
	for _, backend := range pageBackends {
		t.Run(backend.name, func(t *testing.T) {
			if err := backend.render(); !errors.Is(err, document.ErrInvalidEPSHeader) {
				t.Fatalf("backend error = %v, want ErrInvalidEPSHeader", err)
			}
		})
	}
}


func TestRasterAndPDFBackendsPropagateWriterFailures(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\nnewpath 1 1 moveto 7 7 lineto stroke\n")
	writerErr := errors.New("injected destination failure")
	backends := []struct {
		name string
		write func(io.Writer) error
	}{
		{"PNG", func(w io.Writer) error { _, err := RenderPNG(source, w, Options{}); return err }},
		{"JPEG", func(w io.Writer) error { _, err := RenderJPEG(source, w, 85, nil, Options{}); return err }},
		{"PDF", func(w io.Writer) error { _, err := RenderPDF(source, w, Options{}); return err }},
	}
	for _, backend := range backends {
		t.Run(backend.name+"/writer error", func(t *testing.T) {
			err := backend.write(injectedRenderWriter{err: writerErr})
			if !errors.Is(err, writerErr) {
				t.Fatalf("backend error = %v; want wrapped writer error %v", err, writerErr)
			}
		})
		t.Run(backend.name+"/short write", func(t *testing.T) {
			err := backend.write(shortRenderWriter{})
			if !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("backend error = %v; want io.ErrShortWrite", err)
			}
		})
	}
}

type injectedRenderWriter struct { err error }

func (w injectedRenderWriter) Write([]byte) (int, error) { return 0, w.err }

type shortRenderWriter struct{}

func (shortRenderWriter) Write(data []byte) (int, error) {
	if len(data) == 0 { return 0, nil }
	return len(data) - 1, nil
}


// TestOrderedPDFPagesForSelectionSizesSparseResultsToCapturedPages guards
// against allocating a full-document page slice for a sparse selection.
func TestOrderedPDFPagesForSelectionSizesSparseResultsToCapturedPages(t *testing.T) {
	selection, err := parsePageSelection("900001,3")
	if err != nil {
		t.Fatalf("parsePageSelection: %v", err)
	}
	captured := map[int]pdfVectorPage{
		900000: {content: []byte("page-900001")},
		2:      {content: []byte("page-3")},
	}
	pages, err := orderedPDFPagesForSelection(captured, selection, 1_000_000)
	if err != nil {
		t.Fatalf("orderedPDFPagesForSelection: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("selected page count = %d; want 2", len(pages))
	}
	if cap(pages) != len(captured) {
		t.Fatalf("selected page slice capacity = %d; want %d captured pages", cap(pages), len(captured))
	}
	if got := string(pages[0].content); got != "page-900001" {
		t.Errorf("first selected page = %q; want page-900001", got)
	}
	if got := string(pages[1].content); got != "page-3" {
		t.Errorf("second selected page = %q; want page-3", got)
	}
}
