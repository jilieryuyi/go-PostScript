package document

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"strconv"
	"strings"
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


func TestParseDSCPageBoundingBoxes(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n" +
		"%%BoundingBox: 0 0 200 200\n" +
		"%%Page: (front cover) 1\n" +
		"%%PageBoundingBox: 10 20 110 70\n" +
		"%%PageHiResBoundingBox: 10.25 20.5 110.75 70.125\n" +
		"showpage\n" +
		"%%Page: 2 2\n" +
		"%%PageBoundingBox: 0 0 80 120\n" +
		"showpage\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if info.Pages != 2 || len(info.PageDetails) != 2 {
		t.Fatalf("page metadata count = Pages:%d details:%d, want 2", info.Pages, len(info.PageDetails))
	}
	first := info.PageDetails[0]
	if first.Label != "(front cover)" || first.Ordinal != 1 {
		t.Fatalf("first page identity = %+v, want label (front cover), ordinal 1", first)
	}
	if first.BoundingBox == nil || *first.BoundingBox != (Box{10, 20, 110, 70}) {
		t.Fatalf("first page BoundingBox = %+v", first.BoundingBox)
	}
	if first.HiResBoundingBox == nil || *first.HiResBoundingBox != (Box{10.25, 20.5, 110.75, 70.125}) {
		t.Fatalf("first page HiResBoundingBox = %+v", first.HiResBoundingBox)
	}
	if got, ok := first.Bounds(); !ok || got != (Box{10.25, 20.5, 110.75, 70.125}) {
		t.Fatalf("first page Bounds() = %+v, %v; want high-resolution bounds", got, ok)
	}
	second := info.PageDetails[1]
	if second.Label != "2" || second.Ordinal != 2 {
		t.Fatalf("second page identity = %+v, want label 2, ordinal 2", second)
	}
	if second.BoundingBox == nil || *second.BoundingBox != (Box{0, 0, 80, 120}) {
		t.Fatalf("second page BoundingBox = %+v", second.BoundingBox)
	}
	if second.HiResBoundingBox != nil {
		t.Fatalf("second page unexpectedly has HiResBoundingBox: %+v", second.HiResBoundingBox)
	}
}

func TestParseDSCRejectsConflictingBoundingBoxes(t *testing.T) {
	for _, source := range []string{
		"%!PS\n%%BoundingBox: 0 0 10 10\n%%BoundingBox: 0 0 20 20\n",
		"%!PS\n%%HiResBoundingBox: 0 0 10.5 10.5\n%%HiResBoundingBox: 0 0 20.5 20.5\n",
		"%!PS\n%%Page: one 1\n%%PageBoundingBox: 0 0 10 10\n%%PageBoundingBox: 0 0 20 20\n",
		"%!PS\n%%Page: one 1\n%%PageHiResBoundingBox: 0 0 10.5 10.5\n%%PageHiResBoundingBox: 0 0 20.5 20.5\n",
	} {
		if _, err := Parse([]byte(source)); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidDSC", source, err)
		}
	}
}

func TestParseDSCAtEndBoundingBoxesAcceptTrailerValues(t *testing.T) {
	source := []byte("%!PS\n%%BoundingBox: (atend)\n%%HiResBoundingBox: (atend)\n%%Page: one 1\n%%PageBoundingBox: (atend)\n%%PageHiResBoundingBox: (atend)\n%%Trailer\n%%BoundingBox: 0 0 10 10\n%%HiResBoundingBox: 0 0 10.5 10.5\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if info.BoundingBox == nil || *info.BoundingBox != (Box{0, 0, 10, 10}) {
		t.Fatalf("BoundingBox = %+v, want trailer value", info.BoundingBox)
	}
	if info.HiResBoundingBox == nil || *info.HiResBoundingBox != (Box{0, 0, 10.5, 10.5}) {
		t.Fatalf("HiResBoundingBox = %+v, want trailer value", info.HiResBoundingBox)
	}
}

func TestParseDSCRejectsDuplicatePageOrdinals(t *testing.T) {
	for _, source := range []string{
		"%!PS\n%%Page: front 1\n%%Page: back 1\n",
		"%!PS\n%%Page: front 2\n%%Page: back 2\n",
	} {
		if _, err := Parse([]byte(source)); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidDSC", source, err)
		}
	}
}

func TestParseDSCAcceptsDistinctNonSequentialPageOrdinals(t *testing.T) {
	source := []byte("%!PS\n%%Page: first 3\n%%Page: second 1\n%%Page: third 2\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{3, 1, 2}
	if len(info.PageDetails) != len(want) {
		t.Fatalf("page details = %d, want %d", len(info.PageDetails), len(want))
	}
	for i, ordinal := range want {
		if info.PageDetails[i].Ordinal != ordinal {
			t.Errorf("page %d ordinal = %d, want %d", i, info.PageDetails[i].Ordinal, ordinal)
		}
	}
}

func TestParseDSCIgnoresPageBoundsInTrailer(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 1\n" +
		"%%Page: only 1\n" +
		"%%PageBoundingBox: 1 2 30 40\n" +
		"%%PageHiResBoundingBox: 1.5 2.5 30.5 40.5\n" +
		"showpage\n" +
		"%%Trailer\n" +
		"%%PageBoundingBox: 100 200 300 400\n" +
		"%%PageHiResBoundingBox: 100.5 200.5 300.5 400.5\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	page := info.PageDetails[0]
	if page.BoundingBox == nil || *page.BoundingBox != (Box{1, 2, 30, 40}) {
		t.Fatalf("page BoundingBox = %+v, want page-section bounds", page.BoundingBox)
	}
	if page.HiResBoundingBox == nil || *page.HiResBoundingBox != (Box{1.5, 2.5, 30.5, 40.5}) {
		t.Fatalf("page HiResBoundingBox = %+v, want page-section bounds", page.HiResBoundingBox)
	}
}

func TestParseDSCPageOrderValidation(t *testing.T) {
	tests := []struct {
		name string
		declarations string
		want string
		wantErr bool
	}{
		{name: "ascending", declarations: "%%PageOrder: Ascend\n", want: "Ascend"},
		{name: "descending", declarations: "%%PageOrder: Descend\n", want: "Descend"},
		{name: "special", declarations: "%%PageOrder: Special\n", want: "Special"},
		{name: "matching duplicate", declarations: "%%PageOrder: Ascend\n%%PageOrder: Ascend\n", want: "Ascend"},
		{name: "conflicting duplicate", declarations: "%%PageOrder: Ascend\n%%PageOrder: Descend\n", wantErr: true},
		{name: "empty", declarations: "%%PageOrder: \n", wantErr: true},
		{name: "unknown", declarations: "%%PageOrder: Random\n", wantErr: true},
		{name: "wrong case", declarations: "%%PageOrder: ascend\n", wantErr: true},
		{name: "extra token", declarations: "%%PageOrder: Ascend Descend\n", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			info, err := Parse([]byte("%!PS-Adobe-3.0\n" + tc.declarations))
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidDSC) {
					t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if info.PageOrder != tc.want {
				t.Fatalf("PageOrder = %q, want %q", info.PageOrder, tc.want)
			}
		})
	}
}

func TestParseDSCPagesRejectsMalformedCounts(t *testing.T) {
	for _, value := range []string{"", "1 extra", "1.5", "-1", "NaN", "two"} {
		t.Run("pages_"+strconv.Quote(value), func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0\n%%Pages: " + value + "\n")
			if _, err := Parse(source); !errors.Is(err, ErrInvalidDSC) {
				t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
			}
		})
	}
}

