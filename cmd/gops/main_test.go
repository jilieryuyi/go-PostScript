package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeFormat(t *testing.T) {
	tests := []struct {
		name, explicit, output, want string
		wantErr bool
	}{
		{name: "infer png", output: "out.png", want: "png"},
		{name: "infer jpeg alias", output: "out.JPEG", want: "jpg"},
		{name: "explicit overrides extension", explicit: "svg", output: "out.pdf", want: "svg"},
		{name: "trim and lowercase", explicit: " JPG ", output: "out.bin", want: "jpg"},
		{name: "unsupported", explicit: "tiff", output: "out.tiff", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeFormat(tt.explicit, tt.output)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeFormat() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("normalizeFormat() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseBackground(t *testing.T) {
	got, err := parseBackground("#12a0ff")
	if err != nil {
		t.Fatal(err)
	}
	want := color.RGBA{R: 0x12, G: 0xa0, B: 0xff, A: 0xff}
	if got != want {
		t.Fatalf("parseBackground() = %#v, want %#v", got, want)
	}
	for _, value := range []string{"", "#fff", "#gg0000", "1234567", "#1g0000", "#00-000", "#0 0000"} {
		if _, err := parseBackground(value); err == nil {
			t.Errorf("parseBackground(%q) succeeded, want error", value)
		}
	}
}

func TestPageOutputPath(t *testing.T) {
	if got, want := pageOutputPath("artwork.png", 2), "artwork-002.png"; got != want {
		t.Fatalf("pageOutputPath() = %q, want %q", got, want)
	}
	if got, want := pageOutputPath("dir.with.dot/artwork", 12), "dir.with.dot/artwork-012"; got != want {
		t.Fatalf("pageOutputPath() = %q, want %q", got, want)
	}
}

const cliEPSFixture = `%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
1 0 0 setrgbcolor
newpath 2 2 moveto 18 2 lineto 18 18 lineto 2 18 lineto closepath fill
%%EOF
`

func TestRunWritesDecodableSinglePageOutputs(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.eps")
	if err := os.WriteFile(input, []byte(cliEPSFixture), 0600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "output."+format)
			var stdout, stderr bytes.Buffer
			if err := run([]string{"-o", output, input}, strings.NewReader(""), &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %q", err, stderr.String())
			}
			encoded, err := os.ReadFile(output)
			if err != nil {
				t.Fatalf("read output: %v", err)
			}
			switch format {
			case "png":
				if _, err := png.Decode(bytes.NewReader(encoded)); err != nil {
					t.Fatalf("decode PNG output: %v", err)
				}
			case "jpg":
				if _, err := jpeg.Decode(bytes.NewReader(encoded)); err != nil {
					t.Fatalf("decode JPEG output: %v", err)
				}
			case "svg":
				decoder := xml.NewDecoder(bytes.NewReader(encoded))
				for {
					tok, err := decoder.Token()
					if err != nil {
						t.Fatalf("parse SVG output: %v", err)
					}
					if start, ok := tok.(xml.StartElement); ok {
						if start.Name.Local != "svg" {
							t.Fatalf("SVG root = %q, want svg", start.Name.Local)
						}
						break
					}
				}
			case "pdf":
				if !bytes.HasPrefix(encoded, []byte("%PDF-")) || !bytes.Contains(encoded, []byte("%%EOF")) {
					t.Fatalf("PDF output lacks header or EOF marker: %q", encoded[:min(len(encoded), 32)])
				}
			}
		})
	}
}

func TestRunReadsStdinAndWritesNumberedMultipageOutputs(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "page.png")
	input := `%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: one 1
1 0 0 setrgbcolor
newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath fill
showpage
%%Page: two 2
0 0 1 setrgbcolor
newpath 11 11 moveto 19 11 lineto 19 19 lineto 11 19 lineto closepath fill
showpage
%%EOF
`
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-o", output, "-format", "png", "-width", "20", "-height", "20", "-"}, strings.NewReader(input), &stdout, &stderr); err != nil {
		t.Fatalf("run(stdin) error = %v; stderr = %q", err, stderr.String())
	}
	for _, path := range []string{filepath.Join(dir, "page-001.png"), filepath.Join(dir, "page-002.png")} {
		encoded, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read multipage output %q: %v", path, err)
		}
		if _, err := png.Decode(bytes.NewReader(encoded)); err != nil {
			t.Fatalf("decode multipage PNG %q: %v", path, err)
		}
	}
}

