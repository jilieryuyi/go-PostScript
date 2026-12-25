package document

import (
	"encoding/binary"
	"errors"
	"os"
	"testing"
	"strings"
)

func TestDetect(t *testing.T) {
	tests := []struct{name string; source string; want Format}{
		{"postscript", "%!PS-Adobe-3.0\nshowpage\n", FormatPostScript},
		{"eps", "%!PS-Adobe-3.0 EPSF-3.0\n", FormatEPS},
		{"not postscript", "not a document", FormatUnknown},
		{"postscript marker in body", "text\n%!PS-Adobe-3.0", FormatUnknown},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		if got := Detect([]byte(tt.source)); got != tt.want { t.Fatalf("Detect() = %v, want %v", got, tt.want) }
	}) }
}

func TestParseDSCMetadataAndBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: (atend)\n%%HiResBoundingBox: 0.25 1.5 99.75 100.5\n%%Pages: (atend)\n%%Title: sample\n%%Creator: test suite\n%%LanguageLevel: 2\n%%PageOrder: Ascend\n%%Trailer\n%%BoundingBox: 0 1 100 101\n%%Pages: 2\n")
	info, err := Parse(source)
	if err != nil { t.Fatal(err) }
	if info.Format != FormatEPS || info.Pages != 2 || info.Title != "sample" || info.Creator != "test suite" || info.LanguageLevel != 2 || info.PageOrder != "Ascend" { t.Fatalf("unexpected metadata: %+v", info) }
	if info.BoundingBox == nil || *info.BoundingBox != (Box{0,1,100,101}) { t.Fatalf("BoundingBox = %+v", info.BoundingBox) }
	want := Box{0.25,1.5,99.75,100.5}
	got, ok := info.PageBounds()
	if !ok || got != want { t.Fatalf("PageBounds() = %+v, %v; want %+v, true", got, ok, want) }
	if got.Width() != 99.5 || got.Height() != 99 { t.Fatalf("dimensions = %v x %v", got.Width(), got.Height()) }
}

func TestParsePostScriptWithoutDSC(t *testing.T) {
	info, err := Parse([]byte("%!PS\nnewpath 0 0 moveto 1 1 lineto stroke\n"))
	if err != nil { t.Fatal(err) }
	if info.Format != FormatPostScript || info.Pages != 0 { t.Fatalf("unexpected info: %+v", info) }
	if _, ok := info.PageBounds(); ok { t.Fatal("unexpected page bounds") }
}