func TestParseDSCPagesAtEndAndExplicitZero(t *testing.T) {
	for _, tc := range []struct {
		name string
		source string
		want int
	}{
		{
			name: "atend trailer count",
			source: "%!PS-Adobe-3.0\n%%Pages: (atend)\n%%Page: one 1\n%%Page: two 2\n%%Trailer\n%%Pages: 2\n",
			want: 2,
		},
		{
			name: "atend inferred from page sections",
			source: "%!PS-Adobe-3.0\n%%Pages: (atend)\n%%Page: one 1\n%%Page: two 2\n",
			want: 2,
		},
		{
			name: "explicit zero is not treated as missing",
			source: "%!PS-Adobe-3.0\n%%Pages: 0\n%%Page: one 1\n",
			want: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info, err := Parse([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			if info.Pages != tc.want {
				t.Fatalf("Pages = %d, want %d", info.Pages, tc.want)
			}
		})
	}
}

func TestParseDSCPagesRejectsConflictingDeclarations(t *testing.T) {
	for _, tc := range []struct {
		name string
		source string
		wantErr bool
	}{
		{
			name: "matching duplicate counts",
			source: "%!PS-Adobe-3.0\n%%Pages: 2\n%%Pages: 2\n",
		},
		{
			name: "conflicting duplicate counts",
			source: "%!PS-Adobe-3.0\n%%Pages: 2\n%%Pages: 3\n",
			wantErr: true,
		},
		{
			name: "conflicting trailer after atend",
			source: "%!PS-Adobe-3.0\n%%Pages: (atend)\n%%Pages: 2\n%%Trailer\n%%Pages: 3\n",
			wantErr: true,
		},
		{
			name: "matching trailer after atend",
			source: "%!PS-Adobe-3.0\n%%Pages: (atend)\n%%Pages: 2\n%%Trailer\n%%Pages: 2\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.source))
			if tc.wantErr && !errors.Is(err, ErrInvalidDSC) {
				t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("Parse() error = %v, want nil", err)
			}
		})
	}
}

func TestParseDSCPageMetadataRejectsInvalidOrdinalAndBounds(t *testing.T) {
	for _, source := range []string{
		"%!PS\n%%Page: only-label\n",
		"%!PS\n%%Page: page 0\n",
		"%!PS\n%%Page: page nope\n",
		"%!PS\n%%Page: page 1\n%%PageBoundingBox: 0 0 NaN 10\n",
		"%!PS\n%%Page: page 1\n%%PageHiResBoundingBox: 0 0 10 +Inf\n",
	} {
		if _, err := Parse([]byte(source)); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidDSC", source, err)
		}
	}
}


func TestParseMultiPageFixturePageIdentity(t *testing.T) {
	source, err := os.ReadFile("../testdata/postscript/multipage.ps")
	if err != nil {
		t.Fatalf("read multi-page fixture: %v", err)
	}
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.PageDetails) != 2 {
		t.Fatalf("parsed page details = %d, want 2", len(info.PageDetails))
	}
	for index, page := range info.PageDetails {
		want := index + 1
		if page.Ordinal != want || page.Label != strconv.Itoa(want) {
			t.Errorf("page %d identity = label %q ordinal %d; want label %q ordinal %d", index+1, page.Label, page.Ordinal, strconv.Itoa(want), want)
		}
	}
}


func TestPageBoundsAtAndRasterDimensionsAt(t *testing.T) {
	documentBounds := Box{LLX: 0, LLY: 0, URX: 200, URY: 200}
	pageOneBounds := Box{LLX: 10, LLY: 20, URX: 110, URY: 70}
	pageOneHiRes := Box{LLX: 10.25, LLY: 20.5, URX: 110.75, URY: 70.125}
	pageTwoBounds := Box{LLX: 0, LLY: 0, URX: 80, URY: 120}
	info := Info{
		BoundingBox: &documentBounds,
		PageDetails: []Page{
			{Ordinal: 1, BoundingBox: &pageOneBounds, HiResBoundingBox: &pageOneHiRes},
			{Ordinal: 2, BoundingBox: &pageTwoBounds},
			{Ordinal: 3},
		},
	}
	for index, want := range []Box{pageOneHiRes, pageTwoBounds, documentBounds} {
		got, ok := info.PageBoundsAt(index)
		if !ok || got != want {
			t.Errorf("PageBoundsAt(%d) = %+v, %v; want %+v, true", index, got, ok, want)
		}
	}
	for _, index := range []int{-1, 3} {
		if _, ok := info.PageBoundsAt(index); ok {
			t.Errorf("PageBoundsAt(%d) unexpectedly succeeded", index)
		}
	}
	if got, err := info.RasterDimensionsAt(0, 72, 0, 0); err != nil || got != (RasterSize{Width: 101, Height: 50}) {
		t.Errorf("RasterDimensionsAt page 1 = %+v, %v; want 101x50", got, err)
	}
	if got, err := info.RasterDimensionsAt(1, 72, 0, 0); err != nil || got != (RasterSize{Width: 80, Height: 120}) {
		t.Errorf("RasterDimensionsAt page 2 = %+v, %v; want 80x120", got, err)
	}
	if got, err := info.RasterDimensionsAt(1, 72, 40, 0); err != nil || got != (RasterSize{Width: 40, Height: 60}) {
		t.Errorf("RasterDimensionsAt width-only = %+v, %v; want 40x60", got, err)
	}
	if got, err := info.RasterDimensionsAt(2, 72, 30, 20); err != nil || got != (RasterSize{Width: 30, Height: 20}) {
		t.Errorf("RasterDimensionsAt explicit size = %+v, %v; want 30x20", got, err)
	}
}

func TestPageBoundsAtFallsBackToDocumentHiResBounds(t *testing.T) {
	documentBounds := Box{LLX: 0, LLY: 0, URX: 100, URY: 100}
	documentHiRes := Box{LLX: 0.25, LLY: 1.5, URX: 100.75, URY: 80.5}
	pageBounds := Box{LLX: 10, LLY: 20, URX: 40, URY: 60}
	info := Info{
		BoundingBox:     &documentBounds,
		HiResBoundingBox: &documentHiRes,
		PageDetails: []Page{
			{Ordinal: 1},
			{Ordinal: 2, BoundingBox: &pageBounds},
		},
	}

	if got, ok := info.PageBoundsAt(0); !ok || got != documentHiRes {
		t.Fatalf("PageBoundsAt(0) = %+v, %v; want document HiResBoundingBox %+v", got, ok, documentHiRes)
	}
	if got, err := info.RasterDimensionsAt(0, 72, 0, 0); err != nil || got != (RasterSize{Width: 101, Height: 79}) {
		t.Errorf("RasterDimensionsAt(0) = %+v, %v; want 101x79 from document HiResBoundingBox", got, err)
	}
	if got, ok := info.PageBoundsAt(1); !ok || got != pageBounds {
		t.Fatalf("PageBoundsAt(1) = %+v, %v; want page-local integer bounds %+v", got, ok, pageBounds)
	}
}