func TestSelectPageIndices(t *testing.T) {
	cases := []struct { name, spec string; total int; want []int; wantErr bool }{
		{"all", "", 3, []int{0,1,2}, false}, {"single", "2", 3, []int{1}, false}, {"list-range", "1,3-4", 4, []int{0,2,3}, false},
		{"out-of-range", "4", 3, nil, true}, {"descending", "3-1", 3, nil, true}, {"duplicate", "1,1", 3, nil, true}, {"empty", "1,,2", 3, nil, true}, {"invalid", "x", 3, nil, true},
		{"defer upper bound to renderer", "3", 0, []int{2}, false}, {"defer all pages to renderer", "", 0, nil, false},
	}
	for _, tt := range cases { t.Run(tt.name, func(t *testing.T) { got, err := selectPageIndices(tt.spec, tt.total); if (err != nil) != tt.wantErr { t.Fatalf("error = %v, wantErr %t", err, tt.wantErr) }; if !tt.wantErr && !reflect.DeepEqual(got, tt.want) { t.Fatalf("got %v, want %v", got, tt.want) } }) }
}

func TestWriteOutputsReplacesStagedSet(t *testing.T) {
	dir := t.TempDir(); first := filepath.Join(dir, "first.bin"); second := filepath.Join(dir, "second.bin")
	if err := os.WriteFile(first, []byte("old"), 0600); err != nil { t.Fatal(err) }
	if err := writeOutputs([]string{first, second}, [][]byte{[]byte("new"), []byte("second")}); err != nil { t.Fatal(err) }
	for path, want := range map[string]string{first:"new", second:"second"} { got, err := os.ReadFile(path); if err != nil { t.Fatal(err) }; if string(got) != want { t.Fatalf("%s = %q, want %q", path, got, want) } }
}

func TestRunSelectsRequestedPage(t *testing.T) {
	dir := t.TempDir(); output := filepath.Join(dir, "selected.png")
	input := `%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: one 1
1 0 0 setrgbcolor
newpath 1 1 moveto 9 1 lineto 9 9 lineto 1 9 lineto closepath fill
showpage
%%Page: two 2
0 0 1 setrgbcolor
newpath 11 11 moveto 19 11 lineto 19 19 lineto 11 19 lineto closepath fill
showpage
%%EOF
`
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-o", output, "-format", "png", "-pages", "2", "-width", "20", "-height", "20", "-"}, strings.NewReader(input), &stdout, &stderr); err != nil { t.Fatalf("run() error = %v; stderr = %q", err, stderr.String()) }
	encoded, err := os.ReadFile(output); if err != nil { t.Fatal(err) }
	img, err := png.Decode(bytes.NewReader(encoded)); if err != nil { t.Fatal(err) }
	bluePixels, redPixels := 0, 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a == 0 { continue }
			if b > r && b > g { bluePixels++ }
			if r > g && r > b { redPixels++ }
		}
	}
	if bluePixels == 0 { t.Fatal("selected page output contains no blue pixels") }
	if redPixels != 0 { t.Fatalf("selected page output contains %d red pixels from unselected page one", redPixels) }
	if _, err := os.Stat(filepath.Join(dir, "selected-002.png")); !os.IsNotExist(err) { t.Fatalf("unexpected numbered output: %v", err) }
}

func TestRunSelectsRequestedPDFPage(t *testing.T) {
	dir := t.TempDir(); output := filepath.Join(dir, "selected.pdf")
	input := `%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: one 1
1 0 0 setrgbcolor 1 1 9 9 rectfill showpage
%%Page: two 2
0 0 1 setrgbcolor 11 11 19 19 rectfill showpage
%%EOF
`
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-o", output, "-pages", "2", "-"}, strings.NewReader(input), &stdout, &stderr); err != nil { t.Fatalf("run() error = %v; stderr = %q", err, stderr.String()) }
	encoded, err := os.ReadFile(output); if err != nil { t.Fatal(err) }
	pdf := string(encoded)
	if !strings.Contains(pdf, "/Count 1") || !strings.Contains(pdf, "0.000000 0.000000 1.000000 rg") { t.Fatalf("PDF does not contain selected page: %s", pdf) }
	if strings.Contains(pdf, "1.000000 0.000000 0.000000 rg") { t.Fatal("PDF contains unselected page-one content") }
}