func TestParseRejectsInvalidInputs(t *testing.T) {
	tests := []struct{name string; source []byte; want error}{
		{"unknown", []byte("hello"), ErrUnknownFormat},
		{"truncated binary header", []byte{0xC5,0xD0,0xD3,0xC6}, ErrInvalidEPSHeader},
		{"invalid binary offset", makeDOSHeader(30, 100, []byte("%!PS")), ErrInvalidEPSHeader},
		{"invalid DSC box", []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 NaN 10\n"), ErrInvalidDSC},
		{"fractional integer box", []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0.5 0 10 10\n"), ErrInvalidDSC},
		{"inverted box", []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 -1 10\n"), ErrInvalidDSC},
		{"invalid pages", []byte("%!PS\n%%Pages: -1\n"), ErrInvalidDSC},
		{"invalid language level", []byte("%!PS\n%%LanguageLevel: 4\n"), ErrInvalidDSC},
	}
	for _, tt := range tests { t.Run(tt.name, func(t *testing.T) {
		_, err := Parse(tt.source)
		if !errors.Is(err, tt.want) { t.Fatalf("Parse() error = %v, want errors.Is(_, %v)", err, tt.want) }
	}) }
}

func TestParseDOSBinaryEPS(t *testing.T) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 1 2 30 40\n")
	data := makeDOSHeader(30, uint32(len(ps)), ps)
	info, err := Parse(data)
	if err != nil { t.Fatal(err) }
	if info.Format != FormatEPS || info.PSOffset != 30 || info.PSLength != uint32(len(ps)) { t.Fatalf("unexpected binary EPS info: %+v", info) }
	if got, ok := info.PageBounds(); !ok || got != (Box{1,2,30,40}) { t.Fatalf("PageBounds() = %+v, %v", got, ok) }
}

func TestParseBoxRejectsNonFiniteAndOverflow(t *testing.T) {
	for _, value := range []string{"0 0 NaN 1", "0 0 +Inf 1", "0 0 1e999 1"} {
		if _, _, err := parseBox(value, true); err == nil { t.Errorf("parseBox(%q) unexpectedly succeeded", value) }
	}
	if _, _, err := parseBox("0 0 1.5 2", false); err == nil { t.Fatal("integer BoundingBox accepted fractional coordinate") }
	if _, _, err := parseBox("0 0 1 2", true); err != nil { t.Fatal(err) }
	if _, _, err := parseBox("(atend)", true); err != nil { t.Fatal(err) }
	if _, _, err := parseBox("0 0 1", true); err == nil { t.Fatal("short box accepted") }
	if _, _, err := parseBox("0 0 2 1", true); err != nil { t.Fatal(err) }
}

func makeDOSHeader(offset, length uint32, ps []byte) []byte {
	data := make([]byte, int(offset)+len(ps))
	binary.LittleEndian.PutUint32(data[0:4], dosEPSMagic)
	binary.LittleEndian.PutUint32(data[4:8], offset)
	binary.LittleEndian.PutUint32(data[8:12], length)
	copy(data[int(offset):], ps)
	return data
}

func TestExtractPostScript(t *testing.T) {
	ascii := []byte("%!PS-Adobe-3.0 EPSF-3.0\\n%%BoundingBox: 0 0 1 1\\n")
	got, err := ExtractPostScript(ascii)
	if err != nil { t.Fatal(err) }
	if string(got) != string(ascii) { t.Fatalf("ASCII source extraction = %q", got) }

	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\\n")
	binaryEPS := makeDOSHeader(30, uint32(len(ps)), ps)
	got, err = ExtractPostScript(binaryEPS)
	if err != nil { t.Fatal(err) }
	if string(got) != string(ps) { t.Fatalf("DOS EPS source extraction = %q", got) }

	if _, err := ExtractPostScript([]byte("not PostScript")); !errors.Is(err, ErrUnknownFormat) {
		t.Fatalf("unknown source error = %v", err)
	}
	if _, err := ExtractPostScript([]byte{0xC5,0xD0,0xD3,0xC6}); !errors.Is(err, ErrInvalidEPSHeader) {
		t.Fatalf("truncated DOS EPS error = %v", err)
	}
}

func TestParseRepositoryEPSFixture(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/test-simple.eps")
	if err != nil { t.Fatal(err) }
	info, err := Parse(source)
	if err != nil { t.Fatal(err) }
	if info.Format != FormatEPS { t.Fatalf("fixture format = %v", info.Format) }
	if got, ok := info.PageBounds(); !ok || got != (Box{0,0,100,100}) {
		t.Fatalf("fixture bounds = %+v, %v", got, ok)
	}
	if info.Title != "Simple epstopdf test" { t.Fatalf("fixture title = %q", info.Title) }
}

func TestLoadProgramASCII(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\\n%%BoundingBox: 0 0 100 100\\n1 2 add\\n")
	info, program, err := LoadProgram(source)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != FormatPostScript {
		t.Fatalf("format = %v, want PostScript", info.Format)
	}
	if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 100}) {
		t.Fatalf("page bounds = %+v, %v", got, ok)
	}
	if program == nil || len(program.Objects) != 3 {
		t.Fatalf("object program = %+v, want three top-level objects", program)
	}
}

func TestLoadProgramDOSBinaryEPS(t *testing.T) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\\n%%BoundingBox: 2 3 40 50\\nnewpath\\n")
	data := makeDOSHeader(30, uint32(len(ps)), ps)
	info, program, err := LoadProgram(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != FormatEPS || info.PSOffset != 30 || info.PSLength != uint32(len(ps)) {
		t.Fatalf("document info = %+v", info)
	}
	if program == nil || len(program.Objects) != 1 {
		t.Fatalf("object program = %+v, want one top-level object", program)
	}
}

func TestLoadProgramRejectsMalformedPostScript(t *testing.T) {
	_, program, err := LoadProgram([]byte("%!PS\\n[ 1 2\\n"))
	if err == nil {
		t.Fatal("LoadProgram() unexpectedly accepted an unterminated array")
	}
	if program != nil {
		t.Fatalf("program = %+v, want nil on parse error", program)
	}
	if !strings.Contains(err.Error(), "parse PostScript source") {
		t.Fatalf("error = %v, want parse-stage context", err)
	}
}