func TestPageBoundsAtFallsBackToDocumentBoundsWithoutPageDSC(t *testing.T) {
	bounds := Box{LLX: 2, LLY: 3, URX: 42, URY: 33}
	info := Info{BoundingBox: &bounds}
	if got, ok := info.PageBoundsAt(0); !ok || got != bounds {
		t.Fatalf("PageBoundsAt(0) = %+v, %v; want document bounds", got, ok)
	}
	if _, ok := info.PageBoundsAt(1); ok {
		t.Fatal("PageBoundsAt(1) unexpectedly succeeded for single-page metadata")
	}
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

func TestRasterDimensions(t *testing.T) {
	info := Info{HiResBoundingBox: &Box{LLX: 10, LLY: 20, URX: 110, URY: 220}}
	tests := []struct {
		name string
		dpi float64
		width, height int
		want RasterSize
	}{
		{name: "default dpi", want: RasterSize{Width: 100, Height: 200}},
		{name: "high resolution", dpi: 144, want: RasterSize{Width: 200, Height: 400}},
		{name: "explicit dimensions", dpi: 300, width: 640, height: 480, want: RasterSize{Width: 640, Height: 480}},
		{name: "width preserves aspect ratio", width: 50, want: RasterSize{Width: 50, Height: 100}},
		{name: "height preserves aspect ratio", height: 50, want: RasterSize{Width: 25, Height: 50}},
		{name: "subpixel inferred dimension rounds up", height: 1, want: RasterSize{Width: 1, Height: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := info.RasterDimensions(tt.dpi, tt.width, tt.height)
			if err != nil { t.Fatal(err) }
			if got != tt.want { t.Fatalf("RasterDimensions() = %+v, want %+v", got, tt.want) }
		})
	}
}

func TestRasterDimensionsRejectInvalidOptions(t *testing.T) {
	info := Info{BoundingBox: &Box{LLX: 0, LLY: 0, URX: 10, URY: 10}}
	for _, tt := range []struct{name string; dpi float64; width, height int}{
		{name: "negative dpi", dpi: -1},
		{name: "nan dpi", dpi: math.NaN()},
		{name: "infinite dpi", dpi: math.Inf(1)},
		{name: "negative width", width: -1, height: 10},
		{name: "negative height", width: 10, height: -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := info.RasterDimensions(tt.dpi, tt.width, tt.height); !errors.Is(err, ErrInvalidRasterOptions) {
				t.Fatalf("error = %v, want ErrInvalidRasterOptions", err)
			}
		})
	}
	if _, err := (Info{}).RasterDimensions(72, 0, 0); !errors.Is(err, ErrMissingPageBounds) {
		t.Fatalf("missing bounds error = %v, want ErrMissingPageBounds", err)
	}
	if _, err := (Info{BoundingBox: &Box{0, 0, 0, 10}}).RasterDimensions(72, 0, 10); !errors.Is(err, ErrInvalidRasterOptions) {
		t.Fatalf("zero-width bounds error = %v, want ErrInvalidRasterOptions", err)
	}
	if _, err := info.RasterDimensions(math.MaxFloat64, 0, 0); !errors.Is(err, ErrInvalidRasterOptions) {
		t.Fatalf("overflow error = %v, want ErrInvalidRasterOptions", err)
	}
}

func TestParseDSCIgnoresBeginBinaryPayload(t *testing.T) {
	payload := []byte("%%BoundingBox: 900 900 999 999\n%%LanguageLevel: 99\n")
	source := append([]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 80\n%%BeginBinary: "+strconv.Itoa(len(payload))+"\n"), payload...)
	source = append(source, []byte("\n%%Title: after binary data\n")...)
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
		t.Fatalf("PageBounds() = %+v, %v; binary payload must not override DSC bounds", got, ok)
	}
	if info.LanguageLevel != 0 {
		t.Fatalf("LanguageLevel = %d; binary payload must not be parsed as DSC", info.LanguageLevel)
	}
	if info.Title != "after binary data" {
		t.Fatalf("Title = %q, want metadata after binary payload", info.Title)
	}
}

func TestParseDSCRejectsInvalidBeginBinaryLength(t *testing.T) {
	for _, value := range []string{"-1", "not-a-number", "999"} {
		source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BeginBinary: " + value + "\nabc")
		if _, err := Parse(source); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse(BeginBinary %q) error = %v, want ErrInvalidDSC", value, err)
		}
	}
}

func TestParseDSCIgnoresBeginDataPayload(t *testing.T) {
	tests := []struct {
		name string
		declaration string
		payload string
	}{
		{"binary bytes", "%%BeginData: 51 Binary Bytes", "%%BoundingBox: 900 900 999 999\n%%LanguageLevel: 99\n"},
		{"ascii lines", "%%BeginData: 2 ASCII Lines", "%%BoundingBox: 900 900 999 999\n%%LanguageLevel: 99\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 80\n" + tt.declaration + "\n" + tt.payload + "%%Title: after data\n")
			if tt.name == "binary bytes" {
				source = []byte(strings.Replace(string(source), "51 Binary", strconv.Itoa(len(tt.payload))+" Binary", 1))
			}
			info, err := Parse(source)
			if err != nil { t.Fatal(err) }
			if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
				t.Fatalf("PageBounds() = %+v, %v; data payload must not override DSC bounds", got, ok)
			}
			if info.LanguageLevel != 0 { t.Fatalf("LanguageLevel = %d; data payload parsed as DSC", info.LanguageLevel) }
			if info.Title != "after data" { t.Fatalf("Title = %q, want metadata after data", info.Title) }
		})
	}
}

func TestParseDSCLineEndings(t *testing.T) {
	for _, ending := range []struct {
		name string
		value string
	}{
		{"LF", "\n"},
		{"CR", "\r"},
		{"CRLF", "\r\n"},
	} {
		t.Run(ending.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0" + ending.value +
				"%%BoundingBox: 0 0 100 80" + ending.value +
				"%%BeginData: 2 ASCII Lines" + ending.value +
				"%%BoundingBox: 900 900 999 999" + ending.value +
				"%%LanguageLevel: 99" + ending.value +
				"%%Title: after data" + ending.value)
			info, err := Parse(source)
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
				t.Fatalf("PageBounds() = %+v, %v; data payload must be skipped", got, ok)
			}
			if info.Title != "after data" {
				t.Fatalf("Title = %q, want metadata after data", info.Title)
			}
		})
	}
}

func TestParseDSCBytePayloadBoundariesAcrossLineEndings(t *testing.T) {
	payload := "%%BoundingBox: 900 900 999 999\r\n%%LanguageLevel: 99\n"
	for _, ending := range []struct {
		name string
		value string
	}{
		{"LF", "\n"},
		{"CR", "\r"},
		{"CRLF", "\r\n"},
	} {
		for _, directive := range []string{"BeginBinary", "BeginData: " + strconv.Itoa(len(payload)) + " Binary Bytes"} {
			name := ending.name + "/" + strings.Split(directive, ":")[0]
			t.Run(name, func(t *testing.T) {
				declaration := "%%" + directive
				if !strings.HasPrefix(directive, "BeginData:") {
					declaration += ": " + strconv.Itoa(len(payload))
				}
				source := []byte("%!PS-Adobe-3.0 EPSF-3.0" + ending.value +
					"%%BoundingBox: 0 0 100 80" + ending.value +
					declaration + ending.value + payload +
					"%%Title: after bytes" + ending.value)
				info, err := Parse(source)
				if err != nil {
					t.Fatal(err)
				}
				if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
					t.Fatalf("PageBounds() = %+v, %v; byte payload must be skipped", got, ok)
				}
				if info.Title != "after bytes" {
					t.Fatalf("Title = %q, want metadata after byte payload", info.Title)
				}
			})
		}
	}
}

func TestParseDSCBytePayloadCountBoundaries(t *testing.T) {
	for _, directive := range []struct {
		name string
		format func(int) string
	}{
		{"BeginBinary", func(n int) string { return "%%BeginBinary: " + strconv.Itoa(n) }},
		{"BeginData", func(n int) string { return "%%BeginData: " + strconv.Itoa(n) + " Binary Bytes" }},
	} {
		for _, tc := range []struct {
			name string
			payload string
			count int
			wantErr bool
		}{
			{"zero length", "", 0, false},
			{"exactly reaches EOF", "payload", len("payload"), false},
			{"truncated", "short", len("short") + 1, true},
		} {
			t.Run(directive.name+"/"+tc.name, func(t *testing.T) {
				source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 80\n" +
					directive.format(tc.count) + "\n" + tc.payload)
				info, err := Parse(source)
				if tc.wantErr {
					if !errors.Is(err, ErrInvalidDSC) {
						t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
					t.Fatalf("PageBounds() = %+v, %v; want original bounds", got, ok)
				}
			})
		}
	}
}