func TestRunSelectedRasterPageAvoidsAllocatingUnselectedPageCanvas(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "selected.png")
	input := `%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 10 10
%%EndComments
%%Page: oversized 1
%%PageBoundingBox: 0 0 12000 12000
1 0 0 setrgbcolor 0 0 12000 12000 rectfill showpage
%%Page: distant 2
%%PageBoundingBox: 1000 1000 1010 1010
0 0 1 setrgbcolor 1000 1000 1010 1010 rectfill showpage
%%EOF
`
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-o", output, "-format", "png", "-pages", "2", "-"}, strings.NewReader(input), &stdout, &stderr); err != nil {
		t.Fatalf("run() selected page: %v; stderr=%q", err, stderr.String())
	}
	encoded, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != (image.Point{X: 10, Y: 10}) {
		t.Fatalf("selected page size=%v, want 10x10", got)
	}
	r, g, b, a := img.At(5, 5).RGBA()
	if a == 0 || b <= r || b <= g {
		t.Fatalf("selected page center is not opaque blue: rgba(%d,%d,%d,%d)", r, g, b, a)
	}
	if _, err := os.Stat(filepath.Join(dir, "selected-002.png")); !os.IsNotExist(err) {
		t.Fatalf("unexpected numbered output for one selected page: %v", err)
	}
}


func TestRunDescendingDSCPageSelectionPreservesExecutionOrderAcrossFormats(t *testing.T) {
	input := `%!PS-Adobe-3.0
%%Pages: 3
%%PageOrder: Descend
%%BoundingBox: 0 0 10 10
%%EndComments
%%Page: back-cover 3
1 0 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 8 scalefont setfont 1 2 moveto (A) show
showpage
%%Page: middle 2
0 1 0 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 8 scalefont setfont 1 2 moveto (B) show
showpage
%%Page: front-cover 1
0 0 1 setrgbcolor 1 1 8 8 rectfill
/Helvetica findfont 8 scalefont setfont 1 2 moveto (C) show
showpage
%%EOF
`

	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "selected."+format)
			var stdout, stderr bytes.Buffer
			args := []string{"-o", output, "-pages", "2,3", "-width", "10", "-height", "10", "-"}
			if err := run(args, strings.NewReader(input), &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %q", err, stderr.String())
			}

			if format == "pdf" {
				encoded, err := os.ReadFile(output)
				if err != nil {
					t.Fatalf("read PDF output: %v", err)
				}
				pdf := string(encoded)
				if strings.Count(pdf, "/Type /Page /Parent") != 2 ||
					!strings.Contains(pdf, "0.000000 1.000000 0.000000 rg") ||
					!strings.Contains(pdf, "0.000000 0.000000 1.000000 rg") ||
					strings.Contains(pdf, "1.000000 0.000000 0.000000 rg") {
					t.Fatalf("PDF does not contain only selected execution pages: %s", pdf)
				}
				return
			}

			for index, want := range []struct {
				name string
				r, g, b uint8
				text string
			}{
				{name: "002", r: 0, g: 255, b: 0, text: "B"},
				{name: "003", r: 0, g: 0, b: 255, text: "C"},
			} {
				path := filepath.Join(dir, "selected-"+want.name+"."+format)
				encoded, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read selected page %d output: %v", index+2, err)
				}
				switch format {
				case "png":
					img, err := png.Decode(bytes.NewReader(encoded))
					if err != nil {
						t.Fatalf("decode PNG page %d: %v", index+2, err)
					}
					got := color.RGBAModel.Convert(img.At(4, 4)).(color.RGBA)
					if got.G != want.g || got.B != want.b || got.R != want.r {
						t.Errorf("PNG page %d center = %+v; want RGB(%d,%d,%d)", index+2, got, want.r, want.g, want.b)
					}
				case "jpg":
					img, err := jpeg.Decode(bytes.NewReader(encoded))
					if err != nil {
						t.Fatalf("decode JPEG page %d: %v", index+2, err)
					}
					got := color.RGBAModel.Convert(img.At(4, 4)).(color.RGBA)
					if want.g == 255 && (got.G < 180 || got.R > 80 || got.B > 80) {
						t.Errorf("JPEG page %d center = %+v; want green", index+2, got)
					}
					if want.b == 255 && (got.B < 180 || got.R > 80 || got.G > 80) {
						t.Errorf("JPEG page %d center = %+v; want blue", index+2, got)
					}
				case "svg":
					if !strings.Contains(string(encoded), ">"+want.text+"</text>") {
						t.Errorf("SVG page %d lacks selected page text %q: %s", index+2, want.text, encoded)
					}
					if strings.Contains(string(encoded), ">A</text>") {
						t.Errorf("SVG page %d contains unselected first-page text: %s", index+2, encoded)
					}
				}
			}
		})
	}
}


