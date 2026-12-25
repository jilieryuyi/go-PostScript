package render

import (
	"bytes"
    "compress/zlib"
    "encoding/base64"
    "encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

func TestRenderEPSFilledRectangle(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 10 20 30 40\nnewpath 15 25 moveto 25 25 lineto 25 35 lineto 15 35 lineto closepath 1 0 0 setrgbcolor fill\n%%EOF\n")
	surface,info,err:=Render(source,Options{})
	if err!=nil{t.Fatal(err)}
	if info.Format.String()!="EPS"{t.Fatalf("format = %v; want EPS",info.Format)}
	if got:=surface.Bounds().Size();got!=(image.Point{X:20,Y:20}){t.Fatalf("surface size = %v; want 20x20",got)}
	if got:=surface.RGBA().RGBAAt(10,10);got!=(color.RGBA{R:255,A:255}){t.Fatalf("center pixel = %+v; want opaque red",got)}
	for _,point:=range []image.Point{{X:0,Y:0},{X:19,Y:19}} { if got:=surface.RGBA().RGBAAt(point.X,point.Y);got.A!=0{t.Fatalf("outside pixel at %v = %+v; want transparent",point,got)} }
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

func TestRenderRejectsMissingBoundsAndInvalidOptions(t *testing.T) {
	if _,_,err:=Render([]byte("%!PS\nnewpath"),Options{});err!=ErrMissingPageBounds{t.Fatalf("missing bounds error = %v",err)}
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n")
	if _,_,err:=Render(source,Options{Width:-1});err!=ErrInvalidOptions{t.Fatalf("invalid options error = %v",err)}
	if _,err:=RenderPNG(source,nil,Options{});err==nil{t.Fatal("RenderPNG accepted nil writer")}
	if _,err:=RenderJPEG(source,nil,80,nil,Options{});err==nil{t.Fatal("RenderJPEG accepted nil writer")}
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

func TestVectorBackendsSerializeEvenOddClipping(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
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
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 20\nnewpath 1 1 moveto 2 8 8 8 9 1 curveto stroke\n")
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

func TestRenderPDFTransformsStrokeWidthWithNonUniformPageScale(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 10 20 30 40
2 setlinewidth 0 0 1 setrgbcolor newpath 12 30 moveto 28 30 lineto stroke
`)
	var output bytes.Buffer
	_, err := RenderPDF(source, &output, Options{Width: 40, Height: 10})
	if err != nil { t.Fatal(err) }
	pdf := output.String()
	for _, fragment := range []string{"0.500000 0 0 -2.000000 0 20.000000 cm", "2.000000 w", "4.000000 5.000000 m", "36.000000 5.000000 l"} {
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

func TestVectorBackendsPreserveStrokeDash(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 12\n4 setlinewidth [3 2] 1 setdash newpath 2 6 moveto 18 6 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(svg.String(),`stroke-dasharray=`) || !strings.Contains(svg.String(),`M 2.000000 6.000000 L 4.000000 6.000000 M 6.000000 6.000000 L 9.000000 6.000000`) { t.Fatalf("SVG did not preserve explicit dash runs: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(pdf.String(),`[3.000000 2.000000] 1.000000 d`) || !strings.Contains(pdf.String(),"2.000000 6.000000 m\n4.000000 6.000000 l\n6.000000 6.000000 m\n9.000000 6.000000 l") { t.Fatalf("PDF did not preserve explicit dash runs: %s",pdf.String()) }
}

func TestVectorDashRunsRespectNonUniformCTM(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 24 10\n2 1 scale [2 2] 0 setdash newpath 1 4 moveto 11 4 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(svg.String(),`M 2.000000 6.000000 L 6.000000 6.000000 M 10.000000 6.000000 L 14.000000 6.000000`) { t.Fatalf("SVG dash runs ignored nonuniform CTM: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(pdf.String(),"2.000000 6.000000 m\n6.000000 6.000000 l\n10.000000 6.000000 m\n14.000000 6.000000 l") { t.Fatalf("PDF dash runs ignored nonuniform CTM: %s",pdf.String()) }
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


func TestRenderSVGSerializesTextInPaintOrder(t *testing.T) {
    source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\nnewpath 0 0 moveto 5 0 lineto stroke\n/Helvetica findfont 12 scalefont setfont 10 20 moveto (A&<) show\nnewpath 0 10 moveto 5 10 lineto stroke\n%%EOF\n")
    var output bytes.Buffer
    if _, err := RenderSVG(source, &output, Options{}); err != nil { t.Fatal(err) }
    svg := output.String()
    firstPath := strings.Index(svg, "<path")
    textIndex := strings.Index(svg, "<text")
    escapedText := strings.Index(svg, "A&amp;&lt;")
    secondPath := strings.LastIndex(svg, "<path")
    if firstPath < 0 || textIndex <= firstPath || secondPath <= textIndex || escapedText < textIndex {
        t.Fatalf("SVG paint order or XML escaping is incorrect: %s", svg)
    }
    for _, expected := range []string{`font-family="Helvetica"`, `font-size="1000"`, `fill="#000000"`, `matrix(0.012000 0.000000 -0.000000 0.012000 10.000000 80.000000)`} {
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
 var svgDocument struct {
  Images []struct {
   Href string `xml:"href,attr"`
   Transform string `xml:"transform,attr"`
   Width int `xml:"width,attr"`
   Height int `xml:"height,attr"`
  } `xml:"image"`
 }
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
 for _,fragment:=range []string{"/XObject << /Im1 5 0 R >>","/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode"} {
  if !bytes.Contains(pdfBytes,[]byte(fragment)){t.Fatalf("PDF missing %q: %s",fragment,pdfBytes)}
 }
 imageMarker:=bytes.Index(pdfBytes,[]byte("/Subtype /Image"))
 if imageMarker<0{t.Fatalf("PDF image object missing: %s",pdfBytes)}
 streamMarker:=bytes.Index(pdfBytes[imageMarker:],[]byte("stream\n"))
 if streamMarker<0{t.Fatalf("PDF image stream missing: %s",pdfBytes)}
 streamStart:=imageMarker+streamMarker+len("stream\n")
 streamEndRelative:=bytes.Index(pdfBytes[streamStart:],[]byte("\nendstream"))
 if streamEndRelative<0{t.Fatalf("PDF image stream terminator missing")}
 reader,err:=zlib.NewReader(bytes.NewReader(pdfBytes[streamStart:streamStart+streamEndRelative]));if err!=nil{t.Fatalf("open PDF image zlib stream: %v",err)}
 decodedRGB,err:=io.ReadAll(reader);closeErr:=reader.Close();if err!=nil{t.Fatalf("decode PDF image stream: %v",err)};if closeErr!=nil{t.Fatalf("close PDF image stream: %v",closeErr)}
 wantRGB:=[]byte{255,255,255,0,0,0,0,0,0,128,128,128}
 if !bytes.Equal(decodedRGB,wantRGB){t.Fatalf("PDF grayscale image RGB samples=%v; want %v",decodedRGB,wantRGB)}
 firstPath:=bytes.Index(pdfBytes,[]byte(" m\n"))
 imagePaint:=bytes.Index(pdfBytes,[]byte("/Im1 Do"))
 lastPath:=bytes.LastIndex(pdfBytes,[]byte(" m\n"))
 if firstPath<0||imagePaint<=firstPath||lastPath<=imagePaint{t.Fatalf("PDF image/vector paint order is wrong: %s",pdfBytes)}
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
	var svgDocument struct {
		Images []struct {
			Href string `xml:"href,attr"`
		} `xml:"image"`
	}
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
			var svgDocument struct {
				Images []struct {
					Href string `xml:"href,attr"`
				} `xml:"image"`
			}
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
		RGB: []byte{0x12, 0x34, 0x56},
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
		{Name: "Im1", Width: 1, Height: 1, RGB: []byte{255, 0, 0}, Alpha: []byte{128}},
		{Name: "Im2", Width: 1, Height: 1, RGB: []byte{0, 255, 0}},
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
}


// TestRenderEPSAsymmetricImageMatrixAcrossBackends verifies that a rotated
// image matrix is applied to raster pixels and retained by both vector backends.
// Distinct samples make row/column swaps and accidental flips observable.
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
			var svgDocument struct {
				Images []struct { Href string `xml:"href,attr"` } `xml:"image"`
			}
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
					pagePixel := color.RGBAModel.Convert(rasterImage.At(x, y)).(color.RGBA)
					got := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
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
	var svgDocument struct {
		Images []struct {
			Transform string `xml:"transform,attr"`
			Href      string `xml:"href,attr"`
		} `xml:"image"`
	}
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
		"matrix(0.010000 0.000000 -0.000000 0.010000 10.000000 80.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 18.670000 78.000000)",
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
		"matrix(0.010000 0.000000 -0.000000 0.010000 10.000000 80.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 19.670000 78.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 26.340000 78.000000)",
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
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/ArialMT 10 selectfont 10 20 moveto (AV) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF with ArialMT: %v", err)
	}
	pdf := output.String()
	if !strings.Contains(pdf, "/BaseFont /Helvetica /Encoding /StandardEncoding") {
		t.Fatalf("PDF did not substitute ArialMT with Helvetica base font: %s", pdf)
	}
	if !strings.Contains(pdf, "<4156> Tj") {
		t.Fatalf("PDF text bytes missing: %s", pdf)
	}
}


func TestRenderSVGUsesPostScriptStandardEncodingGlyphNames(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica 12 selectfont 5 20 moveto (\\047\\140) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with StandardEncoding quotes: %v", err)
	}
	if !strings.Contains(output.String(), "’‘") {
		t.Fatalf("SVG did not map StandardEncoding quoteright/quoteleft to Unicode punctuation: %s", output.String())
	}
}

func TestRenderSVGUsesCustomGlyphNameEncoding(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica findfont dup /Encoding get dup 65 /quoteright put pop 12 scalefont setfont 5 20 moveto (A) show 5 10 moveto (B) show\n%%EOF\n")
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

package render

import (
	"bytes"
    "compress/zlib"
    "encoding/base64"
    "encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

func TestRenderEPSFilledRectangle(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 10 20 30 40\nnewpath 15 25 moveto 25 25 lineto 25 35 lineto 15 35 lineto closepath 1 0 0 setrgbcolor fill\n%%EOF\n")
	surface,info,err:=Render(source,Options{})
	if err!=nil{t.Fatal(err)}
	if info.Format.String()!="EPS"{t.Fatalf("format = %v; want EPS",info.Format)}
	if got:=surface.Bounds().Size();got!=(image.Point{X:20,Y:20}){t.Fatalf("surface size = %v; want 20x20",got)}
	if got:=surface.RGBA().RGBAAt(10,10);got!=(color.RGBA{R:255,A:255}){t.Fatalf("center pixel = %+v; want opaque red",got)}
	for _,point:=range []image.Point{{X:0,Y:0},{X:19,Y:19}} { if got:=surface.RGBA().RGBAAt(point.X,point.Y);got.A!=0{t.Fatalf("outside pixel at %v = %+v; want transparent",point,got)} }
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

func TestRenderRejectsMissingBoundsAndInvalidOptions(t *testing.T) {
	if _,_,err:=Render([]byte("%!PS\nnewpath"),Options{});err!=ErrMissingPageBounds{t.Fatalf("missing bounds error = %v",err)}
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 8 8\n")
	if _,_,err:=Render(source,Options{Width:-1});err!=ErrInvalidOptions{t.Fatalf("invalid options error = %v",err)}
	if _,err:=RenderPNG(source,nil,Options{});err==nil{t.Fatal("RenderPNG accepted nil writer")}
	if _,err:=RenderJPEG(source,nil,80,nil,Options{});err==nil{t.Fatal("RenderJPEG accepted nil writer")}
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

func TestVectorBackendsSerializeEvenOddClipping(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 12 12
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
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 20\nnewpath 1 1 moveto 2 8 8 8 9 1 curveto stroke\n")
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

func TestRenderPDFTransformsStrokeWidthWithNonUniformPageScale(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 10 20 30 40
2 setlinewidth 0 0 1 setrgbcolor newpath 12 30 moveto 28 30 lineto stroke
`)
	var output bytes.Buffer
	_, err := RenderPDF(source, &output, Options{Width: 40, Height: 10})
	if err != nil { t.Fatal(err) }
	pdf := output.String()
	for _, fragment := range []string{"0.500000 0 0 -2.000000 0 20.000000 cm", "2.000000 w", "4.000000 5.000000 m", "36.000000 5.000000 l"} {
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

func TestVectorBackendsPreserveStrokeDash(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 20 12\n4 setlinewidth [3 2] 1 setdash newpath 2 6 moveto 18 6 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(svg.String(),`stroke-dasharray=`) || !strings.Contains(svg.String(),`M 2.000000 6.000000 L 4.000000 6.000000 M 6.000000 6.000000 L 9.000000 6.000000`) { t.Fatalf("SVG did not preserve explicit dash runs: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if strings.Contains(pdf.String(),`[3.000000 2.000000] 1.000000 d`) || !strings.Contains(pdf.String(),"2.000000 6.000000 m\n4.000000 6.000000 l\n6.000000 6.000000 m\n9.000000 6.000000 l") { t.Fatalf("PDF did not preserve explicit dash runs: %s",pdf.String()) }
}

func TestVectorDashRunsRespectNonUniformCTM(t *testing.T) {
	source:=[]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 24 10\n2 1 scale [2 2] 0 setdash newpath 1 4 moveto 11 4 lineto stroke\n")
	var svg bytes.Buffer
	if _,err:=RenderSVG(source,&svg,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(svg.String(),`M 2.000000 6.000000 L 6.000000 6.000000 M 10.000000 6.000000 L 14.000000 6.000000`) { t.Fatalf("SVG dash runs ignored nonuniform CTM: %s",svg.String()) }
	var pdf bytes.Buffer
	if _,err:=RenderPDF(source,&pdf,Options{});err!=nil{t.Fatal(err)}
	if !strings.Contains(pdf.String(),"2.000000 6.000000 m\n6.000000 6.000000 l\n10.000000 6.000000 m\n14.000000 6.000000 l") { t.Fatalf("PDF dash runs ignored nonuniform CTM: %s",pdf.String()) }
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


func TestRenderSVGSerializesTextInPaintOrder(t *testing.T) {
    source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\nnewpath 0 0 moveto 5 0 lineto stroke\n/Helvetica findfont 12 scalefont setfont 10 20 moveto (A&<) show\nnewpath 0 10 moveto 5 10 lineto stroke\n%%EOF\n")
    var output bytes.Buffer
    if _, err := RenderSVG(source, &output, Options{}); err != nil { t.Fatal(err) }
    svg := output.String()
    firstPath := strings.Index(svg, "<path")
    textIndex := strings.Index(svg, "<text")
    escapedText := strings.Index(svg, "A&amp;&lt;")
    secondPath := strings.LastIndex(svg, "<path")
    if firstPath < 0 || textIndex <= firstPath || secondPath <= textIndex || escapedText < textIndex {
        t.Fatalf("SVG paint order or XML escaping is incorrect: %s", svg)
    }
    for _, expected := range []string{`font-family="Helvetica"`, `font-size="1000"`, `fill="#000000"`, `matrix(0.012000 0.000000 -0.000000 0.012000 10.000000 80.000000)`} {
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
 var svgDocument struct {
  Images []struct {
   Href string `xml:"href,attr"`
   Transform string `xml:"transform,attr"`
   Width int `xml:"width,attr"`
   Height int `xml:"height,attr"`
  } `xml:"image"`
 }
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
 for _,fragment:=range []string{"/XObject << /Im1 5 0 R >>","/Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode"} {
  if !bytes.Contains(pdfBytes,[]byte(fragment)){t.Fatalf("PDF missing %q: %s",fragment,pdfBytes)}
 }
 imageMarker:=bytes.Index(pdfBytes,[]byte("/Subtype /Image"))
 if imageMarker<0{t.Fatalf("PDF image object missing: %s",pdfBytes)}
 streamMarker:=bytes.Index(pdfBytes[imageMarker:],[]byte("stream\n"))
 if streamMarker<0{t.Fatalf("PDF image stream missing: %s",pdfBytes)}
 streamStart:=imageMarker+streamMarker+len("stream\n")
 streamEndRelative:=bytes.Index(pdfBytes[streamStart:],[]byte("\nendstream"))
 if streamEndRelative<0{t.Fatalf("PDF image stream terminator missing")}
 reader,err:=zlib.NewReader(bytes.NewReader(pdfBytes[streamStart:streamStart+streamEndRelative]));if err!=nil{t.Fatalf("open PDF image zlib stream: %v",err)}
 decodedRGB,err:=io.ReadAll(reader);closeErr:=reader.Close();if err!=nil{t.Fatalf("decode PDF image stream: %v",err)};if closeErr!=nil{t.Fatalf("close PDF image stream: %v",closeErr)}
 wantRGB:=[]byte{255,255,255,0,0,0,0,0,0,128,128,128}
 if !bytes.Equal(decodedRGB,wantRGB){t.Fatalf("PDF grayscale image RGB samples=%v; want %v",decodedRGB,wantRGB)}
 firstPath:=bytes.Index(pdfBytes,[]byte(" m\n"))
 imagePaint:=bytes.Index(pdfBytes,[]byte("/Im1 Do"))
 lastPath:=bytes.LastIndex(pdfBytes,[]byte(" m\n"))
 if firstPath<0||imagePaint<=firstPath||lastPath<=imagePaint{t.Fatalf("PDF image/vector paint order is wrong: %s",pdfBytes)}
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
	var svgDocument struct {
		Images []struct {
			Href string `xml:"href,attr"`
		} `xml:"image"`
	}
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
			var svgDocument struct {
				Images []struct {
					Href string `xml:"href,attr"`
				} `xml:"image"`
			}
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
		RGB: []byte{0x12, 0x34, 0x56},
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
		{Name: "Im1", Width: 1, Height: 1, RGB: []byte{255, 0, 0}, Alpha: []byte{128}},
		{Name: "Im2", Width: 1, Height: 1, RGB: []byte{0, 255, 0}},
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
}


// TestRenderEPSAsymmetricImageMatrixAcrossBackends verifies that a rotated
// image matrix is applied to raster pixels and retained by both vector backends.
// Distinct samples make row/column swaps and accidental flips observable.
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
			var svgDocument struct {
				Images []struct { Href string `xml:"href,attr"` } `xml:"image"`
			}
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
					pagePixel := color.RGBAModel.Convert(rasterImage.At(x, y)).(color.RGBA)
					got := color.RGBAModel.Convert(embedded.At(x, y)).(color.RGBA)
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
	var svgDocument struct {
		Images []struct {
			Transform string `xml:"transform,attr"`
			Href      string `xml:"href,attr"`
		} `xml:"image"`
	}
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
		"matrix(0.010000 0.000000 -0.000000 0.010000 10.000000 80.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 18.670000 78.000000)",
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
		"matrix(0.010000 0.000000 -0.000000 0.010000 10.000000 80.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 19.670000 78.000000)",
		"matrix(0.010000 0.000000 -0.000000 0.010000 26.340000 78.000000)",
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
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 100\n/ArialMT 10 selectfont 10 20 moveto (AV) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF with ArialMT: %v", err)
	}
	pdf := output.String()
	if !strings.Contains(pdf, "/BaseFont /Helvetica /Encoding /StandardEncoding") {
		t.Fatalf("PDF did not substitute ArialMT with Helvetica base font: %s", pdf)
	}
	if !strings.Contains(pdf, "<4156> Tj") {
		t.Fatalf("PDF text bytes missing: %s", pdf)
	}
}


func TestRenderSVGUsesPostScriptStandardEncodingGlyphNames(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica 12 selectfont 5 20 moveto (\\047\\140) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderSVG with StandardEncoding quotes: %v", err)
	}
	if !strings.Contains(output.String(), "’‘") {
		t.Fatalf("SVG did not map StandardEncoding quoteright/quoteleft to Unicode punctuation: %s", output.String())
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
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 40\n/Helvetica findfont dup /Encoding get dup 65 /quoteright put pop 12 scalefont setfont 5 20 moveto (A) show\n%%EOF\n")
	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF custom Encoding: %v", err)
	}
	pdf := output.String()
	for _, fragment := range []string{"/Differences [ 65 /quoteright ]", "/ToUnicode", "<41> <2019>", "<41> Tj"} {
		if !strings.Contains(pdf, fragment) {
			t.Errorf("PDF custom Encoding output missing %q: %s", fragment, pdf)
		}
	}
}