func TestParseDSCRejectsIncompleteBeginDataLineCount(t *testing.T) {
	for _, payload := range []string{"", "one", "one\r"} {
		source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BeginData: 2 ASCII Lines\n" + payload)
		if _, err := Parse(source); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse with payload %q error = %v, want ErrInvalidDSC", payload, err)
		}
	}
}

func TestParseDSCRejectsInvalidBeginDataDeclaration(t *testing.T) {
	tests := []string{"", "-1 Binary Bytes", "nope ASCII Lines", "999 Binary Bytes", "1 Unknown Bytes", "1 ASCII Lines extra", "1 ASCII Binary Bytes", "1 Bytes Lines", "1 Hexadecimal Hex"}
	for _, declaration := range tests {
		source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BeginData: " + declaration + "\nabc\n")
		if _, err := Parse(source); !errors.Is(err, ErrInvalidDSC) {
			t.Errorf("Parse(BeginData %q) error = %v, want ErrInvalidDSC", declaration, err)
		}
	}
}

func makeDOSHeader(offset, length uint32, ps []byte) []byte {
	data := make([]byte, int(offset)+len(ps))
	binary.LittleEndian.PutUint32(data[0:4], dosEPSMagic)
	binary.LittleEndian.PutUint32(data[4:8], offset)
	binary.LittleEndian.PutUint32(data[8:12], length)
	copy(data[int(offset):], ps)
	setDOSChecksum(data)
	return data
}

func setDOSChecksum(data []byte) {
	var checksum uint16
	for i := 0; i < 28; i += 2 {
		checksum ^= binary.BigEndian.Uint16(data[i : i+2])
	}
	binary.BigEndian.PutUint16(data[28:30], checksum)
}

// FuzzExtractPostScriptDOSHeader exercises untrusted DOS EPS offsets,
// lengths, optional preview ranges, and checksums. Successful extraction must
// always return a complete PostScript header; malformed headers must fail
// without panicking during either extraction or DSC parsing.
// FuzzRasterDimensions exercises floating-point geometry and integer
// output-size boundaries. Successful calculations must never return a
// zero/negative dimension, regardless of malformed DSC bounds or options.
func FuzzRasterDimensions(f *testing.F) {
	f.Add(72.0, 0, 0, 100.0, 200.0)
	f.Add(144.0, 640, 0, 612.0, 792.0)
	f.Add(math.MaxFloat64, 0, 0, math.MaxFloat64, math.SmallestNonzeroFloat64)
	f.Add(math.NaN(), 100, 100, 10.0, 10.0)
	f.Add(math.Inf(1), -1, 1, 10.0, 10.0)

	f.Fuzz(func(t *testing.T, dpi float64, width, height int, pageWidth, pageHeight float64) {
		bounds := Box{LLX: 0, LLY: 0, URX: pageWidth, URY: pageHeight}
		info := Info{BoundingBox: &bounds, PageDetails: []Page{{BoundingBox: &bounds}}}
		for _, calculate := range []struct {
			name string
			fn   func() (RasterSize, error)
		}{
			{"document", func() (RasterSize, error) { return info.RasterDimensions(dpi, width, height) }},
			{"page", func() (RasterSize, error) { return info.RasterDimensionsAt(0, dpi, width, height) }},
		} {
			size, err := calculate.fn()
			if err == nil && (size.Width <= 0 || size.Height <= 0) {
				t.Fatalf("%s dimensions = %+v without an error", calculate.name, size)
			}
		}
	})
}

func FuzzExtractPostScriptDOSHeader(f *testing.F) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n")
	valid := makeDOSHeader(30, uint32(len(ps)), ps)
	f.Add(valid)
	f.Add([]byte{0xC5, 0xD0, 0xD3, 0xC6})
	f.Add([]byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n"))
	overlap := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint32(overlap[12:16], 30)
	binary.LittleEndian.PutUint32(overlap[16:20], 4)
	setDOSChecksum(overlap)
	f.Add(overlap)

	f.Fuzz(func(t *testing.T, data []byte) {
		source, err := ExtractPostScript(data)
		if err == nil && !strings.HasPrefix(string(source), "%!PS") {
			t.Fatalf("successful extraction returned a non-PostScript prefix: %x", source[:min(len(source), 16)])
		}
		info, parseErr := Parse(data)
		if parseErr == nil && info.Format == FormatUnknown {
			t.Fatal("Parse succeeded with unknown document format")
		}
	})
}

func TestExtractPostScript(t *testing.T) {
	ascii := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 1 1\n")
	got, err := ExtractPostScript(ascii)
	if err != nil { t.Fatal(err) }
	if string(got) != string(ascii) { t.Fatalf("ASCII source extraction = %q", got) }

	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\n")
	binaryEPS := makeDOSHeader(30, uint32(len(ps)), ps)
	got, err = ExtractPostScript(binaryEPS)
	if err != nil { t.Fatal(err) }
	if string(got) != string(ps) { t.Fatalf("DOS EPS source extraction = %q", got) }
	// This fixture's checksum is independently known from XORing the
	// fourteen big-endian 16-bit header words: 0x1016 (bytes 10 16).
	if got := binary.BigEndian.Uint16(binaryEPS[28:30]); got != 0x1016 {
		t.Fatalf("DOS EPS checksum = %#04x, want %#04x", got, 0x1016)
	}

	// The format permits 0xFFFF to disable checksum verification.
	unchecked := append([]byte(nil), binaryEPS...)
	binary.BigEndian.PutUint16(unchecked[28:30], 0xFFFF)
	if got, err := ExtractPostScript(unchecked); err != nil || string(got) != string(ps) {
		t.Fatalf("DOS EPS with ignored checksum: source=%q err=%v", got, err)
	}
	corrupt := append([]byte(nil), binaryEPS...)
	corrupt[29] ^= 0x01
	if _, err := ExtractPostScript(corrupt); !errors.Is(err, ErrInvalidEPSHeader) {
		t.Fatalf("corrupt DOS EPS checksum error = %v, want ErrInvalidEPSHeader", err)
	}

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

func TestParseExternalAndRepositoryPostScriptCorpus(t *testing.T) {
	tests := []struct {
		name string
		path string
		format Format
		bounds Box
		pages int
		title string
	}{
		{
			name: "public-domain-doretree",
			path: "../testdata/postscript/doretree.ps",
			format: FormatPostScript,
			bounds: Box{0, 0, 612, 612},
			pages: 1,
			title: "dore.ps",
		},
		{
			name: "repository-multipage",
			path: "../testdata/postscript/multipage.ps",
			format: FormatPostScript,
			bounds: Box{0, 0, 40, 30},
			pages: 2,
		},
		{
			name: "public-domain-epstopdf",
			path: "../testdata/postscript/test-simple.eps",
			format: FormatEPS,
			bounds: Box{0, 0, 100, 100},
			pages: 0,
			title: "Simple epstopdf test",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			info, err := Parse(source)
			if err != nil {
				t.Fatalf("Parse(%s): %v", tc.path, err)
			}
			if info.Format != tc.format {
				t.Errorf("Format = %v, want %v", info.Format, tc.format)
			}
			if got, ok := info.PageBounds(); !ok || got != tc.bounds {
				t.Errorf("PageBounds() = %+v, %v; want %+v", got, ok, tc.bounds)
			}
			if info.Pages != tc.pages {
				t.Errorf("Pages = %d, want %d", info.Pages, tc.pages)
			}
			if info.Title != tc.title {
				t.Errorf("Title = %q, want %q", info.Title, tc.title)
			}
		})
	}
}