func TestRunSelectsUndeclaredTrailingExecutionPageAcrossFormats(t *testing.T) {
	input := `%!PS-Adobe-3.0
%%Pages: 1
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: declared-one 1
1 0 0 setrgbcolor 0 0 20 20 rectfill
/Helvetica findfont 10 scalefont setfont 2 10 moveto (A) show
showpage
%%Page: declared-two 2
0 0 1 setrgbcolor 0 0 20 20 rectfill
/Courier findfont 10 scalefont setfont 2 10 moveto (B) show
showpage
0 1 0 setrgbcolor 0 0 20 20 rectfill
/Times-Roman findfont 10 scalefont setfont 2 10 moveto (C) show
%%EOF
`

	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "selected."+format)
			var stdout, stderr bytes.Buffer
			args := []string{"-o", output, "-pages", "3", "-width", "20", "-height", "20", "-"}
			if err := run(args, strings.NewReader(input), &stdout, &stderr); err != nil {
				t.Fatalf("run() rejected execution-delivered page 3: %v; stderr = %q", err, stderr.String())
			}
			encoded, err := os.ReadFile(output)
			if err != nil {
				t.Fatalf("read selected output: %v", err)
			}

			switch format {
			case "png":
				img, err := png.Decode(bytes.NewReader(encoded))
				if err != nil {
					t.Fatalf("decode PNG: %v", err)
				}
				green, red, blue := 0, 0, 0
				for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
					for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
						got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
						if got.G > got.R && got.G > got.B { green++ }
						if got.R > got.G && got.R > got.B { red++ }
						if got.B > got.R && got.B > got.G { blue++ }
					}
				}
				if green == 0 || red != 0 || blue != 0 {
					t.Fatalf("selected trailing PNG colors: green=%d red=%d blue=%d; want green only", green, red, blue)
				}
			case "jpg":
				img, err := jpeg.Decode(bytes.NewReader(encoded))
				if err != nil {
					t.Fatalf("decode JPEG: %v", err)
				}
				got := color.RGBAModel.Convert(img.At(10, 10)).(color.RGBA)
				if got.G < 180 || got.R > 80 || got.B > 80 {
					t.Fatalf("selected trailing JPEG center = %+v; want green", got)
				}
			case "svg":
				svg := string(encoded)
				if !strings.Contains(svg, ">C</text>") || strings.Contains(svg, ">A</text>") || strings.Contains(svg, ">B</text>") {
					t.Fatalf("selected trailing SVG does not isolate page C: %s", svg)
				}
			case "pdf":
				pdf := string(encoded)
				if strings.Count(pdf, "/Type /Page /Parent") != 1 ||
					!strings.Contains(pdf, "0.000000 1.000000 0.000000 rg") ||
					!strings.Contains(pdf, "<43> Tj") && !strings.Contains(pdf, "(C) Tj") ||
					strings.Contains(pdf, "1.000000 0.000000 0.000000 rg") ||
					strings.Contains(pdf, "0.000000 0.000000 1.000000 rg") {
					t.Fatalf("selected trailing PDF does not isolate green page C: %s", pdf)
				}
			}
		})
	}
}


