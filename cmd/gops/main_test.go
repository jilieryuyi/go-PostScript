package main

import (
	"bytes"
	"encoding/xml"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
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


func TestReadInputEnforcesByteLimit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		limit    int64
		want     string
		wantErr  bool
	}{
		{name: "below limit", input: "abc", limit: 4, want: "abc"},
		{name: "exact limit", input: "abcd", limit: 4, want: "abcd"},
		{name: "over limit", input: "abcde", limit: 4, wantErr: true},
		{name: "unlimited", input: "abcde", limit: 0, want: "abcde"},
		{name: "negative limit", input: "abc", limit: -1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readInput(strings.NewReader(tt.input), tt.limit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("readInput() error = %v, wantErr %t", err, tt.wantErr)
			}
			if !tt.wantErr && string(got) != tt.want {
				t.Fatalf("readInput() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunRejectsInputAboveConfiguredLimit(t *testing.T) {
	for _, source := range []string{"stdin", "file"} {
		t.Run(source, func(t *testing.T) {
			dir := t.TempDir()
			input := cliEPSFixture + "% extra bytes beyond the configured cap\n"
			inputPath := "-"
			stdin := strings.NewReader(input)
			if source == "file" {
				inputPath = filepath.Join(dir, "input.eps")
				if err := os.WriteFile(inputPath, []byte(input), 0600); err != nil {
					t.Fatal(err)
				}
			}
			output := filepath.Join(dir, "output.png")
			var stdout, stderr bytes.Buffer
			err := run([]string{"-o", output, "-max-input-bytes", strconv.Itoa(len(cliEPSFixture)), inputPath}, stdin, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), "-max-input-bytes") {
				t.Fatalf("run() error = %v, want input-size-limit error", err)
			}
			if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
				t.Fatalf("output exists after rejected input: %v", statErr)
			}
		})
	}
}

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


func TestRunSelectsOriginalPageNumbersAcrossOutputBackends(t *testing.T) {
	dir := t.TempDir()
	input := `%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 20 20
%%EndComments
%%Page: one 1
1 0 0 setrgbcolor 1 1 9 9 rectfill showpage
%%Page: two 2
0 0 1 setrgbcolor 1 1 9 9 rectfill showpage
%%Page: three 3
0 1 0 setrgbcolor 1 1 9 9 rectfill showpage
%%EOF
`
	for _, format := range []string{"png", "jpg", "svg"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "selected."+format)
			var stdout, stderr bytes.Buffer
			args := []string{"-o", output, "-format", format, "-pages", "3,1", "-width", "20", "-height", "20", "-"}
			if err := run(args, strings.NewReader(input), &stdout, &stderr); err != nil {
				t.Fatalf("run() error = %v; stderr = %q", err, stderr.String())
			}
			for _, page := range []int{1, 3} {
				path := pageOutputPath(output, page)
				if _, err := os.Stat(path); err != nil { t.Fatalf("expected selected page output %q: %v", path, err) }
			}
			if _, err := os.Stat(pageOutputPath(output, 2)); !os.IsNotExist(err) {
				t.Fatalf("unselected page output unexpectedly exists: %v", err)
			}
		})
	}
}

func TestRunEnforcesConfiguredMaxPixelsAcrossOutputBackends(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.eps")
	if err := os.WriteFile(input, []byte(cliEPSFixture), 0600); err != nil {
		t.Fatal(err)
	}

	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "output."+format)
			var stdout, stderr bytes.Buffer
			err := run([]string{
				"-o", output, "-format", format,
				"-width", "20", "-height", "20", "-max-pixels", "100", input,
			}, strings.NewReader(""), &stdout, &stderr)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "pixel") {
				t.Fatalf("run() error = %v, want raster pixel-limit error; stderr = %q", err, stderr.String())
			}
			if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
				t.Fatalf("output exists after pixel-limit rejection: %v", statErr)
			}
		})
	}
}

func TestRunEnforcesConfiguredMaxPagesAcrossOutputBackends(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "multi-page.ps")
	source := `%!PS-Adobe-3.0
%%BoundingBox: 0 0 8 8
1 0 0 setrgbcolor 1 1 7 7 rectfill showpage
0 0 1 setrgbcolor 1 1 7 7 rectfill showpage
0 1 0 setrgbcolor 1 1 7 7 rectfill showpage
`
	if err := os.WriteFile(input, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}

	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "limited."+format)
			var stdout, stderr bytes.Buffer
			err := run([]string{"-o", output, "-format", format, "-max-pages", "2", input},
				strings.NewReader(""), &stdout, &stderr)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "page count") {
				t.Fatalf("run() error = %v, want page-limit error; stderr = %q", err, stderr.String())
			}
			if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
				t.Fatalf("output exists after page-limit rejection: %v", statErr)
			}
		})
	}
}

func TestRunEnforcesMaxOutputBytesAcrossBackends(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.eps")
	if err := os.WriteFile(input, []byte(cliEPSFixture), 0600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"png", "jpg", "svg", "pdf"} {
		t.Run(format, func(t *testing.T) {
			output := filepath.Join(dir, "limited."+format)
			var stdout, stderr bytes.Buffer
			err := run([]string{"-o", output, "-format", format, "-max-output-bytes", "1", input},
				strings.NewReader(""), &stdout, &stderr)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "output exceeds") {
				t.Fatalf("run() error = %v, want output-size error; stderr = %q", err, stderr.String())
			}
			if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
				t.Fatalf("output exists after output-size rejection: %v", statErr)
			}
		})
	}
}

func TestRunRejectsNegativeMaxOutputBytes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-o", "unused.png", "-max-output-bytes", "-1", "-"},
		strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "cannot be negative") {
		t.Fatalf("run() error = %v, want negative output-size error", err)
	}
}

func TestRunRejectsNegativeMaxPages(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-o", "unused.png", "-max-pages", "-1", "-"},
		strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "cannot be negative") {
		t.Fatalf("run() error = %v, want negative page-limit error", err)
	}
}

func TestRunRejectsNegativeMaxPixels(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-o", "unused.png", "-max-pixels", "-1", "-"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "cannot be negative") {
		t.Fatalf("run() error = %v, want negative pixel-limit error", err)
	}
}