func TestLoadProgramASCII(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n%%BoundingBox: 0 0 100 100\n1 2 add\n")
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

func TestExtractPostScriptRejectsOverlappingDOSSections(t *testing.T) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\nshowpage\n")
	tests := []struct {
		name string
		previewOffset uint32
		previewLength uint32
	}{
		{"preview overlaps PostScript", 34, 8},
		{"preview starts inside PostScript", 30, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := makeDOSHeader(30, uint32(len(ps)), ps)
			binary.LittleEndian.PutUint32(data[12:16], tt.previewOffset)
			binary.LittleEndian.PutUint32(data[16:20], tt.previewLength)
			setDOSChecksum(data)
			if _, err := ExtractPostScript(data); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Fatalf("ExtractPostScript() error = %v, want ErrInvalidEPSHeader", err)
			}
		})
	}
}

func TestExtractPostScriptValidatesDOSPreviewRanges(t *testing.T) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\nshowpage\n")
	data := makeDOSHeader(30, uint32(len(ps)), ps)
	previewOffset := uint32(len(data))
	preview := []byte("WMF!")
	data = append(data, preview...)
	binary.LittleEndian.PutUint32(data[12:16], previewOffset)
	binary.LittleEndian.PutUint32(data[16:20], uint32(len(preview)))
	setDOSChecksum(data)
	if got, err := ExtractPostScript(data); err != nil || string(got) != string(ps) {
		t.Fatalf("valid non-overlapping preview: source=%q err=%v", got, err)
	}

	for _, fields := range [][2]uint32{{30, 0}, {0, 4}, {uint32(len(data)+1), 4}} {
		bad := append([]byte(nil), data...)
		binary.LittleEndian.PutUint32(bad[12:16], fields[0])
		binary.LittleEndian.PutUint32(bad[16:20], fields[1])
		setDOSChecksum(bad)
		if _, err := ExtractPostScript(bad); !errors.Is(err, ErrInvalidEPSHeader) {
			t.Errorf("WMF preview offset/length %v error = %v, want ErrInvalidEPSHeader", fields, err)
		}
	}

	// A TIFF preview may follow the PostScript and WMF sections, but it must
	// have a complete in-bounds range and must not overlap either section.
	tiff := []byte("TIFF!")
	tiffOffset := uint32(len(data))
	withTIFF := append(append([]byte(nil), data...), tiff...)
	binary.LittleEndian.PutUint32(withTIFF[20:24], tiffOffset)
	binary.LittleEndian.PutUint32(withTIFF[24:28], uint32(len(tiff)))
	setDOSChecksum(withTIFF)
	if got, err := ExtractPostScript(withTIFF); err != nil || string(got) != string(ps) {
		t.Fatalf("valid TIFF preview: source=%q err=%v", got, err)
	}

	for _, fields := range [][2]uint32{{tiffOffset, 0}, {0, uint32(len(tiff))}, {30, 4}, {uint32(len(withTIFF)+1), uint32(len(tiff))}} {
		bad := append([]byte(nil), withTIFF...)
		binary.LittleEndian.PutUint32(bad[20:24], fields[0])
		binary.LittleEndian.PutUint32(bad[24:28], fields[1])
		setDOSChecksum(bad)
		if _, err := ExtractPostScript(bad); !errors.Is(err, ErrInvalidEPSHeader) {
			t.Errorf("TIFF preview offset/length %v error = %v, want ErrInvalidEPSHeader", fields, err)
		}
	}
}

func TestLoadProgramDOSBinaryEPS(t *testing.T) {
	ps := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 2 3 40 50\nnewpath\n")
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
	_, program, err := LoadProgram([]byte("%!PS\n[ 1 2\n"))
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


func TestParseDSCIgnoresEmbeddedTrailerForOuterPageScope(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 1\n" +
		"%%Page: outer 1\n" +
		"%%BeginDocument: embedded.eps\n" +
		"%%Page: embedded 1\n" +
		"%%Trailer\n" +
		"%%PageBoundingBox: 800 800 900 900\n" +
		"%%EndDocument\n" +
		"%%PageBoundingBox: 10 20 110 120\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.PageDetails) != 1 {
		t.Fatalf("PageDetails = %d, want one outer page", len(info.PageDetails))
	}
	want := Box{10, 20, 110, 120}
	if got := info.PageDetails[0].BoundingBox; got == nil || *got != want {
		t.Fatalf("outer page BoundingBox = %+v, want %+v", got, want)
	}
}

func TestParseDSCIgnoresEmbeddedDocumentMetadata(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Title: outer document\n" +
		"%%BoundingBox: 0 0 200 100\n" +
		"%%Pages: 2\n" +
		"%%Page: outer-one 1\n" +
		"%%PageBoundingBox: 0 0 200 100\n" +
		"%%BeginDocument: embedded.eps\n" +
		"%%Title: embedded document\n" +
		"%%BoundingBox: 900 900 999 999\n" +
		"%%Pages: 99\n" +
		"%%Page: embedded-one 1\n" +
		"%%PageBoundingBox: 900 900 999 999\n" +
		"%%BeginDocument: nested.eps\n" +
		"%%BoundingBox: 700 700 800 800\n" +
		"%%Page: nested-one 1\n" +
		"%%EndDocument\n" +
		"%%EndDocument\n" +
		"%%Page: outer-two 2\n" +
		"%%PageBoundingBox: 10 20 110 70\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "outer document" {
		t.Fatalf("Title = %q, want outer document", info.Title)
	}
	if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 200, 100}) {
		t.Fatalf("document bounds = %+v, %v; want outer bounds", got, ok)
	}
	if info.Pages != 2 || len(info.PageDetails) != 2 {
		t.Fatalf("page metadata = Pages:%d PageDetails:%d, want 2 and 2", info.Pages, len(info.PageDetails))
	}
	if info.PageDetails[0].Label != "outer-one" || info.PageDetails[1].Label != "outer-two" {
		t.Fatalf("outer page labels = %q, %q", info.PageDetails[0].Label, info.PageDetails[1].Label)
	}
	if got, ok := info.PageBoundsAt(1); !ok || got != (Box{10, 20, 110, 70}) {
		t.Fatalf("second outer page bounds = %+v, %v", got, ok)
	}
}

func TestParseDSCEmbeddedDocumentStillSkipsBinaryPayload(t *testing.T) {
	payload := []byte("%%EndDocument\n%%BoundingBox: 800 800 900 900\n%%Page: fake 1\n")
	for _, tc := range []struct {
		name      string
		directive func(int) string
	}{
		{
			name: "BeginBinary",
			directive: func(size int) string {
				return "%%BeginBinary: " + strconv.Itoa(size)
			},
		},
		{
			name: "BeginData bytes",
			directive: func(size int) string {
				return "%%BeginData: " + strconv.Itoa(size) + " Binary Bytes"
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := "%!PS-Adobe-3.0\n%%BoundingBox: 0 0 100 100\n" +
				"%%BeginDocument: embedded.eps\n" + tc.directive(len(payload)) + "\n"
			source := append([]byte(header), payload...)
			source = append(source, []byte("\n%%EndDocument\n%%Title: outer trailer\n")...)
			info, err := Parse(source)
			if err != nil {
				t.Fatal(err)
			}
			if info.Title != "outer trailer" {
				t.Fatalf("Title = %q, want outer trailer", info.Title)
			}
			if info.Pages != 0 || len(info.PageDetails) != 0 {
				t.Fatalf("embedded binary metadata leaked into outer document: %+v", info)
			}
			if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 100}) {
				t.Fatalf("document bounds = %+v, %v; want outer bounds", got, ok)
			}
		})
	}
}