func TestRunConvertsDOSSizedEPSContainerAcrossFormats(t *testing.T) {
	postScript := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 10 10
%%Pages: 1
%%EndComments
1 0 0 setrgbcolor 0 0 10 10 rectfill
showpage
`)
	wmfPreview := []byte("WMF-preview")
	tiffPreview := []byte("TIFF-preview")
	container := make([]byte, 30, 30+len(postScript)+len(wmfPreview)+len(tiffPreview))
	binary.LittleEndian.PutUint32(container[0:4], 0xC6D3D0C5)
	binary.LittleEndian.PutUint32(container[4:8], 30)
	binary.LittleEndian.PutUint32(container[8:12], uint32(len(postScript)))
	wmfOffset := uint32(30 + len(postScript))
	binary.LittleEndian.PutUint32(container[12:16], wmfOffset)
	binary.LittleEndian.PutUint32(container[16:20], uint32(len(wmfPreview)))
	tiffOffset := wmfOffset + uint32(len(wmfPreview))
	binary.LittleEndian.PutUint32(container[20:24], tiffOffset)
	binary.LittleEndian.PutUint32(container[24:28], uint32(len(tiffPreview)))
	for i := 0; i < 28; i += 2 {
		binary.BigEndian.PutUint16(container[28:30], binary.BigEndian.Uint16(container[28:30])^binary.BigEndian.Uint16(container[i:i+2]))
	}
	container = append(container, postScript...)
	container = append(container, wmfPreview...)
	container = append(container, tiffPreview...)

	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "source.eps")
			output := filepath.Join(dir, "converted."+format)
			if err := os.WriteFile(input, container, 0o600); err != nil {
				t.Fatalf("write DOS EPS fixture: %v", err)
			}
			var stdout, stderr bytes.Buffer
			if err := run([]string{"-o", output, "-width", "10", "-height", "10", input}, strings.NewReader(""), &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %q", err, stderr.String())
			}
			encoded, err := os.ReadFile(output)
			if err != nil {
				t.Fatalf("read converted output: %v", err)
			}
			switch format {
			case "png":
				img, err := png.Decode(bytes.NewReader(encoded))
				if err != nil {
					t.Fatalf("decode PNG: %v", err)
				}
				got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA)
				if got.R < 240 || got.G > 10 || got.B > 10 {
					t.Fatalf("PNG center = %+v; want red", got)
				}
			case "jpg":
				img, err := jpeg.Decode(bytes.NewReader(encoded))
				if err != nil {
					t.Fatalf("decode JPEG: %v", err)
				}
				got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA)
				if got.R < 180 || got.G > 80 || got.B > 80 {
					t.Fatalf("JPEG center = %+v; want red", got)
				}
			case "svg":
				if !strings.Contains(string(encoded), "<svg") || !strings.Contains(string(encoded), "fill=\"#ff0000\"") {
					t.Fatalf("SVG output does not contain the red EPS artwork: %s", encoded)
				}
			case "pdf":
				pdf := string(encoded)
				if !strings.Contains(pdf, "%PDF-") || strings.Count(pdf, "/Type /Page /Parent") != 1 ||
					!strings.Contains(pdf, "1.000000 0.000000 0.000000 rg") {
					t.Fatalf("PDF output does not contain the red EPS artwork: %s", pdf)
				}
			}
		})
	}
	// A preview range overlapping the embedded PostScript must be rejected
	// before any output is created, even when its header checksum is valid.
	invalid := append([]byte(nil), container...)
	binary.LittleEndian.PutUint32(invalid[12:16], 30)
	binary.LittleEndian.PutUint32(invalid[16:20], 4)
	binary.BigEndian.PutUint16(invalid[28:30], 0)
	for i := 0; i < 28; i += 2 {
		binary.BigEndian.PutUint16(invalid[28:30], binary.BigEndian.Uint16(invalid[28:30])^binary.BigEndian.Uint16(invalid[i:i+2]))
	}
	t.Run("reject-overlapping-preview", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "invalid.eps")
		output := filepath.Join(dir, "must-not-exist.png")
		if err := os.WriteFile(input, invalid, 0o600); err != nil {
			t.Fatalf("write invalid DOS EPS fixture: %v", err)
		}
		var stdout, stderr bytes.Buffer
		if err := run([]string{"-o", output, input}, strings.NewReader(""), &stdout, &stderr); err == nil {
			t.Fatal("run() accepted overlapping DOS EPS preview section")
		}
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatalf("invalid DOS EPS produced output; stat error = %v", err)
		}
	})

}
