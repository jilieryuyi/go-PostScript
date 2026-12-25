package document

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"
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
	if math.IsNaN(Box{}.Width()) { t.Fatal("unexpected NaN width") }
}

func makeDOSHeader(offset, length uint32, ps []byte) []byte {
	data := make([]byte, int(offset)+len(ps))
	binary.LittleEndian.PutUint32(data[0:4], dosEPSMagic)
	binary.LittleEndian.PutUint32(data[4:8], offset)
	binary.LittleEndian.PutUint32(data[8:12], length)
	copy(data[int(offset):], ps)
	return data
}