// FuzzParseDSCEmbeddedPayloadBoundaries ensures malformed and adversarial
// DSC payload declarations never panic the metadata parser.
// FuzzParseDSCBinaryPayloadIsolation checks that arbitrary bytes inside a
// correctly sized DSC binary section cannot alter metadata after the payload.
func TestParseDSCDeclaredPageCountLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		count string
		wantErr bool
	}{
		{name: "at limit", count: strconv.Itoa(maxDSCPages)},
		{name: "over limit", count: strconv.Itoa(maxDSCPages + 1), wantErr: true},
		{name: "integer overflow", count: "999999999999999999999999999999", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte("%!PS-Adobe-3.0\n%%Pages: " + tc.count + "\n"))
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr && !errors.Is(err, ErrInvalidDSC) {
				t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
			}
			if !tc.wantErr {
				info, parseErr := Parse([]byte("%!PS-Adobe-3.0\n%%Pages: " + tc.count + "\n"))
				if parseErr != nil || info.Pages != maxDSCPages {
					t.Fatalf("Parse() info.Pages = %d, error = %v; want %d", info.Pages, parseErr, maxDSCPages)
				}
			}
		})
	}
}
func TestParseDSCPageDeclarationLimit(t *testing.T) {
	buildSource := func(pageCount int) []byte {
		var source strings.Builder
		source.Grow(len("%!PS-Adobe-3.0\n") + pageCount*24)
		source.WriteString("%!PS-Adobe-3.0\n")
		for page := 1; page <= pageCount; page++ {
			source.WriteString("%%Page: page-")
			source.WriteString(strconv.Itoa(page))
			source.WriteByte(' ')
			source.WriteString(strconv.Itoa(page))
			source.WriteByte('\n')
		}
		return []byte(source.String())
	}

	t.Run("at limit", func(t *testing.T) {
		info, err := Parse(buildSource(maxDSCPages))
		if err != nil {
			t.Fatalf("Parse() at %d pages: %v", maxDSCPages, err)
		}
		if len(info.PageDetails) != maxDSCPages || info.Pages != maxDSCPages {
			t.Fatalf("page metadata = %d details, %d pages; want %d", len(info.PageDetails), info.Pages, maxDSCPages)
		}
	})

	t.Run("over limit", func(t *testing.T) {
		_, err := Parse(buildSource(maxDSCPages + 1))
		if !errors.Is(err, ErrInvalidDSC) {
			t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
		}
	})
}

func FuzzParseDSCBinaryPayloadIsolation(f *testing.F) {
	f.Add([]byte("%%EndDocument\n%%Page: fake 1\n%%BoundingBox: 900 900 999 999\n"), false)
	f.Add([]byte{0x00, 0xff, '\r', '\n', '%', '%', 'T', 'i', 't', 'l', 'e', ':'}, true)
	f.Add([]byte{}, false)
	f.Fuzz(func(t *testing.T, payload []byte, useCRLF bool) {
		// Bound each generated input so fuzzing remains focused on parser
		// correctness rather than unbounded test-fixture allocation.
		if len(payload) > 4096 {
			payload = payload[:4096]
		}
		lineEnding := "\n"
		if useCRLF {
			lineEnding = "\r\n"
		}
		header := []byte("%!PS-Adobe-3.0 EPSF-3.0" + lineEnding +
			"%%BoundingBox: 0 0 100 80" + lineEnding +
			"%%BeginBinary: " + strconv.Itoa(len(payload)) + lineEnding)
		source := make([]byte, 0, len(header)+len(payload)+len(lineEnding)+32)
		source = append(source, header...)
		source = append(source, payload...)
		source = append(source, []byte(lineEnding+"%%Title: after payload"+lineEnding)...)
		info, err := Parse(source)
		if err != nil {
			t.Fatalf("Parse() rejected exact-length binary payload: %v", err)
		}
		if info.Title != "after payload" {
			t.Fatalf("Title = %q, want metadata after binary payload", info.Title)
		}
		if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 80}) {
			t.Fatalf("PageBounds() = %+v, %v; want original document bounds", got, ok)
		}
	})
}

func FuzzParseDSCEmbeddedPayloadBoundaries(f *testing.F) {
	seeds := [][]byte{
		[]byte("%!PS-Adobe-3.0\n%%BoundingBox: 0 0 100 100\n%%BeginDocument: nested.eps\n%%BeginBinary: 12\n%%EndDocument\n%%EndDocument\n"),
		[]byte("%!PS-Adobe-3.0\r%%BeginDocument: nested.eps\r%%BeginData: 2 ASCII Lines\r%%EndDocument\r%%Page: fake 1\r%%EndDocument\r"),
		[]byte("%!PS-Adobe-3.0\r\n%%BeginDocument: nested.eps\r\n%%BeginData: 999999999999999999999 Binary Bytes\r\n"),
		[]byte("%!PS-Adobe-3.0\n%%BeginDocument: nested.eps\n%%BeginData: 2 ASCII Lines\none\r"),
		[]byte("%!PS-Adobe-3.0\n%%BeginDocument: nested.eps\n%%BeginBinary: -1\n"),
		[]byte("%!PS-Adobe-3.0\n%%BeginDocument: nested.eps\n%%BeginData: 1 Binary Lines\n"),
		[]byte("%!PS-Adobe-3.0\n%%EndDocument\n"),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		_, _ = Parse(source)
	})
}

func TestParseDSCEmbeddedDocumentSkipsLineCountedDataAcrossMixedEndings(t *testing.T) {
	payload := "%%EndDocument\r%%Page: fake 1\r\n"
	source := []byte("%!PS-Adobe-3.0\r\n" +
		"%%BoundingBox: 0 0 100 100\r" +
		"%%BeginDocument: embedded.eps\r\n" +
		"%%BeginData: 2 ASCII Lines\r" +
		payload +
		"%%EndDocument\r\n" +
		"%%Title: outer document\r")
	info, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "outer document" {
		t.Fatalf("Title = %q, want outer document", info.Title)
	}
	if len(info.PageDetails) != 0 || info.Pages != 0 {
		t.Fatalf("embedded line-counted payload leaked page metadata: %+v", info.PageDetails)
	}
	if got, ok := info.PageBounds(); !ok || got != (Box{0, 0, 100, 100}) {
		t.Fatalf("document bounds = %+v, %v; want outer bounds", got, ok)
	}
}

func TestParseDSCEmbeddedDocumentNestingLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		depth int
		wantErr bool
	}{
		{name: "at limit", depth: maxDSCEmbeddedDepth},
		{name: "over limit", depth: maxDSCEmbeddedDepth + 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source strings.Builder
			source.WriteString("%!PS-Adobe-3.0\n")
			for i := 0; i < tc.depth; i++ {
				source.WriteString("%%BeginDocument: nested.eps\n")
			}
			for i := 0; i < tc.depth; i++ {
				source.WriteString("%%EndDocument\n")
			}
			_, err := Parse([]byte(source.String()))
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr && !errors.Is(err, ErrInvalidDSC) {
				t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
			}
		})
	}
}

func TestParseDSCRejectsUnbalancedEmbeddedDocumentSections(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
	}{
		{name: "end without begin", source: "%!PS\n%%EndDocument\n"},
		{name: "begin without end", source: "%!PS\n%%BeginDocument: embedded.eps\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.source)); !errors.Is(err, ErrInvalidDSC) {
				t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
			}
		})
	}
}

func TestParseDSCPageTrailerAtEndBoundingBoxesAcrossLineEndings(t *testing.T) {
	for _, ending := range []struct {
		name  string
		value string
	}{
		{name: "LF", value: "\n"},
		{name: "CR", value: "\r"},
		{name: "CRLF", value: "\r\n"},
	} {
		t.Run(ending.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0" + ending.value +
				"%%Page: first 1" + ending.value +
				"%%PageBoundingBox: (atend)" + ending.value +
				"%%PageHiResBoundingBox: (atend)" + ending.value +
				"showpage" + ending.value +
				"%%PageTrailer" + ending.value +
				"%%PageBoundingBox: -2 -3 40 50" + ending.value +
				"%%PageHiResBoundingBox: -1.5 -2.25 39.75 49.5" + ending.value +
				"%%Trailer" + ending.value)
			info, err := Parse(source)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if len(info.PageDetails) != 1 {
				t.Fatalf("PageDetails count = %d, want 1", len(info.PageDetails))
			}
			page := info.PageDetails[0]
			if page.BoundingBox == nil || *page.BoundingBox != (Box{LLX: -2, LLY: -3, URX: 40, URY: 50}) {
				t.Errorf("page BoundingBox = %+v, want page-trailer integer bounds", page.BoundingBox)
			}
			wantHiRes := Box{LLX: -1.5, LLY: -2.25, URX: 39.75, URY: 49.5}
			if page.HiResBoundingBox == nil || *page.HiResBoundingBox != wantHiRes {
				t.Errorf("page HiResBoundingBox = %+v, want %+v", page.HiResBoundingBox, wantHiRes)
			}
			if got, ok := info.PageBoundsAt(0); !ok || got != wantHiRes {
				t.Errorf("PageBoundsAt(0) = %+v, %v; want %+v, true", got, ok, wantHiRes)
			}
		})
	}
}

func TestParseDSCPageTrailerBoundsFollowDeclarationOrderNotOrdinal(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%Pages: 3\n" +
		"%%Page: printed-third 3\n" +
		"%%PageBoundingBox: (atend)\n" +
		"%%PageHiResBoundingBox: (atend)\n" +
		"showpage\n" +
		"%%PageTrailer\n" +
		"%%PageBoundingBox: 30 31 40 41\n" +
		"%%PageHiResBoundingBox: 30.25 31.5 40.75 41.875\n" +
		"%%Page: printed-first 1\n" +
		"%%PageBoundingBox: (atend)\n" +
		"%%PageHiResBoundingBox: (atend)\n" +
		"showpage\n" +
		"%%PageTrailer\n" +
		"%%PageBoundingBox: 10 11 20 21\n" +
		"%%PageHiResBoundingBox: 10.25 11.5 20.75 21.875\n" +
		"%%Page: printed-second 2\n" +
		"%%PageBoundingBox: (atend)\n" +
		"%%PageHiResBoundingBox: (atend)\n" +
		"showpage\n" +
		"%%PageTrailer\n" +
		"%%PageBoundingBox: 20 21 30 31\n" +
		"%%PageHiResBoundingBox: 20.25 21.5 30.75 31.875\n" +
		"%%Trailer\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	wantOrdinals := []int{3, 1, 2}
	wantBounds := []Box{
		{LLX: 30.25, LLY: 31.5, URX: 40.75, URY: 41.875},
		{LLX: 10.25, LLY: 11.5, URX: 20.75, URY: 21.875},
		{LLX: 20.25, LLY: 21.5, URX: 30.75, URY: 31.875},
	}
	if len(info.PageDetails) != len(wantOrdinals) {
		t.Fatalf("PageDetails count = %d, want %d", len(info.PageDetails), len(wantOrdinals))
	}
	for index := range wantOrdinals {
		page := info.PageDetails[index]
		if page.Ordinal != wantOrdinals[index] {
			t.Errorf("page index %d ordinal = %d, want %d", index, page.Ordinal, wantOrdinals[index])
		}
		if page.HiResBoundingBox == nil || *page.HiResBoundingBox != wantBounds[index] {
			t.Errorf("page index %d HiResBoundingBox = %+v, want %+v", index, page.HiResBoundingBox, wantBounds[index])
		}
		if got, ok := info.PageBoundsAt(index); !ok || got != wantBounds[index] {
			t.Errorf("PageBoundsAt(%d) = %+v, %v; want %+v, true", index, got, ok, wantBounds[index])
		}
	}
}


func TestParseDSCPageTrailerBoundsRejectConflictingDuplicates(t *testing.T) {
	tests := []struct {
		name    string
		trailer string
		wantErr bool
	}{
		{
			name:    "identical repeated values are accepted",
			trailer: "%%PageBoundingBox: 1 2 30 40\n%%PageBoundingBox: 1 2 30 40\n%%PageHiResBoundingBox: 1.5 2.5 30.5 40.5\n%%PageHiResBoundingBox: 1.5 2.5 30.5 40.5\n",
		},
		{
			name:    "conflicting integer bounds are rejected",
			trailer: "%%PageBoundingBox: 1 2 30 40\n%%PageBoundingBox: 2 2 30 40\n",
			wantErr: true,
		},
		{
			name:    "conflicting HiRes bounds are rejected",
			trailer: "%%PageHiResBoundingBox: 1.5 2.5 30.5 40.5\n%%PageHiResBoundingBox: 1.5 2.5 31.5 40.5\n",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
				"%%Page: only 1\n" +
				"%%PageBoundingBox: (atend)\n" +
				"%%PageHiResBoundingBox: (atend)\n" +
				"showpage\n" +
				"%%PageTrailer\n" +
				tc.trailer +
				"%%Trailer\n")
			_, err := Parse(source)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidDSC) {
					t.Fatalf("Parse() error = %v, want ErrInvalidDSC", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v, want nil", err)
			}
		})
	}
}


func TestParseDSCDescendingPageOrderPreservesDeclarationOrderAndBounds(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 3\n" +
		"%%PageOrder: Descend\n" +
		"%%Page: last 3\n" +
		"%%PageBoundingBox: 30 31 40 41\n" +
		"%%Page: middle 2\n" +
		"%%PageBoundingBox: 20 21 30 31\n" +
		"%%Page: first 1\n" +
		"%%PageBoundingBox: 10 11 20 21\n")
	info, err := Parse(source)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if info.PageOrder != "Descend" {
		t.Fatalf("PageOrder = %q, want Descend", info.PageOrder)
	}
	wantOrdinals := []int{3, 2, 1}
	wantBounds := []Box{
		{LLX: 30, LLY: 31, URX: 40, URY: 41},
		{LLX: 20, LLY: 21, URX: 30, URY: 31},
		{LLX: 10, LLY: 11, URX: 20, URY: 21},
	}
	if len(info.PageDetails) != len(wantOrdinals) {
		t.Fatalf("PageDetails count = %d, want %d", len(info.PageDetails), len(wantOrdinals))
	}
	for index := range wantOrdinals {
		if got := info.PageDetails[index].Ordinal; got != wantOrdinals[index] {
			t.Errorf("page index %d ordinal = %d, want %d", index, got, wantOrdinals[index])
		}
		if got, ok := info.PageBoundsAt(index); !ok || got != wantBounds[index] {
			t.Errorf("PageBoundsAt(%d) = %+v, %v; want %+v, true", index, got, ok, wantBounds[index])
		}
	}
}


func TestDOSBinaryEPSPreviewPayloadsAreIsolatedFromPostScript(t *testing.T) {
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\n" +
		"%%Title: trusted PostScript section\n" +
		"%%BoundingBox: 1 2 30 40\n" +
		"showpage\n")
	wmfPreview := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%Title: injected WMF preview\n%%BoundingBox: 0 0 999 999\n")
	tiffPreview := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%Title: injected TIFF preview\n%%BoundingBox: 0 0 888 888\n")

	data := makeDOSHeader(30, uint32(len(postScript)), postScript)
	wmfOffset := uint32(len(data))
	data = append(data, wmfPreview...)
	tiffOffset := uint32(len(data))
	data = append(data, tiffPreview...)
	binary.LittleEndian.PutUint32(data[12:16], wmfOffset)
	binary.LittleEndian.PutUint32(data[16:20], uint32(len(wmfPreview)))
	binary.LittleEndian.PutUint32(data[20:24], tiffOffset)
	binary.LittleEndian.PutUint32(data[24:28], uint32(len(tiffPreview)))
	setDOSChecksum(data)

	gotPostScript, err := ExtractPostScript(data)
	if err != nil {
		t.Fatalf("ExtractPostScript() error = %v", err)
	}
	if string(gotPostScript) != string(postScript) {
		t.Fatalf("extracted PostScript = %q, want exactly %q", gotPostScript, postScript)
	}

	info, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if info.Title != "trusted PostScript section" {
		t.Fatalf("parsed title = %q; preview payload leaked into DSC metadata", info.Title)
	}
	wantBounds := Box{LLX: 1, LLY: 2, URX: 30, URY: 40}
	if got, ok := info.PageBounds(); !ok || got != wantBounds {
		t.Fatalf("parsed bounds = %+v, %v; preview payload leaked into page bounds", got, ok)
	}
	if info.PSOffset != 30 || info.PSLength != uint32(len(postScript)) {
		t.Fatalf("PostScript section metadata = offset %d, length %d", info.PSOffset, info.PSLength)
	}
}


func TestExtractPostScriptAcceptsPreviewBeforePostScript(t *testing.T) {
	preview := []byte("WMF preview bytes")
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%Title: after preview\nshowpage\n")
	psOffset := uint32(dosEPSHeaderSize + len(preview))
	data := make([]byte, int(psOffset)+len(postScript))
	binary.LittleEndian.PutUint32(data[0:4], dosEPSMagic)
	binary.LittleEndian.PutUint32(data[4:8], psOffset)
	binary.LittleEndian.PutUint32(data[8:12], uint32(len(postScript)))
	binary.LittleEndian.PutUint32(data[12:16], dosEPSHeaderSize)
	binary.LittleEndian.PutUint32(data[16:20], uint32(len(preview)))
	copy(data[dosEPSHeaderSize:psOffset], preview)
	copy(data[psOffset:], postScript)
	setDOSChecksum(data)

	got, err := ExtractPostScript(data)
	if err != nil {
		t.Fatalf("ExtractPostScript() error = %v", err)
	}
	if string(got) != string(postScript) {
		t.Fatalf("extracted PostScript = %q, want %q", got, postScript)
	}
	info, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if info.Title != "after preview" || info.PSOffset != psOffset || info.PSLength != uint32(len(postScript)) {
		t.Fatalf("parsed DOS EPS info = %+v", info)
	}
}

func TestExtractPostScriptRejectsDOSSectionIntegerBoundaries(t *testing.T) {
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\n")
	base := makeDOSHeader(30, uint32(len(postScript)), postScript)
	maxUint32 := ^uint32(0)
	tests := []struct {
		name string
		fieldOffset int
		offset uint32
		length uint32
	}{
		{"WMF offset at uint32 max", 12, maxUint32, 1},
		{"WMF end exceeds uint32 range", 12, maxUint32 - 3, 8},
		{"WMF length at uint32 max", 12, 31, maxUint32},
		{"TIFF offset at uint32 max", 20, maxUint32, 1},
		{"TIFF end exceeds uint32 range", 20, maxUint32 - 3, 8},
		{"TIFF length at uint32 max", 20, 31, maxUint32},
		{"PostScript offset at uint32 max", 4, maxUint32, 1},
		{"PostScript length at uint32 max", 4, 30, maxUint32},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bad := append([]byte(nil), base...)
			binary.LittleEndian.PutUint32(bad[tc.fieldOffset:tc.fieldOffset+4], tc.offset)
			binary.LittleEndian.PutUint32(bad[tc.fieldOffset+4:tc.fieldOffset+8], tc.length)
			setDOSChecksum(bad)
			if _, err := ExtractPostScript(bad); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Fatalf("ExtractPostScript() error = %v, want ErrInvalidEPSHeader", err)
			}
		})
	}
}

func TestExtractPostScriptRejectsEveryTruncatedDOSHeaderLength(t *testing.T) {
	for length := 4; length < dosEPSHeaderSize; length++ {
		t.Run(strconv.Itoa(length), func(t *testing.T) {
			data := make([]byte, length)
			binary.LittleEndian.PutUint32(data[:4], dosEPSMagic)
			if _, err := ExtractPostScript(data); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Fatalf("ExtractPostScript() error = %v, want ErrInvalidEPSHeader", err)
			}
		})
	}
}


func TestDOSEPSChecksumCorruptionRejectedByAllDocumentEntryPoints(t *testing.T) {
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\\n%%BoundingBox: 0 0 10 10\\n")
	valid := makeDOSHeader(30, uint32(len(postScript)), postScript)

	for index := 0; index < 30; index++ {
		t.Run(strconv.Itoa(index), func(t *testing.T) {
			corrupt := append([]byte(nil), valid...)
			corrupt[index] ^= 0x01
			if index >= 4 && index < 28 {
				// Header-field corruption can be rejected by either checksum
				// validation or the section-range validator; both are invalid.
			}
			if Detect(corrupt) != FormatEPS {
				t.Fatalf("Detect() = %v, want DOS EPS classification", Detect(corrupt))
			}
			if _, err := ExtractPostScript(corrupt); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Errorf("ExtractPostScript() error = %v, want ErrInvalidEPSHeader", err)
			}
			if _, err := Parse(corrupt); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Errorf("Parse() error = %v, want ErrInvalidEPSHeader", err)
			}
			if _, program, err := LoadProgram(corrupt); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Errorf("LoadProgram() error = %v, want ErrInvalidEPSHeader (program=%v)", err, program)
			}
		})
	}
}

func TestDOSEPSIgnoreChecksumStillValidatesSectionDescriptors(t *testing.T) {
	postScript := []byte("%!PS-Adobe-3.0 EPSF-3.0\\nshowpage\\n")
	valid := makeDOSHeader(30, uint32(len(postScript)), postScript)
	binary.BigEndian.PutUint16(valid[28:30], 0xFFFF)

	for _, tc := range []struct {
		name string
		field int
		value uint32
	}{
		{"missing PostScript", 4, 0},
		{"PostScript starts inside header", 4, 29},
		{"PostScript exceeds file", 8, ^uint32(0)},
		{"empty WMF preview with nonzero offset", 12, 30},
		{"WMF preview outside file", 12, ^uint32(0)},
		{"TIFF preview outside file", 20, ^uint32(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(bad[tc.field:tc.field+4], tc.value)
			if _, err := ExtractPostScript(bad); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Fatalf("ExtractPostScript() error = %v, want ErrInvalidEPSHeader", err)
			}
			if _, err := Parse(bad); !errors.Is(err, ErrInvalidEPSHeader) {
				t.Fatalf("Parse() error = %v, want ErrInvalidEPSHeader", err)
			}
			if _, program, err := LoadProgram(bad); !errors.Is(err, ErrInvalidEPSHeader) || program != nil {
				t.Fatalf("LoadProgram() = program %v, error %v; want nil program and ErrInvalidEPSHeader", program, err)
			}
		})
	}
}

