package graphics

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/jilieryuyi/go-PostScript/raster"
)

func TestRelativeMoveToStartsSubpathAndValidatesCurrentPoint(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(Matrix{A: 2, D: 3, TX: 10, TY: 20}); err != nil { t.Fatal(err) }
	if err := state.RMoveTo(4, 5); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("RMoveTo without current point = %v; want ErrNoCurrentPoint", err)
	}
	if len(state.Path()) != 0 { t.Fatal("RMoveTo without current point mutated the path") }
	if err := state.MoveTo(1, 2); err != nil { t.Fatal(err) }
	if err := state.RMoveTo(4, 5); err != nil { t.Fatal(err) }
	path := state.Path()
	if len(path) != 2 || len(path[0].Points) != 1 || len(path[1].Points) != 1 {
		t.Fatalf("RMoveTo path = %+v; want two independent subpaths", path)
	}
	if got, want := path[1].Points[0], (Point{X: 20, Y: 41}); got != want {
		t.Fatalf("RMoveTo device point = %+v; want %+v", got, want)
	}
	if err := state.RMoveTo(math.NaN(), 1); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("RMoveTo non-finite displacement = %v; want ErrInvalidNumber", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, path) {
		t.Fatalf("failed RMoveTo mutated path: got %+v, want %+v", got, path)
	}
}

func TestRelativeCurveToTransformsDisplacementsAndPreservesNativeSegment(t *testing.T) {
	surface, err := raster.NewSurface(64, 64)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(Matrix{A: 2, D: 3, TX: 10, TY: 20}); err != nil { t.Fatal(err) }
	if err := state.RCurveTo(1, 2, 3, 4, 5, 6); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("RCurveTo without current point = %v; want ErrNoCurrentPoint", err)
	}
	if len(state.Path()) != 0 { t.Fatal("RCurveTo without current point mutated path") }
	if err := state.MoveTo(1, 2); err != nil { t.Fatal(err) }
	if err := state.RCurveTo(2, 2, 3, 4, 5, 6); err != nil { t.Fatal(err) }
	path := state.Path()
	if len(path) != 1 || len(path[0].Segments) != 1 || path[0].Segments[0].Command != PathSegmentCubic {
		t.Fatalf("RCurveTo path = %+v; want one native cubic segment", path)
	}
	segment := path[0].Segments[0]
	if got, want := segment.Control1, (Point{X: 16, Y: 32}); got != want {
		t.Fatalf("first control = %+v; want %+v", got, want)
	}
	if got, want := segment.Control2, (Point{X: 18, Y: 38}); got != want {
		t.Fatalf("second control = %+v; want %+v", got, want)
	}
	if got, want := segment.End, (Point{X: 22, Y: 44}); got != want {
		t.Fatalf("endpoint = %+v; want %+v", got, want)
	}
	before := state.Path()
	if err := state.RCurveTo(math.NaN(), 0, 1, 1, 1, 1); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("RCurveTo non-finite displacement = %v; want ErrInvalidNumber", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, before) {
		t.Fatalf("failed RCurveTo mutated path: got %+v, want %+v", got, before)
	}
}

func TestPathStrokeAndPathConsumption(t *testing.T) {
	surface,err:=raster.NewSurface(12,12);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(2,2);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(9,2);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	if got:=surface.RGBA().RGBAAt(5,2);got!=(color.RGBA{R:0,G:0,B:0,A:255}){t.Fatalf("stroke pixel = %+v",got)}
	if len(state.Path())!=0{t.Fatal("stroke did not consume path")}
}

func TestFillClosedRectangle(t *testing.T) {
	surface,err:=raster.NewSurface(10,10);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetFillRGB(1,0,0);err!=nil{t.Fatal(err)}
	for i,p:=range []Point{{2,2},{7,2},{7,7},{2,7}} { if i==0{err=state.MoveTo(p.X,p.Y)}else{err=state.LineTo(p.X,p.Y)};if err!=nil{t.Fatal(err)} }
	if err:=state.ClosePath();err!=nil{t.Fatal(err)}
	if err:=state.Fill();err!=nil{t.Fatal(err)}
	if got:=surface.RGBA().RGBAAt(4,4);got.R!=255||got.G!=0||got.B!=0{t.Fatalf("interior pixel = %+v",got)}
	if got:=surface.RGBA().RGBAAt(0,0);got.R!=0||got.G!=0||got.B!=0{t.Fatalf("exterior pixel = %+v",got)}
}

func TestTransformSubpathsTransformsPointsAndNativeSegments(t *testing.T) {
	path := []Subpath{{
		Points: []Point{{X: 1, Y: 2}, {X: 7, Y: 8}},
		Segments: []PathSegment{
			{Command: PathSegmentCubic, Control1: Point{X: 2, Y: 3}, Control2: Point{X: 4, Y: 5}, End: Point{X: 7, Y: 8}},
		},
		Closed: true,
	}}
	matrix := Matrix{A: 2, B: 1, C: -1, D: 3, TX: 5, TY: -4}
	got, ok := TransformSubpaths(path, matrix)
	if !ok {
		t.Fatal("TransformSubpaths rejected finite path geometry")
	}
	if want := (Point{X: 5, Y: 3}); got[0].Points[0] != want {
		t.Fatalf("first point = %+v; want %+v", got[0].Points[0], want)
	}
	segment := got[0].Segments[0]
	if want := (Point{X: 6, Y: 7}); segment.Control1 != want {
		t.Fatalf("first cubic control = %+v; want %+v", segment.Control1, want)
	}
	if want := (Point{X: 8, Y: 15}); segment.Control2 != want {
		t.Fatalf("second cubic control = %+v; want %+v", segment.Control2, want)
	}
	if !got[0].Closed || path[0].Points[0] != (Point{X: 1, Y: 2}) || path[0].Segments[0].Control1 != (Point{X: 2, Y: 3}) {
		t.Fatal("TransformSubpaths changed source geometry or lost contour closure")
	}
}

func TestTransformSubpathsRejectsInvalidOrOverflowingGeometry(t *testing.T) {
	tests := []struct {
		name   string
		path   []Subpath
		matrix Matrix
	}{
		{
			name: "non-finite matrix",
			path: []Subpath{{Points: []Point{{X: 1, Y: 2}}}},
			matrix: Matrix{A: math.NaN(), D: 1},
		},
		{
			name: "overflowing point",
			path: []Subpath{{Points: []Point{{X: math.MaxFloat64, Y: 1}}}},
			matrix: Matrix{A: 2, D: 1},
		},
		{
			name: "overflowing cubic control",
			path: []Subpath{
				{
					Segments: []PathSegment{
						{
							Command:  PathSegmentCubic,
							Control1: Point{X: math.MaxFloat64},
							End:      Point{X: 1},
						},
					},
				},
			},
			matrix: Matrix{A: 2, D: 1},
		},
		{
			name: "unknown segment",
			path: []Subpath{
				{
					Segments: []PathSegment{
						{Command: 'Q', End: Point{X: 1, Y: 1}},
					},
				},
			},
			matrix: Identity(),
		},
	}

	for _, test := range tests {
		got, ok := TransformSubpaths(test.path, test.matrix)
		if ok || got != nil {
			t.Errorf("%s: TransformSubpaths = (%v, %t); want (nil, false)", test.name, got, ok)
		}
	}
}

func TestMatrixInverseRoundTripsAffinePoints(t *testing.T) {
	matrix := Matrix{A: 2, B: 1, C: 0.5, D: 3, TX: 7, TY: -4}
	inverse, ok := matrix.Inverse()
	if !ok {
		t.Fatal("Inverse rejected a finite nonsingular affine matrix")
	}
	point := Point{X: 3.25, Y: -8.5}
	got := inverse.Transform(matrix.Transform(point))
	if math.Abs(got.X-point.X) > 1e-12 || math.Abs(got.Y-point.Y) > 1e-12 {
		t.Fatalf("inverse round trip = %+v; want %+v", got, point)
	}
}

func TestMatrixInverseRejectsSingularAndNonFiniteMatrices(t *testing.T) {
	tests := []struct {
		name string
		matrix Matrix
	}{
		{name: "zero", matrix: Matrix{}},
		{name: "singular", matrix: Matrix{A: 1, B: 2, C: 2, D: 4}},
		{name: "non-finite translation", matrix: Matrix{A: 1, D: 1, TX: math.Inf(1)}},
		{name: "non-finite linear coefficient", matrix: Matrix{A: math.NaN(), D: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if inverse, ok := test.matrix.Inverse(); ok {
				t.Fatalf("Inverse = %+v, true; want false", inverse)
			}
		})
	}
}

func TestGraphicsTransformAndErrors(t *testing.T) {
	surface,err:=raster.NewSurface(8,8);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.LineTo(1,1);!errors.Is(err,ErrNoCurrentPoint){t.Fatalf("LineTo error = %v",err)}
	if err:=state.ConcatCTM(Matrix{A:2,D:2,TX:1,TY:1});err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1,2);err!=nil{t.Fatal(err)}
	p:=state.Path()[0].Points[0]
	if p!=(Point{3,5}){t.Fatalf("transformed point = %+v",p)}
	if err:=state.SetLineWidth(-1);!errors.Is(err,ErrInvalidLineWidth){t.Fatalf("negative line width error = %v",err)}
	if err:=state.SetLineWidth(0);err!=nil{t.Fatalf("zero-width hairline was rejected: %v",err)}
	if err:=state.SetRGB(2,0,0);!errors.Is(err,ErrInvalidNumber){t.Fatalf("color error = %v",err)}
}

func TestGraphicsStateNilAndClosePath(t *testing.T) {
	var state *State
	if err:=state.MoveTo(0,0);!errors.Is(err,ErrNilSurface){t.Fatalf("nil state error = %v",err)}
	surface,err:=raster.NewSurface(2,2);if err!=nil{t.Fatal(err)}
	state,err=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.ClosePath();!errors.Is(err,ErrNoCurrentPoint){t.Fatalf("ClosePath error = %v",err)}
	if err:=state.SetCTM(Matrix{A:1,D:1,TX:math.NaN()});!errors.Is(err,ErrInvalidNumber){t.Fatalf("matrix error = %v",err)}
}


func TestGrayAndRectFill(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetGray(0.5); err != nil { t.Fatal(err) }
	if err := state.RectFill(2, 3, 6, 5); err != nil { t.Fatal(err) }
	got := surface.RGBA().RGBAAt(4, 5)
	if got.R != 128 || got.G != 128 || got.B != 128 || got.A != 255 {
		t.Fatalf("gray rectangle pixel = %+v; want opaque 128 gray", got)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("outside rectangle pixel = %+v; want transparent", got)
	}
	if len(state.Path()) != 0 { t.Fatal("rectfill did not consume path") }
	if err := state.SetGray(1.1); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("out-of-range gray error = %v", err)
	}
}


func TestGraphicsStateSaveRestoreExcludesCurrentPath(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetStrokeRGB(1, 0, 0); err != nil { t.Fatal(err) }
	if err := state.SetFillRGB(0, 1, 0); err != nil { t.Fatal(err) }
	if err := state.SetLineWidth(3); err != nil { t.Fatal(err) }
	if err := state.ConcatCTM(Matrix{A: 2, D: 2, TX: 1, TY: 2}); err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
	pathBefore := state.Path()
	if err := state.Save(); err != nil { t.Fatal(err) }
	if err := state.SetStrokeRGB(0, 0, 1); err != nil { t.Fatal(err) }
	if err := state.SetFillRGB(0, 0, 1); err != nil { t.Fatal(err) }
	if err := state.SetLineWidth(7); err != nil { t.Fatal(err) }
	if err := state.SetCTM(Identity()); err != nil { t.Fatal(err) }
	if err := state.LineTo(4, 5); err != nil { t.Fatal(err) }
	pathAtRestore := state.Path()
	if err := state.Restore(); err != nil { t.Fatal(err) }
	if got := state.CTM(); got != (Matrix{A: 2, D: 2, TX: 1, TY: 2}) { t.Fatalf("restored CTM = %+v", got) }
	if got := state.GraphicsStateDepth(); got != 0 { t.Fatalf("graphics state depth = %d; want 0", got) }
	if got := state.Path(); !reflect.DeepEqual(got, pathAtRestore) { t.Fatalf("Restore changed current path: got %#v, want %#v", got, pathAtRestore) }
	if !reflect.DeepEqual(pathBefore[0].Points[0], state.Path()[0].Points[0]) { t.Fatal("path's pre-save point changed") }
	if err := state.Restore(); !errors.Is(err, ErrGraphicsStateStackUnderflow) { t.Fatalf("Restore underflow = %v", err) }
	// Verify restored paint and line width through observable rendering.
	state.NewPath()
	if err := state.MoveTo(2, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(8, 2); err != nil { t.Fatal(err) }
	if err := state.Stroke(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(5, 6); got != (color.RGBA{R: 255, A: 255}) { t.Fatalf("restored stroke color = %+v; want opaque red", got) }
	if got := surface.RGBA().RGBAAt(5, 9); got.A != 0 { t.Fatalf("restored line width painted distant pixel: %+v", got) }
	state.NewPath()
	for i, point := range []Point{{3, 3}, {4, 3}, {4, 4}, {3, 4}} {
		if i == 0 { err = state.MoveTo(point.X, point.Y) } else { err = state.LineTo(point.X, point.Y) }
		if err != nil { t.Fatal(err) }
	}
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(8, 8); got != (color.RGBA{G: 255, A: 255}) { t.Fatalf("restored fill color = %+v; want opaque green", got) }
}

func TestGraphicsStateRestoreRestoresStrokeParameters(t *testing.T) {
	surface, err := raster.NewSurface(24, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.SetLineWidth(3); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineCap(2); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineJoin(1); err != nil {
		t.Fatal(err)
	}
	if err := state.SetDash([]float64{3, 2}, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}

	if err := state.SetLineWidth(7); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineCap(0); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineJoin(2); err != nil {
		t.Fatal(err)
	}
	if err := state.SetDash([]float64{1, 4}, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil {
		t.Fatal(err)
	}

	if got := state.LineCap(); got != 2 {
		t.Fatalf("restored line cap = %d; want 2", got)
	}
	if got := state.LineJoin(); got != 1 {
		t.Fatalf("restored line join = %d; want 1", got)
	}
	if got, phase := state.Dash(); !reflect.DeepEqual(got, []float64{3, 2}) || phase != 1 {
		t.Fatalf("restored dash = %v, phase %v; want [3 2], phase 1", got, phase)
	}

	if err := state.MoveTo(2, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(20, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}
	operations := state.Operations()
	if len(operations) != 1 {
		t.Fatalf("paint operations = %d; want 1", len(operations))
	}
	operation := operations[0]
	if operation.LineWidth != 3 {
		t.Errorf("restored line width = %v; want 3", operation.LineWidth)
	}
	if operation.LineCap != 2 {
		t.Errorf("operation line cap = %d; want 2", operation.LineCap)
	}
	if operation.LineJoin != 1 {
		t.Errorf("operation line join = %d; want 1", operation.LineJoin)
	}
	if !reflect.DeepEqual(operation.DashArray, []float64{3, 2}) || operation.DashPhase != 1 {
		t.Errorf("operation dash = %v, phase %v; want [3 2], phase 1", operation.DashArray, operation.DashPhase)
	}
}

func TestFillUsesPostScriptNonzeroWindingRule(t *testing.T) {
	tests := []struct {
		name       string
		inner      []Point
		wantFilled bool
	}{
		{
			name: "nested contours with same winding remain filled",
			inner: []Point{{4, 4}, {8, 4}, {8, 8}, {4, 8}},
			wantFilled: true,
		},
		{
			name: "oppositely wound inner contour creates a hole",
			inner: []Point{{4, 4}, {4, 8}, {8, 8}, {8, 4}},
			wantFilled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			surface, err := raster.NewSurface(12, 12)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}

			contours := [][]Point{
				{{2, 2}, {10, 2}, {10, 10}, {2, 10}},
				tt.inner,
			}
			for _, contour := range contours {
				if err := state.MoveTo(contour[0].X, contour[0].Y); err != nil {
					t.Fatal(err)
				}
				for _, point := range contour[1:] {
					if err := state.LineTo(point.X, point.Y); err != nil {
						t.Fatal(err)
					}
				}
				if err := state.ClosePath(); err != nil {
					t.Fatal(err)
				}
			}
			if err := state.Fill(); err != nil {
				t.Fatal(err)
			}

			got := surface.RGBA().RGBAAt(6, 6).A == 255
			if got != tt.wantFilled {
				t.Fatalf("center pixel filled = %v; want %v", got, tt.wantFilled)
			}
		})
	}
}

func TestPaintOperationsPreserveVectorPathSnapshots(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetFillRGB(1, 0, 0); err != nil { t.Fatal(err) }
	if err := state.MoveTo(2, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(8, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(8, 8); err != nil { t.Fatal(err) }
	if err := state.CurveTo(8, 10, 2, 10, 2, 2); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	operations := state.Operations()
	if len(operations) != 1 || !operations[0].Fill || operations[0].Stroke { t.Fatalf("paint operations = %#v", operations) }
	if got := operations[0].FillColor; got != (color.RGBA{R:255, A:255}) { t.Fatalf("fill color = %+v", got) }
	operations[0].Path[0].Points[0] = Point{99, 99}
	if got := state.Operations()[0].Path[0].Points[0]; got != (Point{2, 2}) { t.Fatalf("snapshot was mutable: %+v", got) }
	operations[0].Path[0].Segments[2].Control1 = Point{99, 99}
	if got := state.Operations()[0].Path[0].Segments[2].Control1; got != (Point{8, 10}) { t.Fatalf("native segment snapshot was mutable: %+v", got) }
	if len(state.Path()) != 0 { t.Fatal("fill did not consume current path") }
}

func TestPaintOperationsPreserveVectorDashSnapshots(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetDash([]float64{3, 2, 1}, 0.5); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(9, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}

	operations := state.Operations()
	if len(operations) != 1 || !operations[0].Stroke {
		t.Fatalf("paint operations = %#v; want one stroke", operations)
	}
	if !reflect.DeepEqual(operations[0].DashArray, []float64{3, 2, 1}) || operations[0].DashPhase != 0.5 {
		t.Fatalf("recorded dash state = %v phase %v; want [3 2 1] phase 0.5", operations[0].DashArray, operations[0].DashPhase)
	}
	operations[0].DashArray[0] = 99
	if got := state.Operations()[0].DashArray; !reflect.DeepEqual(got, []float64{3, 2, 1}) {
		t.Fatalf("dash snapshot mutation reached retained operation: %v", got)
	}
}

func TestClipContainsPathsBoundsPreserveExactWindingResults(t *testing.T) {
	path := []Subpath{
		{Points: []Point{{X: 2, Y: 2}, {X: 18, Y: 2}, {X: 18, Y: 18}, {X: 2, Y: 18}}, Closed: true},
		{Points: []Point{{X: 6, Y: 6}, {X: 14, Y: 6}, {X: 14, Y: 14}, {X: 6, Y: 14}}, Closed: true},
	}
	for _, rule := range []ClipRule{ClipNonZero, ClipEvenOdd} {
		region := newClipRegion(path, rule)
		if !region.bounds.valid || region.bounds.minX != 2 || region.bounds.minY != 2 ||
			region.bounds.maxX != 18 || region.bounds.maxY != 18 {
			t.Fatalf("unexpected cached clip bounds: %+v", region.bounds)
		}
		if len(region.subpathBounds) != len(path) {
			t.Fatalf("cached subpath bounds = %d; want %d", len(region.subpathBounds), len(path))
		}
		for i, want := range []clipBounds{
			{minX: 2, minY: 2, maxX: 18, maxY: 18, valid: true},
			{minX: 6, minY: 6, maxX: 14, maxY: 14, valid: true},
		} {
			if got := region.subpathBounds[i]; got != want {
				t.Fatalf("subpath %d bounds = %+v; want %+v", i, got, want)
			}
		}
		for y := -1.0; y <= 21; y += 0.5 {
			for x := -1.0; x <= 21; x += 0.5 {
				want := pointInPath(path, x, y, rule)
				if got := clipContainsPaths([]ClipRegion{region}, x, y); got != want {
					t.Fatalf("clip result at (%g,%g), rule %d = %v, want %v", x, y, rule, got, want)
				}
			}
		}
	}
}

func TestClipContainsPathsUncachedAndEmptyRegions(t *testing.T) {
	path := []Subpath{{Points: []Point{{X: 1, Y: 1}, {X: 9, Y: 1}, {X: 9, Y: 9}, {X: 1, Y: 9}}}}
	uncached := ClipRegion{Path: path, Rule: ClipNonZero}
	if !clipContainsPaths([]ClipRegion{uncached}, 5, 5) {
		t.Fatal("uncached clip region should retain exact point-in-path behavior")
	}
	if clipContainsPaths([]ClipRegion{newClipRegion(nil, ClipNonZero)}, 5, 5) {
		t.Fatal("empty clip region must reject every point")
	}
}

func TestClipRestrictsPaintingAndIsSavedByGraphicsState(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	if err := state.Save(); err != nil { t.Fatal(err) }
	for _, point := range []Point{{2, 2}, {8, 2}, {8, 8}, {2, 8}} {
		if len(state.Path()) == 0 {
			if err := state.MoveTo(point.X, point.Y); err != nil { t.Fatal(err) }
		} else if err := state.LineTo(point.X, point.Y); err != nil { t.Fatal(err) }
	}
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	before := state.Path()
	if err := state.Clip(); err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(state.Path(), before) { t.Fatal("clip consumed or changed the current path") }

	state.NewPath()
	for _, point := range []Point{{0, 0}, {11, 0}, {11, 11}, {0, 11}} {
		if len(state.Path()) == 0 {
			if err := state.MoveTo(point.X, point.Y); err != nil { t.Fatal(err) }
		} else if err := state.LineTo(point.X, point.Y); err != nil { t.Fatal(err) }
	}
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(4, 4).A; got != 255 { t.Fatalf("inside clip alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(1, 1).A; got != 0 { t.Fatalf("outside clip alpha = %d; want 0", got) }

	if err := state.Restore(); err != nil { t.Fatal(err) }
	state.NewPath()
	for _, point := range []Point{{0, 0}, {11, 0}, {11, 11}, {0, 11}} {
		if len(state.Path()) == 0 {
			if err := state.MoveTo(point.X, point.Y); err != nil { t.Fatal(err) }
		} else if err := state.LineTo(point.X, point.Y); err != nil { t.Fatal(err) }
	}
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(1, 1).A; got != 255 { t.Fatalf("pixel outside restored clip alpha = %d; want 255", got) }
}

func TestInitClipRestoresDeviceRegionAndPreservesCurrentPath(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.RectClip(2, 2, 4, 4); err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(10, 10); err != nil { t.Fatal(err) }
	before := state.Path()
	if err := state.InitClip(); err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(state.Path(), before) { t.Fatal("initclip changed the current path") }
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	for _, point := range []struct{x, y int}{{1, 1}, {8, 8}} {
		if got := surface.RGBA().RGBAAt(point.x, point.y).A; got != 255 {
			t.Errorf("pixel (%d,%d) alpha after initclip = %d; want 255", point.x, point.y, got)
		}
	}
}

func TestClipEvenOddCreatesHoleForSameDirectionContours(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	for _, contour := range [][]Point{
		{{1,1},{11,1},{11,11},{1,11}},
		{{3,3},{9,3},{9,9},{3,9}},
	} {
		if err := state.MoveTo(contour[0].X, contour[0].Y); err != nil { t.Fatal(err) }
		for _, point := range contour[1:] { if err := state.LineTo(point.X, point.Y); err != nil { t.Fatal(err) } }
		if err := state.ClosePath(); err != nil { t.Fatal(err) }
	}
	if err := state.ClipEvenOdd(); err != nil { t.Fatal(err) }
	state.NewPath()
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(2, 2).A; got != 255 { t.Fatalf("even-odd clip interior alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(5, 5).A; got != 0 { t.Fatalf("even-odd clip hole alpha = %d; want 0", got) }
}

func TestMixedWindingClipIntersectionAndRestore(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	for _, contour := range [][]Point{
		{{1,1},{11,1},{11,11},{1,11}},
		{{3,3},{9,3},{9,9},{3,9}},
	} {
		for i, point := range contour {
			if i == 0 { err = state.MoveTo(point.X, point.Y) } else { err = state.LineTo(point.X, point.Y) }
			if err != nil { t.Fatal(err) }
		}
		if err := state.ClosePath(); err != nil { t.Fatal(err) }
	}
	if err := state.ClipEvenOdd(); err != nil { t.Fatal(err) }
	if err := state.Save(); err != nil { t.Fatal(err) }
	state.NewPath()
	for _, point := range []Point{{2,2},{10,2},{10,10},{2,10}} { if len(state.Path()) == 0 { err = state.MoveTo(point.X, point.Y) } else { err = state.LineTo(point.X, point.Y) }; if err != nil { t.Fatal(err) } }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	state.NewPath()
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(2, 2).A; got != 255 { t.Fatalf("mixed-rule intersection interior alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(5, 5).A; got != 0 { t.Fatalf("mixed-rule intersection hole alpha = %d; want 0", got) }
	if got := surface.RGBA().RGBAAt(10, 10).A; got != 0 { t.Fatalf("second clip outside alpha = %d; want 0", got) }
	if err := state.Restore(); err != nil { t.Fatal(err) }
	state.NewPath()
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(10, 10).A; got != 255 { t.Fatalf("restored even-odd clip alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(5, 5).A; got != 0 { t.Fatalf("restored even-odd hole alpha = %d; want 0", got) }
}

func TestBezierClipUsesFlattenedGeometryUnderCTM(t *testing.T) {
	cases := []struct {
		name string
		matrix Matrix
		outsideX, outsideY int
		insideX, insideY int
	}{
		{name: "identity", matrix: Identity(), outsideX: 6, outsideY: 2, insideX: 6, insideY: 7},
		{name: "scaled-translated", matrix: Matrix{A: 1.5, D: 1.5, TX: 1, TY: 1}, outsideX: 10, outsideY: 4, insideX: 10, insideY: 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(32, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetCTM(tc.matrix); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 8); err != nil { t.Fatal(err) }
			if err := state.CurveTo(2, 2, 10, 2, 10, 8); err != nil { t.Fatal(err) }
			for _, point := range []Point{{10,10},{2,10}} {
				if err := state.LineTo(point.X, point.Y); err != nil { t.Fatal(err) }
			}
			if err := state.ClosePath(); err != nil { t.Fatal(err) }
			if err := state.Clip(); err != nil { t.Fatal(err) }
			state.NewPath()
			for i, point := range []Point{{-1,-1},{21,-1},{21,21},{-1,21}} {
				if i == 0 { err = state.MoveTo(point.X, point.Y) } else { err = state.LineTo(point.X, point.Y) }
				if err != nil { t.Fatal(err) }
			}
			if err := state.ClosePath(); err != nil { t.Fatal(err) }
			if err := state.Fill(); err != nil { t.Fatal(err) }
			if got := surface.RGBA().RGBAAt(tc.outsideX, tc.outsideY).A; got != 0 {
				t.Fatalf("pixel above cubic boundary alpha = %d; want 0", got)
			}
			if got := surface.RGBA().RGBAAt(tc.insideX, tc.insideY).A; got != 255 {
				t.Fatalf("pixel below cubic boundary alpha = %d; want 255", got)
			}
			operations := state.Operations()
			if len(operations) != 1 || len(operations[0].ClipPaths) != 1 {
				t.Fatalf("paint operation clip snapshot = %#v; want one clip region", operations)
			}
			foundCubic := false
			for _, segment := range operations[0].ClipPaths[0].Path[0].Segments {
				if segment.Command == PathSegmentCubic { foundCubic = true; break }
			}
			if !foundCubic { t.Fatal("clip snapshot lost its native cubic segment") }
		})
	}
}

func TestBezierClipStoresDeviceSpaceGeometryForAffineTransforms(t *testing.T) {
	cases := []struct {
		name string
		matrix Matrix
	}{
		{name: "rotation", matrix: Matrix{A: 0, B: 1, C: -1, D: 0, TX: 24, TY: 4}},
		{name: "shear", matrix: Matrix{A: 1, B: 0.25, C: 0.5, D: 1, TX: 2, TY: 3}},
		{name: "nonuniform-scale", matrix: Matrix{A: 2, D: 0.5, TX: 1, TY: 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 64)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetCTM(tc.matrix); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 8); err != nil { t.Fatal(err) }
			if err := state.CurveTo(2, 2, 10, 2, 10, 8); err != nil { t.Fatal(err) }
			if err := state.LineTo(2, 10); err != nil { t.Fatal(err) }
			if err := state.ClosePath(); err != nil { t.Fatal(err) }
			if err := state.Clip(); err != nil { t.Fatal(err) }
			state.NewPath()
			if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
			if err := state.LineTo(3, 1); err != nil { t.Fatal(err) }
			if err := state.LineTo(3, 3); err != nil { t.Fatal(err) }
			if err := state.ClosePath(); err != nil { t.Fatal(err) }
			if err := state.Fill(); err != nil { t.Fatal(err) }
			operations := state.Operations()
			if len(operations) != 1 || len(operations[0].ClipPaths) != 1 || len(operations[0].ClipPaths[0].Path) != 1 {
				t.Fatalf("paint operations = %#v; want one operation with one clip subpath", operations)
			}
			path := operations[0].ClipPaths[0].Path[0]
			if got, want := path.Points[0], tc.matrix.Transform(Point{X: 2, Y: 8}); got != want {
				t.Fatalf("transformed clip start = %#v; want %#v", got, want)
			}
			if len(path.Segments) == 0 || path.Segments[0].Command != PathSegmentCubic {
				t.Fatalf("clip segments = %#v; want native cubic as first segment", path.Segments)
			}
			if got, want := path.Segments[0].Control1, tc.matrix.Transform(Point{X: 2, Y: 2}); got != want {
				t.Fatalf("transformed first cubic control = %#v; want %#v", got, want)
			}
			if got, want := path.Segments[0].Control2, tc.matrix.Transform(Point{X: 10, Y: 2}); got != want {
				t.Fatalf("transformed second cubic control = %#v; want %#v", got, want)
			}
		})
	}
}

func TestClipWithEmptyPathProducesEmptyClip(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	if err := state.RectFill(0, 0, 4, 4); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(1, 1).A; got != 0 { t.Fatalf("empty clip painted alpha %d; want 0", got) }
}

func TestCurveToAppendsFiniteBezierPoints(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.MoveTo(2, 20); err != nil { t.Fatal(err) }
	if err := state.CurveTo(2, 2, 20, 2, 20, 20); err != nil { t.Fatal(err) }
	path := state.Path()
	if len(path) != 1 || len(path[0].Points) < 3 || len(path[0].Points) > 4097 { t.Fatalf("curve path point count = %d; want adaptive points (3..4097)", len(path[0].Points)) }
	if path[0].Points[0] != (Point{2, 20}) || path[0].Points[len(path[0].Points)-1] != (Point{20, 20}) { t.Fatalf("curve endpoints = %+v", path[0].Points) }
	if len(path[0].Segments) != 1 || path[0].Segments[0].Command != 'C' || path[0].Segments[0].End != (Point{20, 20}) { t.Fatalf("native curve segments = %+v", path[0].Segments) }
	mid := path[0].Points[len(path[0].Points)/2]
	if mid.Y >= 20 || mid.Y <= 2 { t.Fatalf("curve midpoint = %+v; want interior Y", mid) }
	if err := state.CurveTo(21, 20, 22, 20, 23, 20); err != nil { t.Fatalf("consecutive curveto = %v; want success", err) }
	if got := state.Path()[0].Points[len(state.Path()[0].Points)-1]; got != (Point{23, 20}) { t.Fatalf("consecutive curve endpoint = %+v; want (23,20)", got) }
	if err := state.CurveTo(1, 1, 2, 2, math.NaN(), 3); !errors.Is(err, ErrInvalidNumber) { t.Fatalf("non-finite curve = %v", err) }
}

func TestCurveToRequiresCurrentPoint(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if got := state.current; got != -1 { t.Fatalf("initial current subpath = %d; want -1", got) }
	if err := state.CurveTo(1, 1, 2, 2, 3, 3); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("curveto without moveto = %v; want ErrNoCurrentPoint", err)
	}
}

func TestCurveToKeepsFlatBezierAsSingleSegment(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
	if err := state.CurveTo(2, 2, 3, 3, 4, 4); err != nil { t.Fatal(err) }
	points := state.Path()[0].Points
	if len(points) != 2 { t.Fatalf("flat curve emitted %d points; want 2", len(points)) }
	if points[1] != (Point{4, 4}) { t.Fatalf("flat curve endpoint = %+v; want (4,4)", points[1]) }
}

func TestCurveToRejectsOverflowWithoutMutatingPath(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.MoveTo(-math.MaxFloat64, 0); err != nil { t.Fatal(err) }
	if err := state.CurveTo(0, 1, 1, 1, math.MaxFloat64, 0); !errors.Is(err, ErrInvalidNumber) { t.Fatalf("overflowing curve = %v; want ErrInvalidNumber", err) }
	if got := len(state.Path()[0].Points); got != 1 { t.Fatalf("failed curve mutated path with %d points; want original point only", got) }
}

func TestFillEvenOddPreservesNestedSameDirectionHole(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	for _, rect := range [][4]float64{{1, 1, 10, 10}, {3, 3, 6, 6}} {
		if err := state.MoveTo(rect[0], rect[1]); err != nil { t.Fatal(err) }
		if err := state.LineTo(rect[0]+rect[2], rect[1]); err != nil { t.Fatal(err) }
		if err := state.LineTo(rect[0]+rect[2], rect[1]+rect[3]); err != nil { t.Fatal(err) }
		if err := state.LineTo(rect[0], rect[1]+rect[3]); err != nil { t.Fatal(err) }
		if err := state.ClosePath(); err != nil { t.Fatal(err) }
	}
	if err := state.FillEvenOdd(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(2, 9); got != (color.RGBA{A: 255}) { t.Fatalf("ring pixel = %+v; want opaque black", got) }
	if got := surface.RGBA().RGBAAt(6, 6); got.A != 0 { t.Fatalf("hole pixel = %+v; want transparent", got) }
	operations := state.Operations()
	if len(operations) != 1 || !operations[0].Fill || operations[0].FillRule != ClipEvenOdd { t.Fatalf("paint operation did not preserve even-odd fill rule: %+v", operations) }
}

func TestStrokeLineCapsRasterizeAndRecord(t *testing.T) {
	for _, test := range []struct{name string; cap int; wantEndpoint bool}{
		{name:"butt",cap:0,wantEndpoint:false}, {name:"round",cap:1,wantEndpoint:true}, {name:"square",cap:2,wantEndpoint:true},
	} {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(12,10); if err!=nil { t.Fatal(err) }
			state,err:=NewState(surface); if err!=nil { t.Fatal(err) }
			if err:=state.SetLineWidth(4); err!=nil { t.Fatal(err) }
			if err:=state.SetLineCap(test.cap); err!=nil { t.Fatal(err) }
			if err:=state.MoveTo(3,5); err!=nil { t.Fatal(err) }
			if err:=state.LineTo(8,5); err!=nil { t.Fatal(err) }
			if err:=state.Stroke(); err!=nil { t.Fatal(err) }
			got:=surface.RGBA().RGBAAt(2,5).A!=0
			if got!=test.wantEndpoint { t.Fatalf("pixel before endpoint = %v; want %v",got,test.wantEndpoint) }
			ops:=state.Operations()
			if len(ops)!=1 || ops[0].LineCap!=test.cap { t.Fatalf("recorded line cap = %+v; want %d",ops,test.cap) }
		})
	}
}

func TestLineCapGraphicsStateValidationAndRestore(t *testing.T) {
	surface,err:=raster.NewSurface(2,2); if err!=nil { t.Fatal(err) }
	state,err:=NewState(surface); if err!=nil { t.Fatal(err) }
	if state.LineCap()!=0 { t.Fatalf("default cap = %d; want butt",state.LineCap()) }
	if err:=state.Save(); err!=nil { t.Fatal(err) }
	if err:=state.SetLineCap(2); err!=nil { t.Fatal(err) }
	if err:=state.Restore(); err!=nil { t.Fatal(err) }
	if state.LineCap()!=0 { t.Fatalf("restored cap = %d; want 0",state.LineCap()) }
	for _,cap:=range []int{-1,3} { if err:=state.SetLineCap(cap); !errors.Is(err,ErrInvalidLineCap) { t.Fatalf("SetLineCap(%d) error = %v",cap,err) } }
}


func TestStrokeLineCapsOnDegenerateSubpaths(t *testing.T) {
	for _, test := range []struct{name string; cap int; wantPaint bool}{
		{name:"butt",cap:0,wantPaint:false},
		{name:"round",cap:1,wantPaint:true},
		{name:"square",cap:2,wantPaint:true},
	} {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(10,10); if err!=nil { t.Fatal(err) }
			state,err:=NewState(surface); if err!=nil { t.Fatal(err) }
			if err:=state.SetLineWidth(4); err!=nil { t.Fatal(err) }
			if err:=state.SetLineCap(test.cap); err!=nil { t.Fatal(err) }
			if err:=state.MoveTo(5,5); err!=nil { t.Fatal(err) }
			if err:=state.Stroke(); err!=nil { t.Fatal(err) }
			got:=surface.RGBA().RGBAAt(5,5).A!=0
			if got!=test.wantPaint { t.Fatalf("degenerate subpath painted = %v; want %v",got,test.wantPaint) }
		})
	}
}


func TestStrokeLineJoinsRasterizeAndRecord(t *testing.T) {
	for _,test:=range []struct{name string; join int; wantOuterMiterPixel bool}{
		{name:"miter",join:0,wantOuterMiterPixel:true},
		{name:"round",join:1,wantOuterMiterPixel:true},
		{name:"bevel",join:2,wantOuterMiterPixel:false},
	} {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(17,12);if err!=nil{t.Fatal(err)}
			state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
			if err:=state.SetLineWidth(4);err!=nil{t.Fatal(err)}
			if err:=state.SetLineJoin(test.join);err!=nil{t.Fatal(err)}
			if err:=state.MoveTo(3,8);err!=nil{t.Fatal(err)}
			if err:=state.LineTo(8,3);err!=nil{t.Fatal(err)}
			if err:=state.LineTo(13,8);err!=nil{t.Fatal(err)}
			if err:=state.Stroke();err!=nil{t.Fatal(err)}
			got:=surface.RGBA().RGBAAt(8,1).A!=0
			if got!=test.wantOuterMiterPixel{t.Fatalf("outer join pixel = %v; want %v",got,test.wantOuterMiterPixel)}
			ops:=state.Operations()
			if len(ops)!=1||ops[0].LineJoin!=test.join{t.Fatalf("paint operation line join = %+v; want %d",ops,test.join)}
		})
	}
}

func TestLineJoinGraphicsStateValidationAndRestore(t *testing.T) {
	surface,err:=raster.NewSurface(2,2);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if state.LineJoin()!=0{t.Fatalf("default join = %d; want miter",state.LineJoin())}
	if state.MiterLimit()!=10{t.Fatalf("default miter limit = %v; want 10",state.MiterLimit())}
	if err:=state.Save();err!=nil{t.Fatal(err)}
	if err:=state.SetLineJoin(2);err!=nil{t.Fatal(err)}
	if err:=state.SetMiterLimit(2);err!=nil{t.Fatal(err)}
	if err:=state.Restore();err!=nil{t.Fatal(err)}
	if state.LineJoin()!=0{t.Fatalf("restored join = %d; want miter",state.LineJoin())}
	if state.MiterLimit()!=10{t.Fatalf("restored miter limit = %v; want 10",state.MiterLimit())}
	for _,join:=range []int{-1,3}{if err:=state.SetLineJoin(join);!errors.Is(err,ErrInvalidLineJoin){t.Fatalf("SetLineJoin(%d) error = %v",join,err)}}
}


func TestStrokeLineJoinOffscreenCoordinatesStayBounded(t *testing.T) {
	surface,err:=raster.NewSurface(8,8);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(3);err!=nil{t.Fatal(err)}
	if err:=state.SetLineJoin(0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1e100,1e100);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(1e100+1e90,1e100+2e90);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(1e100+2e90,1e100);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	for y:=0;y<8;y++{for x:=0;x<8;x++{if got:=surface.RGBA().RGBAAt(x,y);got.A!=0{t.Fatalf("offscreen join unexpectedly painted pixel (%d,%d): %+v",x,y,got)}}}
}

func TestDashPatternRasterizationAndPhase(t *testing.T) {
	for _, test := range []struct { name string; phase float64; onX, offX int }{
		{name:"zero phase", phase:0, onX:3, offX:6},
		{name:"positive phase", phase:1, onX:3, offX:4},
		{name:"negative phase wraps", phase:-1, onX:3, offX:2},
	} {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(18,8);if err!=nil{t.Fatal(err)}
			state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
			if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
			if err:=state.SetDash([]float64{3,2},test.phase);err!=nil{t.Fatal(err)}
			if err:=state.MoveTo(2,4);err!=nil{t.Fatal(err)}
			if err:=state.LineTo(16,4);err!=nil{t.Fatal(err)}
			if err:=state.Stroke();err!=nil{t.Fatal(err)}
			if got:=surface.RGBA().RGBAAt(test.onX,4).A;got==0{t.Fatalf("expected on pixel x=%d to be painted",test.onX)}
			if got:=surface.RGBA().RGBAAt(test.offX,4).A;got!=0{t.Fatalf("expected off pixel x=%d to be transparent, alpha=%d",test.offX,got)}
			ops:=state.Operations()
			if len(ops)!=1||!reflect.DeepEqual(ops[0].DashArray,[]float64{3,2})||ops[0].DashPhase!=test.phase{t.Fatalf("recorded dash state = %+v",ops)}
		})
	}
}

func TestDashPathNormalizesPhaseAcrossPatternCycles(t *testing.T) {
	path := []Subpath{{Points: []Point{{X: 0, Y: 4}, {X: 25, Y: 4}}}}
	tests := []struct {
		name  string
		phase float64
		want  []Subpath
	}{
		{
			name:  "positive phase within first on interval",
			phase: 0.5,
			want: []Subpath{
				{Points: []Point{{0, 4}, {2.5, 4}}},
				{Points: []Point{{4.5, 4}, {7.5, 4}}},
				{Points: []Point{{9.5, 4}, {12.5, 4}}},
				{Points: []Point{{14.5, 4}, {17.5, 4}}},
				{Points: []Point{{19.5, 4}, {22.5, 4}}},
				{Points: []Point{{24.5, 4}, {25, 4}}},
			},
		},
		{
			name:  "positive phase beyond two cycles",
			phase: 10.5,
			want: []Subpath{
				{Points: []Point{{0, 4}, {2.5, 4}}},
				{Points: []Point{{4.5, 4}, {7.5, 4}}},
				{Points: []Point{{9.5, 4}, {12.5, 4}}},
				{Points: []Point{{14.5, 4}, {17.5, 4}}},
				{Points: []Point{{19.5, 4}, {22.5, 4}}},
				{Points: []Point{{24.5, 4}, {25, 4}}},
			},
		},
		{
			name:  "negative phase wraps to same position",
			phase: -4.5,
			want: []Subpath{
				{Points: []Point{{0, 4}, {2.5, 4}}},
				{Points: []Point{{4.5, 4}, {7.5, 4}}},
				{Points: []Point{{9.5, 4}, {12.5, 4}}},
				{Points: []Point{{14.5, 4}, {17.5, 4}}},
				{Points: []Point{{19.5, 4}, {22.5, 4}}},
				{Points: []Point{{24.5, 4}, {25, 4}}},
			},
		},
		{
			name:  "phase exactly at on-to-off boundary",
			phase: 3,
			want: []Subpath{
				{Points: []Point{{2, 4}, {5, 4}}},
				{Points: []Point{{7, 4}, {10, 4}}},
				{Points: []Point{{12, 4}, {15, 4}}},
				{Points: []Point{{17, 4}, {20, 4}}},
				{Points: []Point{{22, 4}, {25, 4}}},
			},
		},
		{
			name:  "negative phase at equivalent boundary",
			phase: -2,
			want: []Subpath{
				{Points: []Point{{2, 4}, {5, 4}}},
				{Points: []Point{{7, 4}, {10, 4}}},
				{Points: []Point{{12, 4}, {15, 4}}},
				{Points: []Point{{17, 4}, {20, 4}}},
				{Points: []Point{{22, 4}, {25, 4}}},
			},
		},
		{
			name:  "phase beyond cycle at equivalent boundary",
			phase: 8,
			want: []Subpath{
				{Points: []Point{{2, 4}, {5, 4}}},
				{Points: []Point{{7, 4}, {10, 4}}},
				{Points: []Point{{12, 4}, {15, 4}}},
				{Points: []Point{{17, 4}, {20, 4}}},
				{Points: []Point{{22, 4}, {25, 4}}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := DashPath(path, []float64{3, 2}, test.phase, Identity())
			if len(got) != len(test.want) {
				t.Fatalf("DashPath phase %g produced %d runs; want %d: %#v", test.phase, len(got), len(test.want), got)
			}
			const tolerance = 1e-9
			for run := range test.want {
				if got[run].Closed != test.want[run].Closed || len(got[run].Points) != len(test.want[run].Points) {
					t.Fatalf("DashPath phase %g run %d = %#v; want %#v", test.phase, run, got[run], test.want[run])
				}
				for point := range test.want[run].Points {
					actual, expected := got[run].Points[point], test.want[run].Points[point]
					if math.Abs(actual.X-expected.X) > tolerance || math.Abs(actual.Y-expected.Y) > tolerance {
						t.Fatalf("DashPath phase %g run %d point %d = %#v; want %#v (tolerance %g)", test.phase, run, point, actual, expected, tolerance)
					}
				}
			}
		})
	}
}

func TestDashGraphicsStateValidationAndRestore(t *testing.T) {
	surface,err:=raster.NewSurface(2,2);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if pattern,phase:=state.Dash();len(pattern)!=0||phase!=0{t.Fatalf("default dash = %v, %v; want solid",pattern,phase)}
	if err:=state.Save();err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{2,1,0},-0.5);err!=nil{t.Fatal(err)}
	if err:=state.Restore();err!=nil{t.Fatal(err)}
	if pattern,phase:=state.Dash();len(pattern)!=0||phase!=0{t.Fatalf("restored dash = %v, %v; want solid",pattern,phase)}
	if err:=state.SetDash(nil,7);err!=nil{t.Fatalf("empty pattern should select solid stroke: %v",err)}
	for _,test:=range []struct{name string;pattern []float64;phase float64}{
		{name:"negative length",pattern:[]float64{2,-1},phase:0},
		{name:"nan length",pattern:[]float64{math.NaN(),1},phase:0},
		{name:"infinite length",pattern:[]float64{math.Inf(1),1},phase:0},
		{name:"zero total",pattern:[]float64{0,0},phase:0},
		{name:"nan phase",pattern:[]float64{1,1},phase:math.NaN()},
		{name:"infinite phase",pattern:[]float64{1,1},phase:math.Inf(1)},
	} {
		t.Run(test.name,func(t *testing.T){if err:=state.SetDash(test.pattern,test.phase);!errors.Is(err,ErrInvalidDashPattern)&&!errors.Is(err,ErrInvalidNumber){t.Fatalf("SetDash error = %v; want dash/number error",err)}})
	}
}

func TestDashedClosedPathAndOddPattern(t *testing.T) {
	surface,err:=raster.NewSurface(16,16);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{100},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(3,3);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(12,3);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(12,12);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(3,12);err!=nil{t.Fatal(err)}
	if err:=state.ClosePath();err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	for _,p:=range []image.Point{{7,3},{12,7},{7,12},{3,7}}{if got:=surface.RGBA().RGBAAt(p.X,p.Y).A;got==0{t.Fatalf("continuous closed dash missing at %v",p)}}
	odd:=State{dashArray:[]float64{2,1,3},dashPhase:0}
	runs:=odd.dashedSubpaths(Subpath{Points:[]Point{{0,0},{12,0}}})
	if len(runs)<2{t.Fatalf("odd dash pattern produced %d runs; want alternating on runs",len(runs))}
}

// TestDashPathUsesCompensatedMetricForNearlySingularCTM verifies that
// flattened and native line paths measure dashes in the same user-space metric
// even when the CTM determinant is smaller than the old absolute cutoff.
func TestDashPathUsesCompensatedMetricForNearlySingularCTM(t *testing.T) {
	ctm := Matrix{A: 1, B: 1, C: 1, D: math.Nextafter(1, 2)}
	devicePath := Subpath{Points: []Point{{X: 0, Y: 0}, {X: 1, Y: 1}}}
	nativePath := Subpath{
		Points:   []Point{{X: 0, Y: 0}, {X: 1, Y: 1}},
		Segments: []PathSegment{{Command: PathSegmentLine, End: Point{X: 1, Y: 1}}},
	}
	pattern := []float64{0.25, 0.25}
	flattened := DashPath([]Subpath{devicePath}, pattern, 0, ctm)
	native := DashPath([]Subpath{nativePath}, pattern, 0, ctm)
	want := []Subpath{
		{Points: []Point{{X: 0, Y: 0}, {X: 0.25, Y: 0.25}}},
		{Points: []Point{{X: 0.5, Y: 0.5}, {X: 0.75, Y: 0.75}}},
	}
	for name, got := range map[string][]Subpath{"flattened": flattened, "native": native} {
		t.Run(name, func(t *testing.T) {
			if len(got) != len(want) {
				t.Fatalf("dash run count = %d; want %d: %#v", len(got), len(want), got)
			}
			for i := range want {
				if len(got[i].Points) != len(want[i].Points) {
					t.Fatalf("run %d point count = %d; want %d: %#v", i, len(got[i].Points), len(want[i].Points), got[i])
				}
				for j := range want[i].Points {
					if math.Abs(got[i].Points[j].X-want[i].Points[j].X) > 1e-12 ||
						math.Abs(got[i].Points[j].Y-want[i].Points[j].Y) > 1e-12 {
						t.Fatalf("run %d point %d = %+v; want %+v", i, j, got[i].Points[j], want[i].Points[j])
					}
				}
			}
		})
	}
}

// TestDashPathUsesDeviceMetricForSingularCTM keeps flattened and native
// paths consistent when the CTM has no inverse and user-space dash lengths
// cannot be recovered from device-space geometry.
func TestDashPathUsesDeviceMetricForSingularCTM(t *testing.T) {
	ctm := Matrix{A: 1, B: 2, C: 2, D: 4}
	devicePath := Subpath{Points: []Point{{X: 0, Y: 0}, {X: 8, Y: 0}}}
	nativePath := Subpath{
		Points:   []Point{{X: 0, Y: 0}, {X: 8, Y: 0}},
		Segments: []PathSegment{{Command: PathSegmentLine, End: Point{X: 8, Y: 0}}},
	}
	pattern := []float64{2, 2}
	flattened := DashPath([]Subpath{devicePath}, pattern, 0, ctm)
	native := DashPath([]Subpath{nativePath}, pattern, 0, ctm)
	want := []Subpath{
		{Points: []Point{{X: 0, Y: 0}, {X: 2, Y: 0}}},
		{Points: []Point{{X: 4, Y: 0}, {X: 6, Y: 0}}},
	}
	for name, got := range map[string][]Subpath{"flattened": flattened, "native": native} {
		t.Run(name, func(t *testing.T) {
			if len(got) != len(want) {
				t.Fatalf("dash run count = %d; want %d: %#v", len(got), len(want), got)
			}
			for i := range want {
				if len(got[i].Points) != len(want[i].Points) {
					t.Fatalf("run %d point count = %d; want %d: %#v", i, len(got[i].Points), len(want[i].Points), got[i])
				}
				for j := range want[i].Points {
					if got[i].Points[j] != want[i].Points[j] {
						t.Fatalf("run %d point %d = %+v; want %+v", i, j, got[i].Points[j], want[i].Points[j])
					}
				}
			}
		})
	}
}

func TestDashPathExpandsOddLengthPatternAsRepeatedAlternation(t *testing.T) {
	path := []Subpath{{Points: []Point{{X: 0, Y: 2}, {X: 24, Y: 2}}}}
	got := DashPath(path, []float64{2, 1, 3}, 0, Identity())
	want := []Subpath{
		{Points: []Point{{0, 2}, {2, 2}}},
		{Points: []Point{{3, 2}, {6, 2}}},
		{Points: []Point{{8, 2}, {9, 2}}},
		{Points: []Point{{12, 2}, {14, 2}}},
		{Points: []Point{{15, 2}, {18, 2}}},
		{Points: []Point{{20, 2}, {21, 2}}},
	}
	if len(got) != len(want) {
		t.Fatalf("odd-length dash pattern produced %d runs; want %d: %#v", len(got), len(want), got)
	}
	const tolerance = 1e-9
	for run := range want {
		if len(got[run].Points) != 2 {
			t.Fatalf("odd-length dash run %d has %d points; want 2: %#v", run, len(got[run].Points), got[run])
		}
		for point := range want[run].Points {
			actual, expected := got[run].Points[point], want[run].Points[point]
			if math.Abs(actual.X-expected.X) > tolerance || math.Abs(actual.Y-expected.Y) > tolerance {
				t.Fatalf("odd-length dash run %d point %d = %#v; want %#v", run, point, actual, expected)
			}
		}
	}
}

func TestDashPathZeroLengthEntriesAtExactPhaseBoundaries(t *testing.T) {
	path := Subpath{Points: []Point{{0, 2}, {12, 2}}}
	tests := []struct {
		name string
		phase float64
		want []Subpath
	}{
		{name: "after initial zero on and first off", phase: 2, want: []Subpath{
			{Points: []Point{{0, 2}, {3, 2}}},
			{Points: []Point{{6, 2}, {9, 2}}},
		}},
		{name: "after positive on before trailing off", phase: 5, want: []Subpath{
			{Points: []Point{{3, 2}, {6, 2}}},
			{Points: []Point{{9, 2}, {12, 2}}},
		}},
		{name: "exactly one complete cycle", phase: 6, want: []Subpath{
			{Points: []Point{{2, 2}, {5, 2}}},
			{Points: []Point{{8, 2}, {11, 2}}},
		}},
		{name: "negative phase at zero-entry boundary", phase: -4, want: []Subpath{
			{Points: []Point{{0, 2}, {3, 2}}},
			{Points: []Point{{6, 2}, {9, 2}}},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, native := range []bool{false, true} {
				variant := "flattened"
				candidate := path
				if native {
					variant = "native line"
					candidate.Segments = []PathSegment{{Command: PathSegmentLine, End: Point{12, 2}}}
				}
				t.Run(variant, func(t *testing.T) {
					got := DashPath([]Subpath{candidate}, []float64{0, 2, 3, 1}, tc.phase, Identity())
					if len(got) != len(tc.want) {
						t.Fatalf("phase %g produced %d runs; want %d: %+v", tc.phase, len(got), len(tc.want), got)
					}
					for i := range tc.want {
						if len(got[i].Points) != 2 || math.Abs(got[i].Points[0].X-tc.want[i].Points[0].X)>1e-9 ||
							math.Abs(got[i].Points[1].X-tc.want[i].Points[1].X)>1e-9 {
							t.Fatalf("phase %g run %d = %+v; want %+v", tc.phase, i, got[i], tc.want[i])
						}
					}
				})
			}
		})
	}
}

func TestDashPathZeroLengthEntriesPreserveAlternation(t *testing.T) {
	tests := []struct {
		name    string
		pattern []float64
		length  float64
		want    []Subpath
	}{
		{
			name: "zero on entries produce no visible runs",
			pattern: []float64{0, 2},
			length: 8,
			want: nil,
		},
		{
			name: "zero off entries merge adjacent on intervals",
			pattern: []float64{2, 0},
			length: 8,
			want: []Subpath{{Points: []Point{{0, 2}, {2, 2}, {4, 2}, {6, 2}, {8, 2}}}},
		},
		{
			name: "zero initial on and ordinary gaps keep alternating",
			pattern: []float64{0, 2, 3, 1},
			length: 24,
			want: []Subpath{
				{Points: []Point{{2, 2}, {5, 2}}},
				{Points: []Point{{8, 2}, {11, 2}}},
				{Points: []Point{{14, 2}, {17, 2}}},
				{Points: []Point{{20, 2}, {23, 2}}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, native := range []bool{false, true} {
				kind := "flattened"
				path := Subpath{Points: []Point{{0, 2}, {test.length, 2}}}
				if native {
					kind = "native line"
					path.Segments = []PathSegment{{Command: PathSegmentLine, End: Point{test.length, 2}}}
				}
				t.Run(kind, func(t *testing.T) {
					got := DashPath([]Subpath{path}, test.pattern, 0, Identity())
					if len(got) != len(test.want) {
						t.Fatalf("DashPath produced %d runs; want %d: %#v", len(got), len(test.want), got)
					}
					const tolerance = 1e-9
					for run := range test.want {
						wantSegments := len(test.want[run].Segments)
						if native { wantSegments = len(test.want[run].Points) - 1 }
						if len(got[run].Points) != len(test.want[run].Points) || len(got[run].Segments) != wantSegments {
							t.Fatalf("run %d = %#v; want %#v points and %d segments", run, got[run], test.want[run], wantSegments)
						}
						for point := range test.want[run].Points {
							actual, expected := got[run].Points[point], test.want[run].Points[point]
							if math.Abs(actual.X-expected.X) > tolerance || math.Abs(actual.Y-expected.Y) > tolerance {
								t.Fatalf("run %d point %d = %#v; want %#v", run, point, actual, expected)
							}
						}
					}
				})
			}
		})
	}
}

func TestDashPatternZeroLengthGapsRemainContinuous(t *testing.T) {
	surface,err:=raster.NewSurface(16,8);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{3,0},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(2,4);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(14,4);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	for x:=3;x<13;x++{if got:=surface.RGBA().RGBAAt(x,4).A;got==0{t.Fatalf("zero-length gaps introduced a false break at x=%d",x)}}
}

func TestDashPhaseRestartsForEachSubpath(t *testing.T) {
	surface,err:=raster.NewSurface(16,12);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{3,2},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(2,2);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(5,2);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(2,8);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(5,8);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	if got:=surface.RGBA().RGBAAt(3,2).A;got==0{t.Fatal("first subpath did not begin with an on dash")}
	if got:=surface.RGBA().RGBAAt(3,8).A;got==0{t.Fatal("dash phase was not restarted for second subpath")}
}

func TestDashRasterizationUsesUserSpaceUnderNonUniformCTM(t *testing.T) {
	surface,err:=raster.NewSurface(28,10);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetCTM(Matrix{A:2,D:1});err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{2,2},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1,4);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(11,4);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	// The first two user-space units occupy four device pixels after the
	// x2 CTM scale. A device-space dash implementation would already have
	// switched off by x=5.
	if got:=surface.RGBA().RGBAAt(5,4).A;got==0{t.Fatal("scaled user-space on interval ended too early")}
	if got:=surface.RGBA().RGBAAt(7,4).A;got!=0{t.Fatalf("scaled user-space gap was not preserved: alpha=%d",got)}
	if got:=surface.RGBA().RGBAAt(11,4).A;got==0{t.Fatal("second user-space on interval did not resume at scaled position")}
}

func TestDashRasterizationUsesInverseShearMetric(t *testing.T) {
	surface,err:=raster.NewSurface(32,20);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetCTM(Matrix{A:2,B:1,C:0,D:1});err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{2,2},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1,2);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(11,2);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	// The transformed segment has a device length sqrt(5) times its
	// user-space length. Its first on-run therefore extends beyond x=5.
	if got:=surface.RGBA().RGBAAt(5,5).A;got==0{t.Fatal("sheared user-space on interval ended too early")}
}

func TestDashMetricPreservesNearSingularShearedCTM(t *testing.T) {
	d := 1.0
	for i := 0; i < 4; i++ {
		d = math.Nextafter(d, math.Inf(1))
	}
	metric := newDashMetric(Matrix{A: 1, B: 1, C: 1, D: d})
	if !metric.valid {
		t.Fatal("finite nonzero determinant was classified as singular")
	}
	got := metric.vectorLength(1, 1)
	if math.Abs(got-1) > 1e-12 {
		t.Fatalf("near-singular shear did not recover the user-space unit vector: got %g, want 1", got)
	}
}

func TestDashMetricFallsBackForExactlySingularCTM(t *testing.T) {
	metric := newDashMetric(Matrix{A: 1, B: 2, C: 2, D: 4})
	if metric.valid {
		t.Fatal("exactly singular transform was marked invertible")
	}
	got := metric.vectorLength(3, 4)
	if got != 5 {
		t.Fatalf("singular-transform fallback length = %g, want device-space length 5", got)
	}
}

func TestDashMetricPreservesDeterminantBelowProductRounding(t *testing.T) {
	one := 1.0
	next := math.Nextafter(one, math.Inf(1))
	nextNext := math.Nextafter(next, math.Inf(1))
	metric := newDashMetric(Matrix{A: one, B: next, C: next, D: nextNext})
	if !metric.valid {
		t.Fatal("nonzero determinant lost when rounded products became equal")
	}
	got := metric.vectorLength(1, 1)
	if math.IsNaN(got) || math.IsInf(got, 0) || got < 1e15 {
		t.Fatalf("compensated near-singular inverse length = %g, want finite value above 1e15", got)
	}
}

func TestDashMetricAvoidsIntermediateOverflowAndUnderflow(t *testing.T) {
	t.Run("large vector cancellation", func(t *testing.T) {
		metric := newDashMetric(Matrix{A: 1, B: 1, C: -1, D: 1})
		got := metric.vectorLength(math.MaxFloat64, math.MaxFloat64)
		if !metric.valid || math.IsInf(got, 0) || math.Abs(got/math.MaxFloat64-1) > 1e-15 {
			t.Fatalf("inverse metric overflowed an intermediate: got %g, want MaxFloat64", got)
		}
	})

	t.Run("subnormal matrix scale", func(t *testing.T) {
		const scale = 1e-308
		metric := newDashMetric(Matrix{A: scale, B: scale, C: -scale, D: scale})
		got := metric.vectorLength(scale, scale)
		if !metric.valid || math.Abs(got-1) > 1e-14 {
			t.Fatalf("inverse metric lost a representable result at subnormal scale: got %g, want 1", got)
		}
	})
}

func TestDashMetricPreservesHighlyAnisotropicInvertibleCTM(t *testing.T) {
	metric := newDashMetric(Matrix{A: 1, D: 1e-16})
	got := metric.lineLength(Point{}, Point{Y: 1e-16})
	if math.Abs(got-1) > 1e-12 {
		t.Fatalf("inverse metric lost a valid highly anisotropic CTM: got user-space length %g, want 1", got)
	}
}

func TestDashRasterizationHandlesSmallUniformCTMScale(t *testing.T) {
	surface,err:=raster.NewSurface(14,9);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetCTM(Matrix{A:1e-8,D:1e-8});err!=nil{t.Fatal(err)}
	if err:=state.SetLineWidth(2);err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{2e8,2e8},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1e8,4e8);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(1e9,4e8);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	if got:=surface.RGBA().RGBAAt(1,4).A;got==0{t.Fatal("first scaled user-space dash was not painted")}
	if got:=surface.RGBA().RGBAAt(3,4).A;got!=0{t.Fatalf("small but well-conditioned CTM was treated as singular: alpha=%d",got)}
	if got:=surface.RGBA().RGBAAt(5,4).A;got==0{t.Fatal("second scaled user-space dash did not resume")}
}

func TestAffineSubpixelStrokePreservesSquareCapLength(t *testing.T) {
	surface, err := raster.NewSurface(6, 9)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 1e-8, D: 1e-8}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(2); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineCap(2); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1e8, 4e8); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(3e8, 4e8); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{1, 2} {
		if got := surface.RGBA().RGBAAt(x, 4).A; got == 0 {
			t.Fatalf("subpixel square-capped stroke missed interior pixel x=%d", x)
		}
	}
	for _, x := range []int{0, 3} {
		if got := surface.RGBA().RGBAAt(x, 4).A; got != 0 {
			t.Fatalf("sampling-width compensation extended square cap into x=%d (alpha=%d)", x, got)
		}
	}
}

func TestDashPathRejectsInvalidPatternsAndPhase(t *testing.T) {
	path:=[]Subpath{{Points:[]Point{{X:0,Y:0},{X:10,Y:0}}}}
	for _,tc:=range []struct{name string; pattern []float64; phase float64}{
		{name:"negative",pattern:[]float64{2,-1},phase:0},
		{name:"nan",pattern:[]float64{2,1},phase:math.NaN()},
		{name:"infinite",pattern:[]float64{2,math.Inf(1)},phase:0},
		{name:"all_zero",pattern:[]float64{0,0},phase:0},
	}{
		t.Run(tc.name,func(t *testing.T){
			if got:=DashPath(path,tc.pattern,tc.phase,Identity());len(got)!=0{t.Fatalf("invalid dash input produced %d runs",len(got))}
		})
	}
}

func TestDashPathNativeCubicZeroLengthGapsRemainContinuous(t *testing.T) {
	path := []Subpath{{
		Points: []Point{{X: 0, Y: 0}, {X: 10, Y: 0}},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: Point{X: 0, Y: 5},
			Control2: Point{X: 10, Y: 5},
			End: Point{X: 10, Y: 0},
		}},
	}}
	runs := DashPath(path, []float64{2, 0}, 0, Identity())
	if len(runs) != 1 {
		t.Fatalf("zero-length gaps split a native cubic into %d runs; want one continuous run: %+v", len(runs), runs)
	}
	if len(runs[0].Segments) < 2 {
		t.Fatalf("continuous cubic run contains only %d segment(s); want multiple native cubic pieces: %+v", len(runs[0].Segments), runs[0])
	}
	for i, segment := range runs[0].Segments {
		if segment.Command != PathSegmentCubic {
			t.Fatalf("segment %d command = %v; zero-length gaps must preserve cubic geometry: %+v", i, segment.Command, segment)
		}
	}
	if runs[0].Points[0] != (Point{X: 0, Y: 0}) ||
		runs[0].Points[len(runs[0].Points)-1] != (Point{X: 10, Y: 0}) {
		t.Fatalf("continuous run endpoints = %+v..%+v; want original cubic endpoints", runs[0].Points[0], runs[0].Points[len(runs[0].Points)-1])
	}
}

func TestDashMetricCubicLengthIsScaleInvariant(t *testing.T) {
	metric := newDashMetric(Identity())
	p0 := Point{}
	p1 := Point{X: 0, Y: 10}
	p2 := Point{X: 10, Y: 10}
	p3 := Point{X: 10, Y: 0}
	const scale = 1e-10
	large := metric.cubicLength(p0, p1, p2, p3, 1)
	small := metric.cubicLength(
		Point{X: p0.X * scale, Y: p0.Y * scale},
		Point{X: p1.X * scale, Y: p1.Y * scale},
		Point{X: p2.X * scale, Y: p2.Y * scale},
		Point{X: p3.X * scale, Y: p3.Y * scale},
		1,
	)
	rescaled := small / scale
	if math.Abs(rescaled-large) > 1e-7*large {
		t.Fatalf("cubic arc length changed under uniform coordinate scaling: large=%g, rescaled small=%g", large, rescaled)
	}
}

func TestDashPathPreservesTinyPositiveIntervalsForFlattenedAndNativeLines(t *testing.T) {
	const interval = 5e-13
	const length = 2.5e-11
	pathVariants := []struct {
		name string
		path Subpath
	}{
		{name: "flattened", path: Subpath{Points: []Point{{}, {X: length}}}},
		{name: "native", path: Subpath{
			Points: []Point{{}, {X: length}},
			Segments: []PathSegment{{Command: PathSegmentLine, End: Point{X: length}}},
		}},
	}
	for _, variant := range pathVariants {
		t.Run(variant.name, func(t *testing.T) {
			runs := DashPath([]Subpath{variant.path}, []float64{interval, interval}, 0, Identity())
			if len(runs) != 25 {
				t.Fatalf("tiny positive line dashes produced %d runs; want 25", len(runs))
			}
			for i, run := range runs {
				if len(run.Points) != 2 {
					t.Fatalf("run %d has %d points; want two endpoints: %+v", i, len(run.Points), run)
				}
				if math.Abs((run.Points[1].X-run.Points[0].X)-interval) > interval*1e-8 {
					t.Fatalf("run %d length = %.17g; want %.17g", i, run.Points[1].X-run.Points[0].X, interval)
				}
			}
		})
	}
}

func TestDashPathPreservesSubPicometerNativeDashIntervals(t *testing.T) {
	// Positive dash intervals below the geometric integration tolerance are
	// still real intervals and must not be treated as zero-length entries.
	for _, tc := range []struct {
		name string
		length float64
		wantRuns int
	}{
		{name: "25_periods", length: 2.5e-11, wantRuns: 25},
		{name: "50_periods", length: 5e-11, wantRuns: 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := Point{}
			end := Point{X: tc.length}
			path := []Subpath{{
				Points: []Point{start, end},
				Segments: []PathSegment{{
					Command: PathSegmentCubic,
					Control1: Point{X: tc.length / 3},
					Control2: Point{X: 2 * tc.length / 3},
					End: end,
				}},
			}}

			runs := DashPath(path, []float64{5e-13, 5e-13}, 0, Identity())
			if len(runs) != tc.wantRuns {
				if len(runs) > 0 {
					last := runs[len(runs)-1]
					t.Fatalf("tiny positive dash intervals produced %d runs; want %d; last run points=%d segments=%d start=%+v end=%+v", len(runs), tc.wantRuns, len(last.Points), len(last.Segments), last.Points[0], last.Segments[len(last.Segments)-1].End)
				}
				t.Fatalf("tiny positive dash intervals produced %d runs; want %d", len(runs), tc.wantRuns)
			}
			for i, run := range runs {
				if len(run.Segments) == 0 || run.Segments[0].Command != PathSegmentCubic {
					t.Fatalf("run %d did not preserve native cubic geometry: %+v", i, run)
				}
			}
		})
	}
}

func TestDashPathCarriesTinyDashPhaseAcrossNativeCubicSegments(t *testing.T) {
	const firstLength = 2.525e-11
	const secondLength = 2.475e-11
	mid := Point{X: firstLength}
	end := Point{X: firstLength + secondLength}
	path := []Subpath{{
		Points: []Point{{}, mid, end},
		Segments: []PathSegment{
			{
				Command: PathSegmentCubic,
				Control1: Point{X: firstLength / 3},
				Control2: Point{X: 2 * firstLength / 3},
				End: mid,
			},
			{
				Command: PathSegmentCubic,
				Control1: Point{X: firstLength + secondLength/3},
				Control2: Point{X: firstLength + 2*secondLength/3},
				End: end,
			},
		},
	}}
	runs := DashPath(path, []float64{5e-13, 5e-13}, 0, Identity())
	if len(runs) != 50 {
		t.Fatalf("tiny dash phase across adjacent cubics produced %d runs; want 50", len(runs))
	}
	// The segment boundary falls halfway through an on interval. That dash
	// must remain one run containing native pieces from both source cubics.
	foundCrossSegmentRun := false
	for i, run := range runs {
		if len(run.Segments) > 1 {
			foundCrossSegmentRun = true
			for j, segment := range run.Segments {
				if segment.Command != PathSegmentCubic {
					t.Fatalf("run %d segment %d lost native cubic geometry: %+v", i, j, segment)
				}
			}
		}
	}
	if !foundCrossSegmentRun {
		t.Fatal("no dash run remained continuous across the adjacent cubic boundary")
	}
}

func TestDashPathPreservesSubPicometerNativeSegments(t *testing.T) {
	const length = 5e-13
	start := Point{}
	end := Point{X: length}
	paths := []Subpath{
		{
			Points: []Point{start, end},
			Segments: []PathSegment{{Command: PathSegmentLine, End: end}},
		},
		{
			Points: []Point{start, end},
			Segments: []PathSegment{{
				Command: PathSegmentCubic,
				Control1: Point{X: length / 3},
				Control2: Point{X: 2 * length / 3},
				End: end,
			}},
		},
	}

	for i, path := range paths {
		runs := DashPath([]Subpath{path}, []float64{1e-9, 1e-9}, 0, Identity())
		if len(runs) != 1 {
			t.Fatalf("path %d produced %d runs; want one retained segment: %+v", i, len(runs), runs)
		}
		if len(runs[0].Segments) != 1 || runs[0].Segments[0].Command != path.Segments[0].Command {
			t.Fatalf("path %d segment was not preserved: %+v", i, runs[0].Segments)
		}
		if runs[0].Points[0] != start || runs[0].Segments[0].End != end {
			t.Fatalf("path %d endpoints = %+v..%+v; want %+v..%+v", i, runs[0].Points[0], runs[0].Segments[0].End, start, end)
		}
	}
}

func TestDashPathPreservesSubNanometerNativeCubic(t *testing.T) {
	const length = 5e-11
	start := Point{}
	end := Point{X: length}
	path := []Subpath{{
		Points: []Point{start, end},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: Point{X: length / 3},
			Control2: Point{X: 2 * length / 3},
			End: end,
		}},
	}}
	runs := DashPath(path, []float64{1e-9, 1e-9}, 0, Identity())
	if len(runs) != 1 {
		t.Fatalf("tiny nonzero cubic produced %d dash runs; want one: %+v", len(runs), runs)
	}
	if len(runs[0].Segments) != 1 || runs[0].Segments[0].Command != PathSegmentCubic {
		t.Fatalf("tiny cubic geometry was not retained: %+v", runs[0])
	}
	if runs[0].Points[0] != start || runs[0].Segments[0].End != end {
		t.Fatalf("tiny cubic endpoints = %+v..%+v; want %+v..%+v", runs[0].Points[0], runs[0].Segments[0].End, start, end)
	}
}

func TestDashPathJoinsNativeRunsAcrossClosedCubicSeam(t *testing.T) {
	start := Point{X: 0, Y: 0}
	end := Point{X: 10, Y: 0}
	path := []Subpath{{
		Points: []Point{start, end},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: Point{X: 10.0 / 3, Y: 0},
			Control2: Point{X: 20.0 / 3, Y: 0},
			End: end,
		}},
		Closed: true,
	}}

	// The degenerate straight cubic is 10 units long and the closing edge
	// adds another 10. With phase 2, the on interval spans the path seam.
	runs := DashPath(path, []float64{6, 4}, 2, Identity())
	if len(runs) != 2 {
		t.Fatalf("closed cubic produced %d dash runs; want 2 with seam runs joined: %+v", len(runs), runs)
	}
	seam := runs[0]
	if len(seam.Segments) != 2 {
		t.Fatalf("seam run has %d native segments; want closing line plus initial cubic: %+v", len(seam.Segments), seam.Segments)
	}
	if seam.Segments[0].Command != PathSegmentLine || seam.Segments[1].Command != PathSegmentCubic {
		t.Fatalf("seam run lost native command order: %+v", seam.Segments)
	}
	if math.Hypot(seam.Points[0].X-2, seam.Points[0].Y) > 1e-8 ||
		math.Hypot(seam.Points[len(seam.Points)-1].X-4, seam.Points[len(seam.Points)-1].Y) > 1e-8 {
		t.Fatalf("seam run endpoints = %+v..%+v; want approximately (2,0)..(4,0)", seam.Points[0], seam.Points[len(seam.Points)-1])
	}
	if seam.Segments[0].End != start || seam.Segments[1].End.X <= start.X {
		t.Fatalf("seam run is not continuous through the closed-path origin: %+v", seam.Segments)
	}
}

func TestDashPathAffineNativeCubicClosedSeamPreservesControls(t *testing.T) {
	source := Subpath{
		Points: []Point{{X: 0, Y: 0}, {X: 10, Y: 0}},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: Point{X: 10.0 / 3, Y: 0},
			Control2: Point{X: 20.0 / 3, Y: 0},
			End: Point{X: 10, Y: 0},
		}},
		Closed: true,
	}
	transforms := []struct {
		name string
		ctm  Matrix
	}{
		{name: "non_uniform_shear", ctm: Matrix{A: 1.5, B: 0.25, C: 0.4, D: 1.1, TX: 7, TY: 3}},
		{name: "reflected_shear", ctm: Matrix{A: -1.2, B: 0.3, C: 0.5, D: 0.9, TX: 28, TY: 4}},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			device, ok := TransformSubpaths([]Subpath{source}, transform.ctm)
			if !ok {
				t.Fatal("failed to transform native closed cubic into device space")
			}
			runs := DashPath(device, []float64{6, 4}, 2, transform.ctm)
			if len(runs) != 2 {
				t.Fatalf("affine closed cubic produced %d runs; want 2 after seam merge: %+v", len(runs), runs)
			}
			seam := runs[0]
			if len(seam.Segments) != 2 ||
				seam.Segments[0].Command != PathSegmentLine ||
				seam.Segments[1].Command != PathSegmentCubic {
				t.Fatalf("merged seam run lost closing-line/initial-cubic command order: %+v", seam.Segments)
			}
			assertPoint := func(label string, got, want Point) {
				t.Helper()
				if math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-8 {
					t.Errorf("%s = %+v; want %+v", label, got, want)
				}
			}
			assertPoint("closing line endpoint at seam", seam.Segments[0].End, transform.ctm.Transform(Point{}))
			cubic := seam.Segments[1]
			assertPoint("initial cubic control 1", cubic.Control1, transform.ctm.Transform(Point{X: 4.0 / 3}))
			assertPoint("initial cubic control 2", cubic.Control2, transform.ctm.Transform(Point{X: 8.0 / 3}))
			assertPoint("initial cubic endpoint", cubic.End, transform.ctm.Transform(Point{X: 4}))
			assertPoint("merged run start", seam.Points[0], transform.ctm.Transform(Point{X: 2}))
			assertPoint("merged run end", seam.Points[len(seam.Points)-1], transform.ctm.Transform(Point{X: 4}))
			if seam.Closed {
				t.Fatal("partial cubic dash crossing the seam was marked as a closed path")
			}
		})
	}
}

func TestDashPathPreservesAndSplitsNativeBezierSegments(t *testing.T) {
	surface,err:=raster.NewSurface(32,24);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.SetDash([]float64{5,3},0);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(2,18);err!=nil{t.Fatal(err)}
	if err:=state.CurveTo(2,0,28,0,28,18);err!=nil{t.Fatal(err)}
	runs:=DashPath(state.Path(),[]float64{5,3},0,Identity())
	if len(runs)<2{t.Fatalf("expected multiple dash runs along cubic, got %d",len(runs))}
	for i,run:=range runs{
		if len(run.Segments)!=1||run.Segments[0].Command!=PathSegmentCubic{t.Fatalf("run %d did not preserve a cubic command: %+v",i,run.Segments)}
		if len(run.Points)<2{t.Fatalf("run %d has no flattened geometry",i)}
		segment:=run.Segments[0]
		if segment.Control1==run.Points[0]&&segment.Control2==segment.End{t.Fatalf("run %d appears not to contain a real cubic segment: %+v",i,segment)}
	}
}

func TestCubicParameterAtLengthRoundTripsCurvedArcDistances(t *testing.T) {
	metric := newDashMetric(Matrix{A: 1.7, B: 0.35, C: -0.2, D: 0.8})
	p0 := Point{X: -2, Y: 1}
	p1 := Point{X: 3, Y: 12}
	p2 := Point{X: 14, Y: -7}
	p3 := Point{X: 18, Y: 4}
	total := metric.cubicLength(p0, p1, p2, p3, 1)
	for _, want := range []float64{0.01, 0.17, 0.37, 0.63, 0.91, 0.999} {
		distance := metric.cubicLength(p0, p1, p2, p3, want)
		got := cubicParameterAtLength(metric, p0, p1, p2, p3, distance, total)
		if math.Abs(got-want) > 2e-7 {
			t.Errorf("arc-distance round trip at parameter %g = %g (distance %g, total %g)", want, got, distance, total)
		}
	}
}

func TestCubicParameterAtLengthResolvesTinyRelativeDistances(t *testing.T) {
	metric := newDashMetric(Identity())
	p0 := Point{}
	p1 := Point{X: 1.0 / 3}
	p2 := Point{X: 2.0 / 3}
	p3 := Point{X: 1}
	const distance = 1e-14
	got := cubicParameterAtLength(metric, p0, p1, p2, p3, distance, 1)
	if math.Abs(got-distance) > distance*1e-3 {
		t.Fatalf("tiny relative arc distance mapped to parameter %g, want %g", got, distance)
	}
}

func TestCubicSubsegmentMatchesOriginalCurveInterval(t *testing.T) {
	p0,p1,p2,p3:=Point{X:1,Y:2},Point{X:3,Y:14},Point{X:17,Y:14},Point{X:19,Y:2}
	q0,q1,q2,q3:=cubicSubsegment(p0,p1,p2,p3,0.2,0.8)
	cubicPoint:=func(a,b,c,d Point,t float64)Point{
		u:=1-t
		return Point{X:u*u*u*a.X+3*u*u*t*b.X+3*u*t*t*c.X+t*t*t*d.X,Y:u*u*u*a.Y+3*u*u*t*b.Y+3*u*t*t*c.Y+t*t*t*d.Y}
	}
	checks:=[]struct{name string;got,want Point}{
		{name:"start",got:q0,want:cubicPoint(p0,p1,p2,p3,0.2)},
		{name:"end",got:q3,want:cubicPoint(p0,p1,p2,p3,0.8)},
		{name:"midpoint",got:cubicPoint(q0,q1,q2,q3,0.5),want:cubicPoint(p0,p1,p2,p3,0.5)},
	}
	for _,check:=range checks{
		if math.Hypot(check.got.X-check.want.X,check.got.Y-check.want.Y)>1e-9{t.Fatalf("%s mismatch: got %+v want %+v",check.name,check.got,check.want)}
	}
}


func TestConcatCTMRejectsOverflowWithoutChangingState(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	initial := Matrix{A: math.MaxFloat64, D: 1}
	if err := state.SetCTM(initial); err != nil { t.Fatal(err) }
	err = state.ConcatCTM(Matrix{A: 2, D: 1})
	if !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("ConcatCTM overflow error = %v; want ErrInvalidNumber", err)
	}
	if got := state.CTM(); got != initial {
		t.Fatalf("CTM changed after rejected overflow: got %+v, want %+v", got, initial)
	}
}


func TestFontMatrixValidationAndScaling(t *testing.T) {
	base, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	scaled, err := base.Scale(24)
	if err != nil {
		t.Fatal(err)
	}
	if scaled.Name != "Helvetica" || math.Abs(scaled.Matrix.A-0.024) > 1e-15 || math.Abs(scaled.Matrix.D-0.024) > 1e-15 {
		t.Fatalf("scaled font = %+v; want Helvetica with 0.024 diagonal matrix", scaled)
	}
	if base.Matrix != (Matrix{A: 0.001, D: 0.001}) {
		t.Fatalf("Scale mutated source font matrix: %+v", base.Matrix)
	}
	if _, err := NewFont("", Identity()); err == nil {
		t.Fatal("NewFont accepted an empty name")
	}
	if _, err := NewFont("Singular", Matrix{}); err == nil {
		t.Fatal("NewFont accepted a singular matrix")
	}
	if _, err := base.Scale(0); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("zero font scale error = %v; want ErrInvalidNumber", err)
	}
	if _, err := base.Scale(math.Inf(1)); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("infinite font scale error = %v; want ErrInvalidNumber", err)
	}
}

func TestGraphicsStateSavesAndRestoresSelectedFont(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := state.CurrentFont(); ok {
		t.Fatal("new graphics state unexpectedly has a selected font")
	}
	helvetica, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(helvetica); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	courier, err := NewFont("Courier", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(courier); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil {
		t.Fatal(err)
	}
	got, ok := state.CurrentFont()
	if !ok || got != helvetica {
		t.Fatalf("restored font = %+v, selected=%v; want %+v", got, ok, helvetica)
	}
}


func TestSetCMYKConvertsAndValidatesColorants(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		c, m, y, k float64
		want color.RGBA
	}{
		{name: "cyan", c: 1, want: color.RGBA{G: 255, B: 255, A: 255}},
		{name: "magenta", m: 1, want: color.RGBA{R: 255, B: 255, A: 255}},
		{name: "yellow", y: 1, want: color.RGBA{R: 255, G: 255, A: 255}},
		{name: "black", k: 1, want: color.RGBA{A: 255}},
		{name: "mixed", c: 0.25, m: 0.5, y: 0.75, k: 0.2, want: color.RGBA{R: 153, G: 102, B: 51, A: 255}},
		{name: "white", want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := state.SetCMYK(test.c, test.m, test.y, test.k); err != nil {
				t.Fatalf("SetCMYK: %v", err)
			}
			if err := state.MoveTo(0, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(1, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.Stroke(); err != nil {
				t.Fatal(err)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("stroke color = %+v, want %+v", got, test.want)
			}
		})
	}
	for _, invalid := range [][4]float64{
		{-0.1, 0, 0, 0}, {0, 1.1, 0, 0}, {0, 0, math.NaN(), 0},
		{0, 0, 0, math.Inf(1)},
	} {
		if err := state.SetCMYK(invalid[0], invalid[1], invalid[2], invalid[3]); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("SetCMYK(%v) error = %v, want ErrInvalidNumber", invalid, err)
		}
	}
	var nilState *State
	if err := nilState.SetCMYK(0, 0, 0, 0); !errors.Is(err, ErrNilSurface) {
		t.Fatalf("nil SetCMYK error = %v, want ErrNilSurface", err)
	}
}


func TestCourierStringWidthUsesFontMatrix(t *testing.T) {
	font, err := NewFont("Courier", Matrix{A: 0.024, B: 0.006, C: 0, D: 0.024})
	if err != nil {
		t.Fatal(err)
	}
	got, err := font.StringWidth([]byte("PostScript"))
	if err != nil {
		t.Fatal(err)
	}
	want := Point{X: 144, Y: 36}
	if math.Abs(got.X-want.X) > 1e-12 || math.Abs(got.Y-want.Y) > 1e-12 {
		t.Fatalf("Courier StringWidth = %+v, want %+v", got, want)
	}
	empty, err := font.StringWidth(nil)
	if err != nil {
		t.Fatal(err)
	}
	if empty != (Point{}) {
		t.Fatalf("empty Courier StringWidth = %+v, want zero vector", empty)
	}
	for _, name := range []string{"Courier-Bold", "Courier-Oblique", "Courier-BoldOblique"} {
		variant, err := NewFont(name, Matrix{A: 0.001, D: 0.001})
		if err != nil {
			t.Fatal(err)
		}
		width, err := variant.StringWidth([]byte("x"))
		if err != nil || math.Abs(width.X-0.6) > 1e-12 {
			t.Errorf("%s StringWidth = %+v, %v; want 0.6, nil", name, width, err)
		}
	}
}

func TestCourierStringWidthRejectsInvalidFontMatrices(t *testing.T) {
	tests := []struct {
		name string
		matrix Matrix
	}{
		{name: "singular", matrix: Matrix{A: 0.001, D: 0}},
		{name: "non-finite", matrix: Matrix{A: math.NaN(), D: 0.001}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			font := Font{Name: "Courier", Matrix: test.matrix}
			if _, err := font.StringWidth([]byte("A")); !errors.Is(err, ErrInvalidFontMatrix) && !errors.Is(err, ErrInvalidNumber) {
				t.Fatalf("StringWidth error = %v, want invalid font matrix", err)
			}
		})
	}
}

func TestAllHelveticaAndTimesFacesUseAFMMetrics(t *testing.T) {
	tests := []struct { name string; want float64 }{
		{"Helvetica", 0.667}, {"Helvetica-Bold", 0.722},
		{"Helvetica-Oblique", 0.667}, {"Helvetica-BoldOblique", 0.722},
		{"Times-Roman", 0.722}, {"Times-Bold", 0.722},
		{"Times-Italic", 0.611}, {"Times-BoldItalic", 0.667},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			font, err := NewFont(test.name, Matrix{A: 0.001, D: 0.001})
			if err != nil { t.Fatal(err) }
			got, err := font.StringWidth([]byte("A"))
			if err != nil { t.Fatal(err) }
			if math.Abs(got.X-test.want) > 1e-12 || got.Y != 0 {
				t.Fatalf("%s StringWidth(A) = %+v, want x=%v y=0", test.name, got, test.want)
			}
		})
	}
}

func TestStandardFontASCIIStringWidthsUseAFMMetrics(t *testing.T) {
	tests := []struct {
		name string
		text string
		want float64
	}{
		{name: "Helvetica", text: "Hello", want: 2.278},
		{name: "Times-Roman", text: "Hello", want: 2.222},
		{name: "Helvetica empty", text: "", want: 0},
		{name: "Times punctuation", text: "A!?", want: 1.499},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fontName := test.name
			if test.name == "Helvetica empty" { fontName = "Helvetica" }
			if test.name == "Times punctuation" { fontName = "Times-Roman" }
			font, err := NewFont(fontName, Matrix{A: 0.001, D: 0.001})
			if err != nil { t.Fatal(err) }
			got, err := font.StringWidth([]byte(test.text))
			if err != nil { t.Fatal(err) }
			if math.Abs(got.X-test.want) > 1e-12 || got.Y != 0 {
				t.Fatalf("%s StringWidth(%q) = %+v, want x=%v y=0", fontName, test.text, got, test.want)
			}
		})
	}
}

func TestStandardFontMetricsTreatNotdefEncodingAsZeroAdvance(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil { t.Fatal(err) }
	for _, data := range [][]byte{{0}, {127}, {0x80}, {0xff}} {
		if got, err := font.StringWidth(data); err != nil || got != (Point{}) {
			t.Errorf("StringWidth(%v) = %+v, %v; want zero advance without error", data, got, err)
		}
	}
}

func TestStandardFontMetricsTreatUnicodeCombiningMarkAsZeroAdvance(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	encoding['X'] = "uni0301"
	font = font.WithEncoding(encoding)

	if sequence, ok := GlyphNameUnicodeSequenceForFont(font.Name, "uni0301"); !ok || len(sequence) != 1 || sequence[0] != '\u0301' {
		t.Fatalf("combining glyph Unicode mapping = %U, %v; want U+0301", sequence, ok)
	}
	if got, err := font.StringWidth([]byte{'X'}); err != nil || got != (Point{}) {
		t.Fatalf("StringWidth(combining mark) = %+v, %v; want zero advance", got, err)
	}
	base, err := font.StringWidth([]byte("A"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := font.StringWidth([]byte{'A', 'X'}); err != nil || got != base {
		t.Fatalf("StringWidth(base + combining mark) = %+v, %v; want base advance %+v", got, err, base)
	}
}

func TestStringWidthRejectsFontsWithoutMetrics(t *testing.T) {
	font, err := NewFont("UnregisteredTestFont", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := font.StringWidth([]byte("A")); !errors.Is(err, ErrUnsupportedFontMetrics) {
		t.Fatalf("UnregisteredTestFont StringWidth error = %v, want ErrUnsupportedFontMetrics", err)
	}
}


func TestShowRecordsImmutableTextRunAndAdvancesTextPosition(t *testing.T) {
    surface, err := raster.NewSurface(64, 32)
    if err != nil { t.Fatal(err) }
    state, err := NewState(surface)
    if err != nil { t.Fatal(err) }
    if err := state.SetCTM(Matrix{A:2, D:2, TX:3, TY:5}); err != nil { t.Fatal(err) }
    font, err := NewFont("Helvetica", Matrix{A:0.01, D:0.01})
    if err != nil { t.Fatal(err) }
    if err := state.SetFont(font); err != nil { t.Fatal(err) }
    if err := state.SetFillRGB(1, 0, 0); err != nil { t.Fatal(err) }
    if err := state.MoveTo(1, 2); err != nil { t.Fatal(err) }
    source := []byte("A")
    if err := state.Show(source); err != nil { t.Fatal(err) }
    source[0] = 'B'
    operations := state.TextOperations()
    if len(operations) != 1 { t.Fatalf("text operation count = %d; want 1", len(operations)) }
    operation := operations[0]
    if operation.Text != "A" || operation.FontName != "Helvetica" {
        t.Fatalf("recorded text operation = %+v; want original Helvetica A", operation)
    }
    if operation.Origin != (Point{X:5, Y:9}) { t.Fatalf("text origin = %+v; want device point (2,4)", operation.Origin) }
    if operation.Matrix.A != 0.02 || operation.Matrix.D != 0.02 {
        t.Fatalf("text matrix = %+v; want 0.02 diagonal", operation.Matrix)
    }
    if operation.Color != (color.RGBA{R:255, A:255}) { t.Fatalf("text color = %+v; want opaque red", operation.Color) }
    position, err := state.TextPosition()
    if err != nil { t.Fatal(err) }
    if math.Abs(position.X-18.34) > 1e-9 || math.Abs(position.Y-9) > 1e-9 {
        t.Fatalf("advanced text position = %+v; want (18.34,9)", position)
    }
    operations[0].Text = "mutated"
    if got := state.TextOperations()[0].Text; got != "A" { t.Fatalf("mutating returned snapshot changed stored text: %q", got) }
}


func TestShowUsesCore14LigatureAFMAdvance(t *testing.T) {
	for fontName, glyphs := range core14LigatureMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				surface, err := raster.NewSurface(32, 16)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				font, err := NewFont(fontName, Matrix{A: 0.001, D: 0.001})
				if err != nil {
					t.Fatal(err)
				}
				var encoding [256]string
				encoding['X'] = glyphName
				if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
					t.Fatal(err)
				}
				if err := state.MoveTo(1, 1); err != nil {
					t.Fatal(err)
				}
				if err := state.Show([]byte{'X'}); err != nil {
					t.Fatalf("Show(%q): %v", glyphName, err)
				}
				got, err := state.TextPosition()
				if err != nil {
					t.Fatal(err)
				}
				wantX := 1 + float64(want)*0.001
				if math.Abs(got.X-wantX) > 1e-9 || math.Abs(got.Y-1) > 1e-9 {
					t.Errorf("text position = %+v; want (%.3f,1)", got, wantX)
				}
			})
		}
	}
}

func TestCore14LigatureGlyphMetricsMatchAFM(t *testing.T) {
	for fontName, glyphs := range core14LigatureMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				font, err := NewFont(fontName, Matrix{A: 0.001, D: 0.001})
				if err != nil {
					t.Fatal(err)
				}
				var encoding [256]string
				encoding['X'] = glyphName
				got, err := font.WithEncoding(encoding).StringWidth([]byte{'X'})
				if err != nil {
					t.Fatalf("StringWidth(%q): %v", glyphName, err)
				}
				if got != (Point{X: float64(want) * 0.001}) {
					t.Errorf("Core 14 %s advance for %s = %+v; want %.3f", fontName, glyphName, got, float64(want)*0.001)
				}
			})
		}
	}
}

// TestCore14ExtendedRomanGlyphMetricsMatchAFM verifies face-specific AFM
// advances for extended Roman glyph names in StandardEncoding.
// TestCore14StandardEncodingGlyphMetricsMatchAFM verifies AFM advances for
// Unicode-mapped StandardEncoding symbols, punctuation, and diacritics.
func TestCore14StandardEncodingGlyphMetricsMatchAFM(t *testing.T) {
	for fontName, glyphs := range core14StandardEncodingMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				font, err := NewFont(fontName, Matrix{A: 0.001, D: 0.001})
				if err != nil { t.Fatal(err) }
				var encoding [256]string
				encoding['X'] = glyphName
				got, err := font.WithEncoding(encoding).StringWidth([]byte{'X'})
				if err != nil { t.Fatalf("StringWidth(%q): %v", glyphName, err) }
				if got != (Point{X: float64(want)*0.001}) {
					t.Errorf("Core 14 %s advance for %s = %+v; want %.3f", fontName, glyphName, got, float64(want)*0.001)
				}
			})
		}
	}
}

// TestShowUsesCore14StandardEncodingAFMAdvance verifies Show uses the exact
// AFM advance while unsupported bitmap glyphs remain visible via fallback.
func TestShowUsesCore14StandardEncodingAFMAdvance(t *testing.T) {
	for fontName, glyphs := range core14StandardEncodingMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				surface, err := raster.NewSurface(32, 16)
				if err != nil { t.Fatal(err) }
				state, err := NewState(surface)
				if err != nil { t.Fatal(err) }
				font, err := NewFont(fontName, Matrix{A:0.001, D:0.001})
				if err != nil { t.Fatal(err) }
				var encoding [256]string
				encoding['X'] = glyphName
				if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
				if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
				if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
				position, err := state.TextPosition()
				if err != nil { t.Fatal(err) }
				wantX := 1 + float64(want)*0.001
				if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-1) > 1e-9 {
					t.Errorf("text position = %+v; want (%.3f,1)", position, wantX)
				}
			})
		}
	}
}

func TestCore14ExtendedRomanGlyphMetricsMatchAFM(t *testing.T) {
	for fontName, glyphs := range core14ExtendedRomanMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				font, err := NewFont(fontName, Matrix{A: 0.001, D: 0.001})
				if err != nil { t.Fatal(err) }
				var encoding [256]string
				encoding['X'] = glyphName
				got, err := font.WithEncoding(encoding).StringWidth([]byte{'X'})
				if err != nil { t.Fatalf("StringWidth(%q): %v", glyphName, err) }
				if got != (Point{X: float64(want)*0.001}) {
					t.Errorf("Core 14 %s advance for %s = %+v; want %.3f", fontName, glyphName, got, float64(want)*0.001)
				}
			})
		}
	}
}

// TestShowUsesCore14ExtendedRomanAFMAdvance verifies text positioning uses
// the same explicit AFM metrics while raster painting keeps its fallback.
func TestShowUsesCore14ExtendedRomanAFMAdvance(t *testing.T) {
	for fontName, glyphs := range core14ExtendedRomanMetricAdvances {
		for glyphName, want := range glyphs {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				surface, err := raster.NewSurface(32, 16)
				if err != nil { t.Fatal(err) }
				state, err := NewState(surface)
				if err != nil { t.Fatal(err) }
				font, err := NewFont(fontName, Matrix{A:0.001, D:0.001})
				if err != nil { t.Fatal(err) }
				var encoding [256]string
				encoding['X'] = glyphName
				if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
				if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
				if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
				position, err := state.TextPosition()
				if err != nil { t.Fatal(err) }
				wantX := 1 + float64(want)*0.001
				if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-1) > 1e-9 {
					t.Errorf("text position = %+v; want (%.3f,1)", position, wantX)
				}
			})
		}
	}
}

func TestCore14AccentedGlyphMetricsMatchBaseGlyphs(t *testing.T) {
	fontNames := []string{
		"Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique",
		"Helvetica", "Helvetica-Bold", "Helvetica-Oblique", "Helvetica-BoldOblique",
		"Times-Roman", "Times-Bold", "Times-Italic", "Times-BoldItalic",
	}
	for glyphName, baseCode := range latinAccentMetricCodes {
		// Stroked glyphs use a base bitmap, but their AFM advances are
		// face-specific. Keep them out of the accent-composite equality check
		// even if a future raster alias is added to a shared lookup table.
		if _, stroked := latinStrokeRasterCodes[glyphName]; stroked {
			continue
		}
		for _, fontName := range fontNames {
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				font, err := NewFont(fontName, Matrix{A: 1, D: 1})
				if err != nil {
					t.Fatal(err)
				}
				var encoded [256]string
				encoded['X'] = glyphName
				var base [256]string
				base['X'] = string(rune(baseCode))
				got, err := font.WithEncoding(encoded).StringWidth([]byte{'X'})
				if err != nil {
					t.Fatalf("StringWidth(%q): %v", glyphName, err)
				}
				want, err := font.WithEncoding(base).StringWidth([]byte{'X'})
				if err != nil {
					t.Fatalf("StringWidth(base %q): %v", string(baseCode), err)
				}
				if got != want {
					t.Errorf("Core 14 %s advance for %s = %+v; want base %q advance %+v", fontName, glyphName, got, string(baseCode), want)
				}
			})
		}
	}
}

func TestShowRecordsUnicodeGlyphNamesOutsideRasterASCII(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	var encoding [256]string
	encoding['A'] = "uniD83DDE00"
	encoding['B'] = "Aacute"
	if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("AB")); err != nil {
		t.Fatalf("Show Unicode-mappable glyph names: %v", err)
	}
	operations := state.TextOperations()
	if len(operations) != 1 {
		t.Fatalf("text operation count = %d; want 1", len(operations))
	}
	if operations[0].Text != "AB" || operations[0].Encoding['A'] != "uniD83DDE00" || operations[0].Encoding['B'] != "Aacute" {
		t.Fatalf("recorded Unicode text operation lost its source encoding: %+v", operations[0])
	}
	if position, err := state.TextPosition(); err != nil {
		t.Fatalf("TextPosition after Unicode fallback: %v", err)
	} else if math.Abs(position.X-13.23) > 1e-9 || math.Abs(position.Y-1) > 1e-9 {
		// The supplementary glyph uses '?' (556 units); Aacute uses the
		// Helvetica A advance (667 units) even though its bitmap is a placeholder.
		t.Fatalf("text position = %+v; want (13.23,1) after 556+667 AFM advances", position)
	}
}

func TestShowTreatsNotdefAsNonPaintingZeroAdvanceGlyph(t *testing.T) {
	surface, err := raster.NewSurface(64, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: -0.01})
	if err != nil { t.Fatal(err) }
	var encoding [256]string
	encoding['A'] = "A"
	// B is deliberately left empty: an empty Encoding entry is .notdef.
	font = font.WithEncoding(encoding)
	if got, err := font.StringWidth([]byte("B")); err != nil || got != (Point{}) {
		t.Fatalf("StringWidth(.notdef) = %+v, %v; want zero advance", got, err)
	}
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(3, 12); err != nil { t.Fatal(err) }
	if err := state.Show([]byte("AB")); err != nil { t.Fatalf("Show with trailing .notdef: %v", err) }
	operations := state.TextOperations()
	if len(operations) != 2 || operations[0].Text != "A" || operations[1].Text != "B" {
		t.Fatalf("text operations = %+v; want separate A and nonpainting B operations", operations)
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	wantAdvance, err := font.StringWidth([]byte("A"))
	if err != nil { t.Fatal(err) }
	want := Point{X: 3 + wantAdvance.X, Y: 12 + wantAdvance.Y}
	if math.Abs(position.X-want.X) > 1e-9 || math.Abs(position.Y-want.Y) > 1e-9 {
		t.Fatalf("text position = %+v; want %+v (notdef contributes zero)", position, want)
	}
	painted := false
	for y := surface.RGBA().Bounds().Min.Y; y < surface.RGBA().Bounds().Max.Y; y++ {
		for x := surface.RGBA().Bounds().Min.X; x < surface.RGBA().Bounds().Max.X; x++ {
			if surface.RGBA().RGBAAt(x, y).A != 0 { painted = true }
		}
	}
	if !painted { t.Fatal("valid A glyph was not painted") }
}

func TestShowRejectsMissingPositionFontAndUnsupportedMetrics(t *testing.T) {
    surface, err := raster.NewSurface(8, 8)
    if err != nil { t.Fatal(err) }
    state, err := NewState(surface)
    if err != nil { t.Fatal(err) }
    if err := state.Show([]byte("A")); !errors.Is(err, ErrNoCurrentPoint) {
        t.Fatalf("Show without position error = %v; want ErrNoCurrentPoint", err)
    }
    if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
    if err := state.Show([]byte("A")); !errors.Is(err, ErrUnsupportedFontMetrics) {
        t.Fatalf("Show without selected font error = %v; want ErrUnsupportedFontMetrics", err)
    }
    font, err := NewFont("Helvetica", Matrix{A:0.001, D:0.001})
    if err != nil { t.Fatal(err) }
    if err := state.SetFont(font); err != nil { t.Fatal(err) }
    if err := state.Show([]byte{0x80}); err != nil {
        t.Fatalf("Show .notdef byte: %v", err)
    }
    if got := len(state.TextOperations()); got != 1 || state.TextOperations()[0].Text != string([]byte{0x80}) {
        t.Fatalf("Show .notdef operations = %+v; want preserved source byte", state.TextOperations())
    }
    var unknownEncoding [256]string
    unknownEncoding['A'] = "notARealGlyph"
    if err := state.SetFont(font.WithEncoding(unknownEncoding)); err != nil { t.Fatal(err) }
    if err := state.Show([]byte("A")); err != nil {
        t.Fatalf("Show unknown glyph name: %v", err)
    }
    operations := state.TextOperations()
    if got := len(operations); got != 2 || operations[1].Text != "A" {
        t.Fatalf("unknown glyph operations = %+v; want preserved A text event", operations)
    }
    position, err := state.TextPosition()
    if err != nil { t.Fatal(err) }
    if position != (Point{X:1, Y:1}) { t.Fatalf("nonpainting glyph advanced text position: %+v", position) }
}

func TestShowUnknownGlyphBetweenKnownGlyphsDoesNotPaintOrAdvance(t *testing.T) {
	newState := func(t *testing.T, font Font) (*State, *raster.Surface) {
		t.Helper()
		surface, err := raster.NewSurface(32, 24)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		if err := state.SetFont(font); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(2, 18); err != nil {
			t.Fatal(err)
		}
		return state, surface
	}

	font, err := NewFont("Helvetica", Matrix{A: 0.012, D: -0.012})
	if err != nil {
		t.Fatal(err)
	}
	encoding := standardEncodingGlyphNames
	encoding['B'] = "notARealGlyph"
	unknownState, unknownSurface := newState(t, font.WithEncoding(encoding))
	if err := unknownState.Show([]byte("ABC")); err != nil {
		t.Fatalf("Show with an unknown middle glyph: %v", err)
	}

	baselineState, baselineSurface := newState(t, font)
	if err := baselineState.Show([]byte("AC")); err != nil {
		t.Fatalf("Show known glyphs without the unknown middle glyph: %v", err)
	}
	if !bytes.Equal(unknownSurface.RGBA().Pix, baselineSurface.RGBA().Pix) {
		t.Fatal("unknown middle glyph changed raster output")
	}

	unknownOperations := unknownState.TextOperations()
	if len(unknownOperations) != 3 {
		t.Fatalf("unknown-glyph text operations = %+v; want three source-preserving events", unknownOperations)
	}
	if got := []string{unknownOperations[0].Text, unknownOperations[1].Text, unknownOperations[2].Text}; !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
		t.Fatalf("source text events = %q; want [A B C]", got)
	}
	advanceA, err := font.StringWidth([]byte("A"))
	if err != nil {
		t.Fatal(err)
	}
	wantMiddleOrigin := Point{X: 2 + advanceA.X, Y: 18 + advanceA.Y}
	for index, operation := range unknownOperations {
		if index > 0 && (math.Abs(operation.Origin.X-wantMiddleOrigin.X) > 1e-9 || math.Abs(operation.Origin.Y-wantMiddleOrigin.Y) > 1e-9) {
			t.Fatalf("operation %d origin = %+v; want zero-advance origin %+v", index, operation.Origin, wantMiddleOrigin)
		}
	}
	unknownPosition, err := unknownState.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	baselinePosition, err := baselineState.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	if unknownPosition != baselinePosition {
		t.Fatalf("text position with unknown glyph = %+v; known-only position = %+v", unknownPosition, baselinePosition)
	}
}

func TestTextAndPathOperationsShareExecutionOrder(t *testing.T) {
    surface, err := raster.NewSurface(16, 16)
    if err != nil { t.Fatal(err) }
    state, err := NewState(surface)
    if err != nil { t.Fatal(err) }
    if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
    if err := state.LineTo(5, 1); err != nil { t.Fatal(err) }
    if err := state.Stroke(); err != nil { t.Fatal(err) }
    font, err := NewFont("Courier", Matrix{A:0.01, D:0.01})
    if err != nil { t.Fatal(err) }
    if err := state.SetFont(font); err != nil { t.Fatal(err) }
    if err := state.MoveTo(2, 2); err != nil { t.Fatal(err) }
    if err := state.Show([]byte("A")); err != nil { t.Fatal(err) }
    if err := state.MoveTo(1, 3); err != nil { t.Fatal(err) }
    if err := state.LineTo(5, 3); err != nil { t.Fatal(err) }
    if err := state.Stroke(); err != nil { t.Fatal(err) }
    paints, texts := state.Operations(), state.TextOperations()
    if len(paints) != 2 || len(texts) != 1 { t.Fatalf("paint/text counts = %d/%d; want 2/1", len(paints), len(texts)) }
    if paints[0].Sequence != 0 || texts[0].Sequence != 1 || paints[1].Sequence != 2 {
        t.Fatalf("display-list sequence = paint[%d,%d], text[%d]; want 0,2,1", paints[0].Sequence, paints[1].Sequence, texts[0].Sequence)
    }
}


func TestShowRasterizesBitmapGlyphsAndPreservesAFMAdvance(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A:0.012, D:-0.012})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(2, 18); err != nil { t.Fatal(err) }
	if err := state.Show([]byte("A")); err != nil { t.Fatal(err) }
	painted := 0
	for _, value := range surface.RGBA().Pix { if value != 0 { painted++ } }
	if painted == 0 { t.Fatal("show did not rasterize any glyph pixels") }
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-(2+667*0.012)) > 1e-9 || position.Y != 18 { t.Fatalf("text position after rasterization = %+v", position) }
	if got := len(state.TextOperations()); got != 1 { t.Fatalf("text operation count = %d; want 1", got) }
}

func TestShowRasterizationHonorsClip(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Courier", Matrix{A:0.01, D:-0.01})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(4, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(4, 4); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 4); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	if err := state.MoveTo(0, 4); err != nil { t.Fatal(err) }
	if err := state.Show([]byte("A")); err != nil { t.Fatal(err) }
	for y := 0; y < 24; y++ { for x := 0; x < 32; x++ {
		pixel := surface.RGBA().RGBAAt(x,y)
		if pixel.A != 0 && (x >= 4 || y >= 4) { t.Fatalf("glyph escaped clip at (%d,%d)", x,y) }
	} }
}

func TestCourierStringWidthTreatsNotdefAsZeroAdvance(t *testing.T) {
	font, err := NewFont("Courier", Matrix{A:0.001, D:0.001})
	if err != nil { t.Fatal(err) }
	if got, err := font.StringWidth([]byte{0x80}); err != nil || got != (Point{}) {
		t.Fatalf("Courier StringWidth(.notdef) = %+v, %v; want zero advance", got, err)
	}
}


func TestShowRasterizesCore14BoldAndItalicStyles(t *testing.T) {
	renderGlyph := func(name string) []byte {
		surface, err := raster.NewSurface(32, 24); if err != nil { t.Fatal(err) }
		state, err := NewState(surface); if err != nil { t.Fatal(err) }
		font, err := NewFont(name, Matrix{A:0.012, D:-0.012}); if err != nil { t.Fatal(err) }
		if err := state.SetFont(font); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2,18); err != nil { t.Fatal(err) }
		if err := state.Show([]byte("A")); err != nil { t.Fatal(err) }
		return append([]byte(nil),surface.RGBA().Pix...)
	}
	regular,bold,italic := renderGlyph("Helvetica"),renderGlyph("Helvetica-Bold"),renderGlyph("Helvetica-Oblique")
	if reflect.DeepEqual(regular,bold) { t.Fatal("bold face raster is identical to regular face") }
	if reflect.DeepEqual(regular,italic) { t.Fatal("oblique face raster is identical to regular face") }
	if reflect.DeepEqual(bold,italic) { t.Fatal("bold and oblique face rasters are identical") }
}


func TestDrawImagePackedGrayscaleSamples(t *testing.T){
 for _,tc:=range []struct{name string;bits int;data []byte;want []uint8}{{"8-bit",8,[]byte{0,255},[]uint8{0,255}},{"4-bit",4,[]byte{0x0f},[]uint8{0,255}},{"2-bit",2,[]byte{0x30},[]uint8{0,255}},{"1-bit",1,[]byte{0x40},[]uint8{0,255}}}{t.Run(tc.name,func(t *testing.T){
  surface,err:=raster.NewSurface(2,1);if err!=nil{t.Fatal(err)};state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
  if err:=state.DrawImage(2,1,tc.bits,Identity(),tc.data);err!=nil{t.Fatal(err)}
  for x,want:=range tc.want{if got:=surface.RGBA().RGBAAt(x,0);got.R!=want||got.A!=255{t.Fatalf("pixel %d=%+v want %d",x,got,want)}}
  if !state.HasImages(){t.Fatal("image paint not tracked")}
 })}
}
func TestDrawImageRejectsInvalidSamplesAndMatrix(t *testing.T){
 surface,_:=raster.NewSurface(2,2);state,_:=NewState(surface)
 if err:=state.DrawImage(2,2,8,Matrix{A:2,D:2},[]byte{1});!errors.Is(err,ErrInvalidImageData){t.Fatalf("short data: %v",err)}
 if err:=state.DrawImage(1,1,8,Matrix{},[]byte{1});!errors.Is(err,ErrInvalidImageMatrix){t.Fatalf("singular matrix: %v",err)}
 if err:=state.DrawImage(1,1,3,Identity(),[]byte{1});!errors.Is(err,ErrUnsupportedImageBits){t.Fatalf("bits: %v",err)}
 if state.HasImages(){t.Fatal("invalid image marked as painted")}
}


func TestDrawImageComposesUserToImageMatrixWithCTM(t *testing.T){
 surface,err:=raster.NewSurface(2,2);if err!=nil{t.Fatal(err)}
 state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
 if err:=state.ConcatCTM(Matrix{A:2,D:2});err!=nil{t.Fatal(err)}
 if err:=state.DrawImage(2,2,8,Matrix{A:2,D:2},[]byte{0,255,128,255});err!=nil{t.Fatal(err)}
 if got:=surface.RGBA().RGBAAt(1,0);got.R!=255||got.A!=255{t.Fatalf("composed image pixel=%+v; want white",got)}
}


func TestDrawColorImageRendersInterleavedRGB(t *testing.T){
 surface,err:=raster.NewSurface(3,1);if err!=nil{t.Fatal(err)}
 state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
 if err:=state.DrawColorImage(3,1,Identity(),[]byte{255,0,0,0,255,0,0,0,255});err!=nil{t.Fatal(err)}
 want:=[]color.RGBA{{R:255,A:255},{G:255,A:255},{B:255,A:255}}
 for x,expected:=range want{if got:=surface.RGBA().RGBAAt(x,0);got!=expected{t.Fatalf("pixel %d=%+v want %+v",x,got,expected)}}
 if !state.HasImages(){t.Fatal("RGB image paint not tracked")}
}


func TestImageOperationsReturnDetachedPixelsAndPreserveSequence(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.DrawImage(2, 1, 8, Identity(), []byte{0x20, 0x80}); err != nil { t.Fatal(err) }
	if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }
	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(1, 0); err != nil { t.Fatal(err) }
	if err := state.Stroke(); err != nil { t.Fatal(err) }

	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operation count = %d; want 1", len(operations)) }
	if operations[0].Sequence >= state.Operations()[0].Sequence {
		t.Fatalf("image sequence %d should precede later path sequence %d", operations[0].Sequence, state.Operations()[0].Sequence)
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got.R != 0x20 || got.A != 255 {
		t.Fatalf("recorded first image pixel = %+v", got)
	}
	operations[0].Pixels.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	again := state.ImageOperations()
	if got := again[0].Pixels.RGBAAt(0, 0); got.R != 0x20 || got.A != 255 {
		t.Fatalf("mutating returned image changed graphics state: %+v", got)
	}
}


func TestShowWithDisplacementsPreservesUnknownGlyphAsZeroAdvance(t *testing.T) {
	newState := func(t *testing.T, font Font) (*State, *raster.Surface) {
		t.Helper()
		surface, err := raster.NewSurface(64, 32)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		if err := state.SetFont(font); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(10, 20); err != nil {
			t.Fatal(err)
		}
		return state, surface
	}

	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	encoding['B'] = "notARealGlyph"
	font = font.WithEncoding(encoding)
	state, surface := newState(t, font)
	displacements := []Point{{X: 1}, {X: 2}, {X: 3}}
	if err := state.ShowWithDisplacements([]byte("ABC"), displacements); err != nil {
		t.Fatalf("ShowWithDisplacements with an unknown middle glyph: %v", err)
	}

	operations := state.TextOperations()
	if len(operations) != 3 {
		t.Fatalf("xshow operations = %+v; want three source-preserving glyph events", operations)
	}
	wantOrigins := []Point{{X: 10, Y: 20}, {X: 17.67, Y: 20}, {X: 19.67, Y: 20}}
	for index, want := range wantOrigins {
		if math.Abs(operations[index].Origin.X-want.X) > 1e-9 || math.Abs(operations[index].Origin.Y-want.Y) > 1e-9 {
			t.Errorf("xshow glyph %d origin = %+v; want %+v", index, operations[index].Origin, want)
		}
	}
	if got := []string{operations[0].Text, operations[1].Text, operations[2].Text}; !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
		t.Fatalf("xshow source text events = %q; want [A B C]", got)
	}
	position, err := state.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(position.X-29.89) > 1e-9 || math.Abs(position.Y-20) > 1e-9 {
		t.Fatalf("xshow final position = %+v; want (29.89,20)", position)
	}

	baseline, baselineSurface := newState(t, font.WithEncoding(standardEncodingGlyphNames))
	if err := baseline.Show([]byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := baseline.MoveTo(19.67, 20); err != nil {
		t.Fatal(err)
	}
	if err := baseline.Show([]byte("C")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(surface.RGBA().Pix, baselineSurface.RGBA().Pix) {
		t.Fatal("unknown xshow glyph changed raster output")
	}
}

func TestAShowAppliesCharacterDisplacementBetweenGlyphs(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(10, 20); err != nil { t.Fatal(err) }
	if err := state.AShow([]byte("AB"), 2, 2); err != nil { t.Fatal(err) }
	operations := state.TextOperations()
	if len(operations) != 2 || operations[0].Text != "A" || operations[1].Text != "B" {
		t.Fatalf("ashow operations = %+v; want two ordered single-glyph runs", operations)
	}
	if operations[0].Origin != (Point{X: 10, Y: 20}) || math.Abs(operations[1].Origin.X-18.67) > 1e-9 || math.Abs(operations[1].Origin.Y-22) > 1e-9 {
		t.Fatalf("ashow glyph origins = %+v, %+v; want (10,20), (18.67,22)", operations[0].Origin, operations[1].Origin)
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-27.34) > 1e-9 || math.Abs(position.Y-24) > 1e-9 {
		t.Fatalf("ashow final position = %+v; want (27.34,24)", position)
	}
}

func TestAWidthShowCombinesUniformAndSelectedCharacterSpacing(t *testing.T) {
	surface, err := raster.NewSurface(80, 48)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(10, 20); err != nil { t.Fatal(err) }
	if err := state.AWidthShow([]byte("ABA"), 2, 1, 'A', 3, 4); err != nil { t.Fatal(err) }
	operations := state.TextOperations()
	want := []Point{{X: 10, Y: 20}, {X: 21.67, Y: 25}, {X: 31.34, Y: 29}}
	if len(operations) != len(want) { t.Fatalf("awidthshow operations = %+v; want %d glyphs", operations, len(want)) }
	for i := range want {
		if math.Abs(operations[i].Origin.X-want[i].X) > 1e-9 || math.Abs(operations[i].Origin.Y-want[i].Y) > 1e-9 {
			t.Errorf("glyph %d origin = %+v; want %+v", i, operations[i].Origin, want[i])
		}
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-43.01) > 1e-9 || math.Abs(position.Y-34) > 1e-9 {
		t.Fatalf("awidthshow final position = %+v; want (43.01,34)", position)
	}
}

func TestCharPathBuildsGlyphContoursAndAdvancesText(t *testing.T) {
	surface, err := raster.NewSurface(64, 48)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: -0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(8, 24); err != nil {
		t.Fatal(err)
	}
	if err := state.CharPath([]byte("A"), false); err != nil {
		t.Fatal(err)
	}
	path := state.Path()
	if len(path) == 0 {
		t.Fatal("charpath did not append glyph contours")
	}
	closed := 0
	for _, subpath := range path[1:] {
		if !subpath.Closed || len(subpath.Points) < 5 ||
			len(subpath.Segments) != len(subpath.Points)-1 ||
			subpath.Points[0] != subpath.Points[len(subpath.Points)-1] {
			continue
		}
		closed++
	}
	if closed == 0 {
		t.Fatal("charpath produced no closed glyph boundary contours")
	}
	position, err := state.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(position.X-14.67) > 1e-9 || position.Y != 24 {
		t.Fatalf("charpath text position = %+v; want (14.67,24)", position)
	}
}

func TestCharPathRejectsUnsupportedGlyphAtomically(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: -0.01})
	if err != nil {
		t.Fatal(err)
	}
	var encoding [256]string
	encoding['X'] = "notARealGlyph"
	if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(3, 12); err != nil {
		t.Fatal(err)
	}
	beforePath := state.Path()
	beforePosition, _ := state.TextPosition()
	if err := state.CharPath([]byte("X"), false); !errors.Is(err, ErrUnsupportedGlyphOutline) {
		t.Fatalf("charpath error = %v; want unsupported outline", err)
	}
	if !reflect.DeepEqual(state.Path(), beforePath) {
		t.Fatal("failed charpath partially modified path")
	}
	afterPosition, _ := state.TextPosition()
	if afterPosition != beforePosition {
		t.Fatalf("failed charpath changed text position to %+v", afterPosition)
	}
}

func TestGlyphShowUsesGlyphNameWithoutChangingFontEncoding(t *testing.T) {
	newState := func(t *testing.T) (*State, *raster.Surface) {
		t.Helper()
		surface, err := raster.NewSurface(48, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
		if err != nil { t.Fatal(err) }
		if err := state.SetFont(font); err != nil { t.Fatal(err) }
		if err := state.MoveTo(8, 20); err != nil { t.Fatal(err) }
		return state, surface
	}
	state, surface := newState(t)
	originalEncoding := state.font.Encoding
	if err := state.GlyphShow("A"); err != nil { t.Fatal(err) }
	if state.font.Encoding != originalEncoding { t.Fatal("glyphshow changed the selected font encoding") }
	operations := state.TextOperations()
	if len(operations) != 1 || operations[0].Text != string([]byte{0}) {
		t.Fatalf("glyphshow operations = %+v; want one source byte mapped through its private encoding", operations)
	}
	if got := operations[0].Encoding[0]; got != "A" {
		t.Fatalf("glyphshow recorded glyph mapping %q; want A", got)
	}
	baseline, baselineSurface := newState(t)
	if err := baseline.Show([]byte("A")); err != nil { t.Fatal(err) }
	if !bytes.Equal(surface.RGBA().Pix, baselineSurface.RGBA().Pix) {
		t.Fatal("glyphshow raster output differs from showing the same encoded glyph")
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	baselinePosition, err := baseline.TextPosition()
	if err != nil { t.Fatal(err) }
	if position != baselinePosition { t.Fatalf("glyphshow position = %+v; want %+v", position, baselinePosition) }
}

func TestSpacingShowRejectsOverflowBeforePainting(t *testing.T) {
	tests := []struct {
		name string
		show func(*State) error
	}{
		{
			name: "ashow",
			show: func(state *State) error {
				return state.AShow([]byte("AA"), math.MaxFloat64, 0)
			},
		},
		{
			name: "widthshow",
			show: func(state *State) error {
				return state.WidthShow([]byte("AA"), math.MaxFloat64, 0, 'A')
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(32, 16)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
			if err != nil {
				t.Fatal(err)
			}
			if err := state.SetFont(font); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(1, 1); err != nil {
				t.Fatal(err)
			}
			before := append([]byte(nil), surface.RGBA().Pix...)
			if err := test.show(state); !errors.Is(err, ErrInvalidNumber) {
				t.Fatalf("show overflow error = %v; want ErrInvalidNumber", err)
			}
			if operations := state.TextOperations(); len(operations) != 0 {
				t.Fatalf("failed show recorded %d glyph operations", len(operations))
			}
			position, err := state.TextPosition()
			if err != nil {
				t.Fatal(err)
			}
			if position != (Point{X: 1, Y: 1}) {
				t.Fatalf("failed show advanced text position to %+v", position)
			}
			if !bytes.Equal(surface.RGBA().Pix, before) {
				t.Fatal("failed show painted pixels before rejecting overflow")
			}
		})
	}
}

func TestAShowRejectsInvalidRunBeforePainting(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	// Clear this byte explicitly: the default StandardEncoding has a defined
	// high-byte glyph, so 0x80 alone is not an unmapped-byte fixture.
	encoding := font.Encoding
	encoding[0x80] = ""
	font = font.WithEncoding(encoding)
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
	before := append([]byte(nil), surface.RGBA().Pix...)
	if err := state.AShow([]byte{'A', 0x80}, 1, 0); !errors.Is(err, ErrUnsupportedFontMetrics) {
		t.Fatalf("AShow unsupported byte error = %v; want ErrUnsupportedFontMetrics", err)
	}
	if len(state.TextOperations()) != 0 { t.Fatalf("failed AShow recorded %d glyphs", len(state.TextOperations())) }
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if position != (Point{X: 1, Y: 1}) { t.Fatalf("failed AShow advanced position to %+v", position) }
	if !bytes.Equal(surface.RGBA().Pix, before) { t.Fatal("failed AShow painted pixels before rejecting the unmapped byte") }
}


func TestWidthShowAddsSpacingOnlyAfterSelectedCharacter(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(10, 20); err != nil { t.Fatal(err) }
	if err := state.WidthShow([]byte("ABA"), 2, 1, 'A'); err != nil { t.Fatal(err) }
	operations := state.TextOperations()
	if len(operations) != 3 || operations[0].Text != "A" || operations[1].Text != "B" || operations[2].Text != "A" {
		t.Fatalf("widthshow operations = %+v; want A, B, A", operations)
	}
	want := []Point{{X: 10, Y: 20}, {X: 18.67, Y: 21}, {X: 25.34, Y: 21}}
	for i := range want {
		if math.Abs(operations[i].Origin.X-want[i].X) > 1e-9 || math.Abs(operations[i].Origin.Y-want[i].Y) > 1e-9 {
			t.Errorf("glyph %d origin = %+v; want %+v", i, operations[i].Origin, want[i])
		}
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-34.01) > 1e-9 || math.Abs(position.Y-22) > 1e-9 {
		t.Fatalf("widthshow final position = %+v; want (34.01,22)", position)
	}
}

func TestSpacingShowOperationsPreserveMappedUnknownGlyphAsZeroAdvance(t *testing.T) {
	newState := func(t *testing.T, custom bool) (*State, *raster.Surface) {
		t.Helper()
		surface, err := raster.NewSurface(64, 32)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
		if err != nil {
			t.Fatal(err)
		}
		if custom {
			encoding := font.Encoding
			encoding['B'] = "notARealGlyph"
			font = font.WithEncoding(encoding)
		}
		if err := state.SetFont(font); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(10, 20); err != nil {
			t.Fatal(err)
		}
		return state, surface
	}

	t.Run("ashow", func(t *testing.T) {
		state, surface := newState(t, true)
		if err := state.AShow([]byte("ABC"), 1, 0); err != nil {
			t.Fatalf("AShow with mapped unknown glyph: %v", err)
		}
		operations := state.TextOperations()
		if len(operations) != 3 {
			t.Fatalf("ashow operations = %+v; want three source-preserving events", operations)
		}
		wantOrigins := []Point{{X: 10, Y: 20}, {X: 17.67, Y: 20}, {X: 18.67, Y: 20}}
		for i, want := range wantOrigins {
			if operations[i].Origin != want {
				t.Errorf("ashow glyph %d origin = %+v; want %+v", i, operations[i].Origin, want)
			}
		}
		if got := []string{operations[0].Text, operations[1].Text, operations[2].Text}; !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
			t.Fatalf("ashow source events = %q; want [A B C]", got)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(position.X-26.89) > 1e-9 || position.Y != 20 {
			t.Fatalf("ashow final position = %+v; want (26.89,20)", position)
		}
		baseline, baselineSurface := newState(t, false)
		if err := baseline.Show([]byte("A")); err != nil {
			t.Fatal(err)
		}
		if err := baseline.MoveTo(18.67, 20); err != nil {
			t.Fatal(err)
		}
		if err := baseline.Show([]byte("C")); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(surface.RGBA().Pix, baselineSurface.RGBA().Pix) {
			t.Fatal("ashow mapped unknown glyph painted pixels or shifted neighboring glyphs")
		}
	})

	t.Run("widthshow", func(t *testing.T) {
		state, surface := newState(t, true)
		if err := state.WidthShow([]byte("ABC"), 2, 0, 'B'); err != nil {
			t.Fatalf("WidthShow with mapped unknown glyph: %v", err)
		}
		operations := state.TextOperations()
		if len(operations) != 3 {
			t.Fatalf("widthshow operations = %+v; want three source-preserving events", operations)
		}
		wantOrigins := []Point{{X: 10, Y: 20}, {X: 16.67, Y: 20}, {X: 18.67, Y: 20}}
		for i, want := range wantOrigins {
			if operations[i].Origin != want {
				t.Errorf("widthshow glyph %d origin = %+v; want %+v", i, operations[i].Origin, want)
			}
		}
		if got := []string{operations[0].Text, operations[1].Text, operations[2].Text}; !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
			t.Fatalf("widthshow source events = %q; want [A B C]", got)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(position.X-25.89) > 1e-9 || position.Y != 20 {
			t.Fatalf("widthshow final position = %+v; want (25.89,20)", position)
		}
		baseline, baselineSurface := newState(t, false)
		if err := baseline.Show([]byte("A")); err != nil {
			t.Fatal(err)
		}
		if err := baseline.MoveTo(18.67, 20); err != nil {
			t.Fatal(err)
		}
		if err := baseline.Show([]byte("C")); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(surface.RGBA().Pix, baselineSurface.RGBA().Pix) {
			t.Fatal("widthshow mapped unknown glyph painted pixels or shifted neighboring glyphs")
		}
	})
}

func TestWidthShowRejectsInvalidRunBeforePainting(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	// Clear this byte explicitly: the default StandardEncoding has a defined
	// high-byte glyph, so 0x80 alone is not an unmapped-byte fixture.
	encoding := font.Encoding
	encoding[0x80] = ""
	font = font.WithEncoding(encoding)
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 1); err != nil { t.Fatal(err) }
	before := append([]byte(nil), surface.RGBA().Pix...)
	if err := state.WidthShow([]byte{'A', 0x80}, 1, 0, 'A'); !errors.Is(err, ErrUnsupportedFontMetrics) {
		t.Fatalf("WidthShow unsupported byte error = %v; want ErrUnsupportedFontMetrics", err)
	}
	if len(state.TextOperations()) != 0 { t.Fatalf("failed WidthShow recorded %d glyphs", len(state.TextOperations())) }
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if position != (Point{X: 1, Y: 1}) { t.Fatalf("failed WidthShow advanced position to %+v", position) }
	if !bytes.Equal(surface.RGBA().Pix, before) { t.Fatal("failed WidthShow painted pixels before rejecting the unmapped byte") }
}


// FontMatrix translation moves painted glyphs but must not change the
// text cursor's advance. The translated origin is shared by all backends.
func TestShowAppliesFontMatrixTranslationToGlyphOrigin(t *testing.T) {
    surface, err := raster.NewSurface(64, 32)
    if err != nil { t.Fatal(err) }
    state, err := NewState(surface)
    if err != nil { t.Fatal(err) }
    font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01, TX: 2, TY: 3})
    if err != nil { t.Fatal(err) }
    if err := state.SetFont(font); err != nil { t.Fatal(err) }
    if err := state.MoveTo(5, 6); err != nil { t.Fatal(err) }
    if err := state.Show([]byte("A")); err != nil { t.Fatal(err) }
    operations := state.TextOperations()
    if len(operations) != 1 { t.Fatalf("text operation count = %d; want 1", len(operations)) }
    if operations[0].Origin != (Point{X: 7, Y: 9}) {
        t.Fatalf("glyph origin = %+v; want (7,9)", operations[0].Origin)
    }
    if operations[0].Matrix.TX != 0 || operations[0].Matrix.TY != 0 {
        t.Fatalf("glyph linear matrix retained translation: %+v", operations[0].Matrix)
    }
    position, err := state.TextPosition()
    if err != nil { t.Fatal(err) }
    if math.Abs(position.X-11.67) > 1e-9 || math.Abs(position.Y-6) > 1e-9 {
        t.Fatalf("text position = %+v; want (11.67,6), excluding FontMatrix translation", position)
    }
}

func TestCore14FontAliasesUseExplicitMetricSubstitutions(t *testing.T) {
	tests := []struct {
		alias string
		base  string
	}{
		{"NimbusSans-Regular", "Helvetica"},
		{"NimbusSans-Bold", "Helvetica-Bold"},
		{"NimbusSans-Italic", "Helvetica-Oblique"},
		{"NimbusSans-BoldItalic", "Helvetica-BoldOblique"},
		{"NimbusRoman-Regular", "Times-Roman"},
		{"NimbusRoman-Bold", "Times-Bold"},
		{"NimbusRoman-Italic", "Times-Italic"},
		{"NimbusRoman-BoldItalic", "Times-BoldItalic"},
		{"NimbusMonoPS-Regular", "Courier"},
		{"NimbusMonoPS-Bold", "Courier-Bold"},
		{"NimbusMonoPS-Italic", "Courier-Oblique"},
		{"NimbusMonoPS-BoldItalic", "Courier-BoldOblique"},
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
		{"LiberationSans", "Helvetica"},
		{"LiberationSans-Regular", "Helvetica"},
		{"LiberationSans-Bold", "Helvetica-Bold"},
		{"LiberationSans-Italic", "Helvetica-Oblique"},
		{"LiberationSans-BoldItalic", "Helvetica-BoldOblique"},
		{"LiberationSerif", "Times-Roman"},
		{"LiberationSerif-Regular", "Times-Roman"},
		{"LiberationSerif-Bold", "Times-Bold"},
		{"LiberationSerif-Italic", "Times-Italic"},
		{"LiberationSerif-BoldItalic", "Times-BoldItalic"},
		{"LiberationMono", "Courier"},
		{"LiberationMono-Regular", "Courier"},
		{"LiberationMono-Bold", "Courier-Bold"},
		{"LiberationMono-Italic", "Courier-Oblique"},
		{"LiberationMono-BoldItalic", "Courier-BoldOblique"},
	}
	for _, tt := range tests {
		t.Run(tt.alias, func(t *testing.T) {
			got, ok := Core14BaseFont(tt.alias)
			if !ok || got != tt.base {
				t.Fatalf("Core14BaseFont(%q) = %q, %v; want %q, true", tt.alias, got, ok, tt.base)
			}
			aliasFont, err := NewFont(tt.alias, Matrix{A: 0.01, D: 0.01})
			if err != nil { t.Fatal(err) }
			baseFont, err := NewFont(tt.base, Matrix{A: 0.01, D: 0.01})
			if err != nil { t.Fatal(err) }
			aliasWidth, err := aliasFont.StringWidth([]byte("AV 09"))
			if err != nil { t.Fatal(err) }
			baseWidth, err := baseFont.StringWidth([]byte("AV 09"))
			if err != nil { t.Fatal(err) }
			if aliasWidth != baseWidth {
				t.Fatalf("alias width = %+v; base width = %+v", aliasWidth, baseWidth)
			}
		})
	}
	if _, ok := Core14BaseFont("SomeCustomFont"); ok {
		t.Fatal("unknown font unexpectedly received a Core 14 substitution")
	}
}


func TestFontEncodingRemapsGlyphMetricsAndRasterOutput(t *testing.T) {
	surface, err := raster.NewSurface(80, 32)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := NewFont("Helvetica", Matrix{A: 0.02, D: 0.02})
	if err != nil { t.Fatal(err) }
	encoding := standardEncodingGlyphNames
	encoding['A'] = "B"
	font = font.WithEncoding(encoding)
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
	width, err := font.StringWidth([]byte("A"))
	if err != nil { t.Fatal(err) }
	base, err := NewFont("Helvetica", Matrix{A: 0.02, D: 0.02})
	if err != nil { t.Fatal(err) }
	want, err := base.StringWidth([]byte("B"))
	if err != nil { t.Fatal(err) }
	if width != want { t.Fatalf("custom-encoded width = %+v; want glyph B width %+v", width, want) }
	if err := state.Show([]byte("A")); err != nil {
		t.Fatal(err)
	}
	ops := state.TextOperations()
	if len(ops) != 1 || ops[0].Text != "A" {
		t.Fatalf("text operation = %+v; want original encoded byte retained", ops)
	}

	baselineSurface, err := raster.NewSurface(80, 32)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := NewState(baselineSurface)
	if err != nil {
		t.Fatal(err)
	}
	baselineFont, err := NewFont("Helvetica", Matrix{A: 0.02, D: 0.02})
	if err != nil {
		t.Fatal(err)
	}
	if err := baseline.SetFont(baselineFont); err != nil {
		t.Fatal(err)
	}
	if err := baseline.MoveTo(2, 25); err != nil {
		t.Fatal(err)
	}
	if err := baseline.Show([]byte("B")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(surface.RGBA().Pix, baselineSurface.RGBA().Pix) {
		t.Fatal("custom-encoded A raster differs from StandardEncoding glyph B")
	}
}


func TestFontScalePreservesCustomEncoding(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	encoding['A'] = "B"
	font = font.WithEncoding(encoding)

	scaled, err := font.Scale(12)
	if err != nil {
		t.Fatal(err)
	}
	if name, ok := scaled.GlyphName('A'); !ok || name != "B" {
		t.Fatalf("scaled Encoding[A] = %q, %v; want B", name, ok)
	}
	if math.Abs(scaled.Matrix.A-0.012) > 1e-12 || math.Abs(scaled.Matrix.D-0.012) > 1e-12 {
		t.Fatalf("scaled FontMatrix = %+v; want 0.012 diagonal", scaled.Matrix)
	}
	if name, ok := font.GlyphName('A'); !ok || name != "B" {
		t.Fatalf("source font Encoding[A] changed: %q, %v", name, ok)
	}
}

// TestShowUsesUnicodeFallbackForCustomGlyphNames protects the boundary between
// document text semantics and the deliberately ASCII-only bitmap rasterizer.
// Unicode-mappable glyphs retain their original encoding for vector backends,
// while raster output uses the documented '?' placeholder and AFM advance.
func TestShowUsesUnicodeFallbackForCustomGlyphNames(t *testing.T) {
	for _, test := range []struct {
		name string
		glyph string
		wantWidth float64
	}{
		// Aacute has a known Core 14 AFM advance equal to Helvetica A (667).
		// Supplementary glyphs without an explicit metric retain the '?' advance (556).
		{name: "accented BMP glyph with known AFM metric", glyph: "Aacute", wantWidth: 6.67},
		{name: "supplementary Unicode glyph using placeholder metric", glyph: "uniD83DDE00", wantWidth: 5.56},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(32, 24)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.01, D: -0.01})
			if err != nil { t.Fatal(err) }
			encoding := font.Encoding
			encoding['A'] = test.glyph
			font = font.WithEncoding(encoding)
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 18); err != nil { t.Fatal(err) }
			width, err := font.StringWidth([]byte("A"))
			if err != nil { t.Fatalf("StringWidth(%q): %v", test.glyph, err) }
			if math.Abs(width.X-test.wantWidth) > 1e-9 || width.Y != 0 {
				t.Fatalf("width for %s = %+v; want (%.2f, 0)", test.glyph, width, test.wantWidth)
			}
			if err := state.Show([]byte("A")); err != nil { t.Fatalf("Show(%q): %v", test.glyph, err) }
			operations := state.TextOperations()
			if len(operations) != 1 || operations[0].Text != "A" || !operations[0].EncodingSet || operations[0].Encoding['A'] != test.glyph {
				t.Fatalf("text operation did not preserve original glyph mapping: %+v", operations)
			}
			painted := false
			for _, value := range surface.RGBA().Pix { if value != 0 { painted = true; break } }
			if !painted { t.Fatal("Unicode fallback did not paint the raster placeholder") }
		})
	}
}

// TestShowSupportsCore14MetricAliases verifies that the raster painter uses
// the same canonical Core 14 face as StringWidth for recognized aliases.
func TestShowSupportsCore14MetricAliases(t *testing.T) {
	tests := []struct { name, base string }{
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
		{"LiberationSans", "Helvetica"},
		{"LiberationSans-Regular", "Helvetica"},
		{"LiberationSans-Bold", "Helvetica-Bold"},
		{"LiberationSans-Italic", "Helvetica-Oblique"},
		{"LiberationSans-BoldItalic", "Helvetica-BoldOblique"},
		{"LiberationSerif", "Times-Roman"},
		{"LiberationSerif-Regular", "Times-Roman"},
		{"LiberationSerif-Bold", "Times-Bold"},
		{"LiberationSerif-Italic", "Times-Italic"},
		{"LiberationSerif-BoldItalic", "Times-BoldItalic"},
		{"LiberationMono", "Courier"},
		{"LiberationMono-Regular", "Courier"},
		{"LiberationMono-Bold", "Courier-Bold"},
		{"LiberationMono-Italic", "Courier-Oblique"},
		{"LiberationMono-BoldItalic", "Courier-BoldOblique"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 24)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont(test.name, Matrix{A: 0.01, D: -0.01})
			if err != nil { t.Fatal(err) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 18); err != nil { t.Fatal(err) }
			if err := state.Show([]byte("A")); err != nil {
				t.Fatalf("Show with alias %q (base %q): %v", test.name, test.base, err)
			}
			operations := state.TextOperations()
			if len(operations) != 1 || operations[0].FontName != test.name {
				t.Fatalf("text operation = %+v; want original alias %q retained", operations, test.name)
			}
		})
	}
}

// Nested gsave/grestore must restore the CTM used for subsequent glyphs while
// preserving the text cursor's already-computed device-space position.
func TestShowUsesRestoredCTMAfterNestedGraphicsStateRestore(t *testing.T) {
	surface, err := raster.NewSurface(64, 40)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(5, 20); err != nil {
		t.Fatal(err)
	}

	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	if err := state.ConcatCTM(Matrix{A: 2, D: 2}); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 1, B: 0.5, C: 0.25, D: 3, TX: 10, TY: -4}); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("B")); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("C")); err != nil {
		t.Fatal(err)
	}

	operations := state.TextOperations()
	if len(operations) != 3 {
		t.Fatalf("text operation count = %d; want 3", len(operations))
	}
	wantMatrices := []Matrix{
		{A: 0.01, B: 0.005, C: 0.0025, D: 0.03},
		{A: 0.02, D: 0.02},
		{A: 0.01, D: 0.01},
	}
	wantOrigins := []Point{
		{X: 5, Y: 20},
		{X: 11.67, Y: 23.335},
		{X: 25.01, Y: 23.335},
	}
	for i, operation := range operations {
		if operation.Matrix != wantMatrices[i] {
			t.Errorf("glyph %q matrix = %+v; want %+v", operation.Text, operation.Matrix, wantMatrices[i])
		}
		if math.Abs(operation.Origin.X-wantOrigins[i].X) > 1e-9 ||
			math.Abs(operation.Origin.Y-wantOrigins[i].Y) > 1e-9 {
			t.Errorf("glyph %q origin = %+v; want %+v", operation.Text, operation.Origin, wantOrigins[i])
		}
	}
	position, err := state.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	// Helvetica's C glyph advances 722/1000 em, unlike A and B.
	// The final cursor therefore ends at 25.01 + 7.22 = 32.23.
	if math.Abs(position.X-32.23) > 1e-9 || math.Abs(position.Y-23.335) > 1e-9 {
		t.Fatalf("final text position = %+v; want (32.23,23.335)", position)
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("graphics state depth = %d; want 0", got)
	}
}

func TestDashPathCarriesTinyDashPhaseAcrossLineAndCubicSegments(t *testing.T) {
	const firstLength = 2.525e-11
	const secondLength = 2.475e-11
	mid := Point{X: firstLength}
	end := Point{X: firstLength + secondLength}
	path := []Subpath{{
		Points: []Point{{}, mid, end},
		Segments: []PathSegment{
			{Command: PathSegmentLine, End: mid},
			{
				Command: PathSegmentCubic,
				Control1: Point{X: firstLength + secondLength/3},
				Control2: Point{X: firstLength + 2*secondLength/3},
				End: end,
			},
		},
	}}
	runs := DashPath(path, []float64{5e-13, 5e-13}, 0, Identity())
	if len(runs) != 50 {
		t.Fatalf("tiny dash phase across line and cubic produced %d runs; want 50", len(runs))
	}

	// The line/cubic boundary falls halfway through an on interval. The
	// corresponding run must retain both native command types.
	foundCrossSegmentRun := false
	for i, run := range runs {
		if len(run.Segments) < 2 {
			continue
		}
		hasLine, hasCubic := false, false
		for j, segment := range run.Segments {
			switch segment.Command {
			case PathSegmentLine:
				hasLine = true
			case PathSegmentCubic:
				hasCubic = true
			default:
				t.Fatalf("run %d segment %d has unexpected command %q", i, j, segment.Command)
			}
		}
		if hasLine && hasCubic {
			foundCrossSegmentRun = true
			break
		}
	}
	if !foundCrossSegmentRun {
		t.Fatal("no dash run remained continuous across the line/cubic boundary")
	}
}

func TestDashPathCarriesPhaseAcrossCurvedCubicsUnderShearedCTM(t *testing.T) {
	ctm := Matrix{A: 1.7, B: 0.35, C: -0.2, D: 0.8}
	metric := newDashMetric(ctm)
	transform := func(p Point) Point {
		return Point{X: ctm.A*p.X + ctm.C*p.Y, Y: ctm.B*p.X + ctm.D*p.Y}
	}

	// Both cubics are genuinely curved and meet with a continuous tangent.
	p0 := Point{}
	p1 := Point{X: 2e-12, Y: 4e-12}
	p2 := Point{X: 6e-12, Y: 7e-12}
	p3 := Point{X: 1e-11, Y: 1e-11}
	p4 := Point{X: 1.4e-11, Y: 1.3e-11}
	p5 := Point{X: 1.8e-11, Y: 1.2e-11}
	p6 := Point{X: 2.2e-11, Y: 1e-11}
	firstLength := metric.cubicLength(transform(p0), transform(p1), transform(p2), transform(p3), 1)
	secondLength := metric.cubicLength(transform(p3), transform(p4), transform(p5), transform(p6), 1)
	if firstLength <= 1e-12 || secondLength <= 1e-12 {
		t.Fatalf("test curves unexpectedly short: first=%g second=%g", firstLength, secondLength)
	}

	const period = 1e-12
	// Arrange for the join to occur one quarter-period into an on interval.
	phase := math.Mod(period-math.Mod(firstLength, period)+period/4, period)
	path := []Subpath{{
		Points: []Point{transform(p0), transform(p3), transform(p6)},
		Segments: []PathSegment{
			{Command: PathSegmentCubic, Control1: transform(p1), Control2: transform(p2), End: transform(p3)},
			{Command: PathSegmentCubic, Control1: transform(p4), Control2: transform(p5), End: transform(p6)},
		},
	}}
	runs := DashPath(path, []float64{period / 2, period / 2}, phase, ctm)
	if len(runs) < 2 {
		t.Fatalf("curved sheared path produced %d runs; want multiple tiny dash runs", len(runs))
	}

	foundCrossSegmentRun := false
	for i, run := range runs {
		if len(run.Segments) < 2 {
			continue
		}
		allCubic := true
		for j, segment := range run.Segments {
			if segment.Command != PathSegmentCubic {
				t.Fatalf("run %d segment %d lost native cubic geometry: %+v", i, j, segment)
			}
		}
		if allCubic {
			foundCrossSegmentRun = true
			break
		}
	}
	if !foundCrossSegmentRun {
		t.Fatal("dash interval was not preserved across the curved cubic join under a sheared CTM")
	}
	if math.IsNaN(secondLength) || math.IsInf(secondLength, 0) {
		t.Fatalf("second transformed cubic length is not finite: %g", secondLength)
	}
}

func TestDashPathMergesCurvedRunsAcrossClosedSeamUnderShearedCTM(t *testing.T) {
	ctm := Matrix{A: 1.4, B: 0.3, C: -0.25, D: 0.9}
	metric := newDashMetric(ctm)
	transform := func(p Point) Point {
		return Point{X: ctm.A*p.X + ctm.C*p.Y, Y: ctm.B*p.X + ctm.D*p.Y}
	}

	p0 := Point{X: 1e-11, Y: 2e-11}
	p1 := Point{X: 4e-12, Y: 7e-12}
	p2 := Point{X: -3e-12, Y: 7e-12}
	p3 := Point{X: -8e-12, Y: 1e-11}
	p4 := Point{X: -1.2e-11, Y: 1.3e-11}
	p5 := Point{X: -4e-12, Y: 1.8e-11}

	device := [6]Point{
		transform(p0), transform(p1), transform(p2),
		transform(p3), transform(p4), transform(p5),
	}
	firstLength := metric.cubicLength(device[0], device[1], device[2], device[3], 1)
	secondLength := metric.cubicLength(device[3], device[4], device[5], device[0], 1)
	closingLength := metric.lineLength(device[0], device[0])
	// The second cubic returns to the initial point, so this closed contour
	// has no extra closing chord. Keep the explicit zero closing length here
	// to make the perimeter calculation's topology unambiguous.
	perimeter := firstLength + secondLength + closingLength
	if !finite(perimeter) || perimeter <= 0 {
		t.Fatalf("invalid transformed closed-curve perimeter: %g", perimeter)
	}

	// The perimeter ends one quarter-period into an on interval. Since the
	// initial phase is also on, the first and last dash pieces must be joined.
	const periods = 20.25
	period := perimeter / periods
	subpath := Subpath{
		Points: []Point{device[0], device[3], device[0]},
		Segments: []PathSegment{
			{Command: PathSegmentCubic, Control1: device[1], Control2: device[2], End: device[3]},
			{Command: PathSegmentCubic, Control1: device[4], Control2: device[5], End: device[0]},
		},
		Closed: true,
	}
	runs := DashPath([]Subpath{subpath}, []float64{period / 2, period / 2}, 0, ctm)
	if len(runs) != 20 {
		t.Fatalf("closed curved path produced %d dash runs; want 20 after joining the seam-crossing run", len(runs))
	}

	seamRun := runs[0]
	if len(seamRun.Segments) < 2 {
		t.Fatalf("seam-crossing run has %d native segments; want closing and initial cubic pieces", len(seamRun.Segments))
	}
	for i, segment := range seamRun.Segments {
		if segment.Command != PathSegmentCubic {
			t.Fatalf("seam run segment %d lost native cubic geometry: %+v", i, segment)
		}
	}
	// The merged run is ordered from the final piece of the returning
	// cubic (ending at the seam) into the initial piece of the first cubic.
	if seamRun.Segments[0].End != device[0] ||
		seamRun.Segments[len(seamRun.Segments)-1].End == device[3] {
		t.Fatalf("seam run did not preserve both sides of the closed cubic seam: %+v", seamRun.Segments)
	}
	if seamRun.Closed {
		t.Fatal("a partial dash crossing the seam was incorrectly marked as a fully closed subpath")
	}
}

func TestDashPathMergesClosedSingleCubicSeamWithinOneCurve(t *testing.T) {
	ctm := Matrix{A: 1.25, B: 0.2, C: -0.15, D: 0.85}
	metric := newDashMetric(ctm)
	transform := func(p Point) Point {
		return Point{X: ctm.A*p.X + ctm.C*p.Y, Y: ctm.B*p.X + ctm.D*p.Y}
	}
	p0 := Point{X: 2e-11, Y: 1e-11}
	p1 := Point{X: 9e-12, Y: 2.4e-11}
	p2 := Point{X: -8e-12, Y: 2.1e-11}
	p3 := p0
	device0, device1, device2 := transform(p0), transform(p1), transform(p2)
	length := metric.cubicLength(device0, device1, device2, transform(p3), 1)
	if !finite(length) || length <= 0 {
		t.Fatalf("invalid closed cubic length: %g", length)
	}

	// The cubic is a single closed loop. Its start/end seam lies within the
	// same geometric curve, rather than between two source path segments.
	const periods = 12.25
	period := length / periods
	subpath := Subpath{
		Points: []Point{device0, transform(p3)},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: device1,
			Control2: device2,
			End: transform(p3),
		}},
		Closed: true,
	}
	runs := DashPath([]Subpath{subpath}, []float64{period / 2, period / 2}, 0, ctm)
	if len(runs) != 12 {
		t.Fatalf("closed single-cubic path produced %d dash runs; want 12 after seam merging", len(runs))
	}
	seamRun := runs[0]
	if len(seamRun.Segments) < 2 {
		t.Fatalf("seam-crossing run retained %d cubic pieces; want both sides of the curve seam", len(seamRun.Segments))
	}
	for i, segment := range seamRun.Segments {
		if segment.Command != PathSegmentCubic {
			t.Fatalf("seam run segment %d lost native cubic geometry: %+v", i, segment)
		}
	}
	if seamRun.Closed {
		t.Fatal("partial dash crossing the cubic seam was incorrectly marked as a fully closed path")
	}
	if seamRun.Points[0] == seamRun.Points[len(seamRun.Points)-1] {
		t.Fatal("partial seam-crossing run retained a duplicate seam endpoint")
	}
}


func TestDashPathKeepsNativeCubicRunsSeparateAcrossOffSeamUnderShear(t *testing.T) {
	ctm := Matrix{A: 1.25, B: 0.2, C: -0.15, D: 0.85}
	metric := newDashMetric(ctm)
	transform := func(p Point) Point {
		return Point{X: ctm.A*p.X + ctm.C*p.Y, Y: ctm.B*p.X + ctm.D*p.Y}
	}
	p0 := Point{X: 2e-11, Y: 1e-11}
	p1 := Point{X: 9e-12, Y: 2.4e-11}
	p2 := Point{X: -8e-12, Y: 2.1e-11}
	device0, device1, device2 := transform(p0), transform(p1), transform(p2)
	length := metric.cubicLength(device0, device1, device2, device0, 1)
	if !finite(length) || length <= 0 {
		t.Fatalf("invalid closed cubic length: %g", length)
	}

	// Keep the seam inside an off interval on both sides: the perimeter is
	// exactly 12 dash periods and the initial phase is 0.75 periods.
	const periods = 12.0
	period := length / periods
	subpath := Subpath{
		Points: []Point{device0, device0},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: device1,
			Control2: device2,
			End: device0,
		}},
		Closed: true,
	}
	runs := DashPath([]Subpath{subpath}, []float64{period / 2, period / 2}, period*0.75, ctm)
	if len(runs) != 12 {
		t.Fatalf("closed cubic with an off seam produced %d runs; want 12 independent on-runs", len(runs))
	}
	seam := device0
	first, last := runs[0].Points, runs[len(runs)-1].Points
	if len(first) < 2 || len(last) < 2 {
		t.Fatalf("off-seam dash produced degenerate edge runs: first=%+v last=%+v", first, last)
	}
	if first[0] == seam || last[len(last)-1] == seam {
		t.Fatalf("runs were incorrectly joined across the off seam at %+v: first=%+v last=%+v", seam, first, last)
	}
	for i, run := range runs {
		if run.Closed {
			t.Fatalf("partial dash run %d was incorrectly marked closed", i)
		}
		if len(run.Segments) == 0 {
			t.Fatalf("native cubic run %d lost its curve segments", i)
		}
		for j, segment := range run.Segments {
			if segment.Command != PathSegmentCubic {
				t.Fatalf("run %d segment %d lost native cubic geometry: %+v", i, j, segment)
			}
		}
	}
}


func TestDashPathNativeCubicClosedContourZeroOffEntriesRemainClosed(t *testing.T) {
	start := Point{X: 3, Y: 4}
	end := Point{X: 15, Y: 4}
	path := []Subpath{{
		Points: []Point{start, end},
		Segments: []PathSegment{{
			Command: PathSegmentCubic,
			Control1: Point{X: 3, Y: 16},
			Control2: Point{X: 15, Y: 16},
			End: end,
		}},
		Closed: true,
	}}

	runs := DashPath(path, []float64{1, 0}, 0, Identity())
	if len(runs) != 1 {
		t.Fatalf("zero-length off entries split a closed cubic into %d runs; want one: %+v", len(runs), runs)
	}
	run := runs[0]
	if !run.Closed {
		t.Fatalf("continuous zero-gap cubic lost its closed topology: %+v", run)
	}
	if len(run.Segments) < 2 {
		t.Fatalf("closed cubic retained only %d native segments; want split cubic pieces and its closing edge", len(run.Segments))
	}
	if run.Segments[0].Command != PathSegmentCubic {
		t.Fatalf("first native segment command = %v; want cubic", run.Segments[0].Command)
	}
	for i, segment := range run.Segments {
		if segment.Command != PathSegmentCubic && segment.Command != PathSegmentLine {
			t.Fatalf("unexpected native segment command at %d: %+v", i, segment)
		}
	}
	lastSegment := run.Segments[len(run.Segments)-1]
	if lastSegment.Command != PathSegmentLine || lastSegment.End != start {
		t.Fatalf("final native segment = %+v; want closing line ending at seam %+v", lastSegment, start)
	}
	if run.Points[0] != start || run.Points[len(run.Points)-1] == start {
		t.Fatalf("closed run point topology = %+v..%+v; want unique seam vertex in points", run.Points[0], run.Points[len(run.Points)-1])
	}
}

func TestMiterLimitValidationAndStrokeRecording(t *testing.T) {
	surface,err:=raster.NewSurface(12,12);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	for _,value:=range []float64{0,-1,math.NaN(),math.Inf(1)} { if err:=state.SetMiterLimit(value);!errors.Is(err,ErrInvalidMiterLimit){t.Errorf("SetMiterLimit(%v) error = %v",value,err)} }
	if err:=state.SetMiterLimit(2);err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1,8);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(6,3);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(11,8);err!=nil{t.Fatal(err)}
	if err:=state.Stroke();err!=nil{t.Fatal(err)}
	ops:=state.Operations();if len(ops)!=1||ops[0].MiterLimit!=2{t.Fatalf("recorded miter limit = %+v; want 2",ops)}
}


func TestAffineMiterVectorDegenerateAndNearReversal(t *testing.T) {
	tests := []struct {
		name string
		a, vertex, b Point
		wantOK bool
		wantRatio float64
	}{
		{
			name: "right angle",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 1, Y: 1},
			wantOK: true, wantRatio: math.Sqrt2,
		},
		{
			name: "straight continuation",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 2, Y: 0},
			wantOK: false,
		},
		{
			name: "exact reversal",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 0, Y: 0},
			wantOK: false,
		},
		{
			name: "near reversal below denominator threshold",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 0, Y: 1e-6},
			wantOK: false,
		},
		{
			name: "near reversal above denominator threshold",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 0, Y: 2e-6},
			wantOK: true,
		},
		{
			name: "zero length incoming segment",
			a: Point{X: 1, Y: 1}, vertex: Point{X: 1, Y: 1}, b: Point{X: 2, Y: 2},
			wantOK: false,
		},
		{
			name: "non-finite endpoint",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: math.Inf(1), Y: 1},
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, ratio, ok := affineMiterVector(tc.a, tc.vertex, tc.b)
			if ok != tc.wantOK {
				t.Fatalf("affineMiterVector valid = %t, want %t (ratio=%g)", ok, tc.wantOK, ratio)
			}
			if !ok {
				return
			}
			if !finite(ratio) || ratio <= 1 {
				t.Fatalf("valid miter ratio = %g; want finite value greater than one", ratio)
			}
			if tc.wantRatio != 0 && math.Abs(ratio-tc.wantRatio) > 1e-12 {
				t.Fatalf("miter ratio = %.17g, want %.17g", ratio, tc.wantRatio)
			}
		})
	}
}

func TestAffineMiterVectorIsInvariantToSegmentScale(t *testing.T) {
	tests := []struct {
		name string
		a, vertex, b Point
	}{
		{
			name: "unit segments",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1, Y: 0}, b: Point{X: 1, Y: 1},
		},
		{
			name: "unequal segment lengths",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 7, Y: 0}, b: Point{X: 7, Y: 11},
		},
		{
			name: "very small coordinates",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1e-150, Y: 0}, b: Point{X: 1e-150, Y: 1e-150},
		},
		{
			name: "very large coordinates",
			a: Point{X: 0, Y: 0}, vertex: Point{X: 1e150, Y: 0}, b: Point{X: 1e150, Y: 1e150},
		},
	}

	var wantX, wantY, wantRatio float64
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mx, my, ratio, ok := affineMiterVector(tc.a, tc.vertex, tc.b)
			if !ok {
				t.Fatal("affineMiterVector rejected a finite right-angle join")
			}
			if i == 0 {
				wantX, wantY, wantRatio = mx, my, ratio
				return
			}
			const tolerance = 1e-12
			if math.Abs(mx-wantX) > tolerance ||
				math.Abs(my-wantY) > tolerance ||
				math.Abs(ratio-wantRatio) > tolerance {
				t.Fatalf("miter vector = (%g, %g), ratio %g; want (%g, %g), ratio %g",
					mx, my, ratio, wantX, wantY, wantRatio)
			}
		})
	}
}

func TestMiterLimitComparisonIsInclusiveAtExactRatio(t *testing.T) {
	limits := []struct {
		name      string
		value     float64
		wantMiter bool
	}{
		{name: "exact ratio remains miter", value: math.Sqrt2, wantMiter: true},
		{name: "one representable step below bevels", value: math.Nextafter(math.Sqrt2, 0), wantMiter: false},
	}

	for _, tc := range limits {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(17, 17)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineWidth(4); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineJoin(0); err != nil {
				t.Fatal(err)
			}
			if err := state.SetMiterLimit(tc.value); err != nil {
				t.Fatal(err)
			}
			// Draw only the join. Stroked path segments would mask the bevel/miter difference.
			identity := Matrix{A: 1, D: 1}
			state.drawJoinAffine(surface.RGBA().Bounds(), Point{X: 3, Y: 8}, Point{X: 8, Y: 8}, Point{X: 8, Y: 3}, identity, identity)

			// This sample is inside the miter triangle and outside the bevel triangle.
			gotMiterTip := surface.RGBA().RGBAAt(9, 9).A != 0
			if gotMiterTip != tc.wantMiter {
				t.Fatalf("miter-tip pixel coverage = %t with limit %.17g; want %t", gotMiterTip, tc.value, tc.wantMiter)
			}
		})
	}
}
func TestMiterLimitFallsBackToBevelWhenExceeded(t *testing.T) {
	surface, err := raster.NewSurface(17, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(4); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineJoin(0); err != nil {
		t.Fatal(err)
	}
	if err := state.SetMiterLimit(1); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(3, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(8, 3); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(13, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}
	if painted := surface.RGBA().RGBAAt(8, 1).A != 0; painted {
		t.Fatal("miter extending beyond the configured limit was not beveled")
	}
}


// TestImageOperationsRetainSourceColorSpace verifies that decoding to RGBA does
// not erase the original PostScript image color-space distinction.
func TestImageOperationsRetainSourceColorSpace(t *testing.T) {
	matrix := Matrix{A: 1, D: 1}
	newState := func(t *testing.T) *State {
		t.Helper()
		surface, err := raster.NewSurface(2, 2)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}

	gray := newState(t)
	if err := gray.DrawImage(1, 1, 8, matrix, []byte{0x80}); err != nil {
		t.Fatal(err)
	}
	grayOps := gray.ImageOperations()
	if len(grayOps) != 1 || grayOps[0].ColorSpace != ImageColorSpaceGray {
		t.Fatalf("grayscale image operation = %#v; want DeviceGray source metadata", grayOps)
	}

	rgb := newState(t)
	if err := rgb.DrawColorImage(1, 1, matrix, []byte{0x80, 0x40, 0x20}); err != nil {
		t.Fatal(err)
	}
	rgbOps := rgb.ImageOperations()
	if len(rgbOps) != 1 || rgbOps[0].ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("RGB image operation = %#v; want DeviceRGB source metadata", rgbOps)
	}

	mask := newState(t)
	if err := mask.DrawImageMask(1, 1, true, matrix, []byte{0x80}); err != nil {
		t.Fatal(err)
	}
	maskOps := mask.ImageOperations()
	if len(maskOps) != 1 || maskOps[0].ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("imagemask operation = %#v; want RGB paint-color metadata", maskOps)
	}

	grayOps[0].ColorSpace = ImageColorSpaceUnknown
	if got := gray.ImageOperations()[0].ColorSpace; got != ImageColorSpaceGray {
		t.Fatalf("mutating returned image metadata changed stored operation to %v", got)
	}
}


func TestImageDecodeMapsGrayAndRGBSamples(t *testing.T) {
	matrix := Identity()
	graySurface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	gray, err := NewState(graySurface)
	if err != nil { t.Fatal(err) }
	if err := gray.DrawImageWithDecode(1, 1, 8, matrix, []byte{0}, []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if got := graySurface.RGBA().RGBAAt(0, 0); got.R != 255 || got.G != 255 || got.B != 255 || got.A != 255 {
		t.Fatalf("inverted grayscale pixel = %+v; want opaque white", got)
	}

	rgbSurface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	rgb, err := NewState(rgbSurface)
	if err != nil { t.Fatal(err) }
	decode := []float64{1, 0, 0, 1, 0.25, 0.75}
	if err := rgb.DrawColorImageBitsWithDecode(1, 1, 8, matrix, []byte{0, 255, 128}, decode); err != nil {
		t.Fatal(err)
	}
	if got := rgbSurface.RGBA().RGBAAt(0, 0); got.R != 255 || got.G != 255 || got.B != 128 || got.A != 255 {
		t.Fatalf("decoded RGB pixel = %+v; want {255 255 128 255}", got)
	}
}

func TestImageDecodeReadsOneBitInterleavedRGBRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	// Each 2-pixel RGB row contains six meaningful bits and is padded
	// independently to a byte. The second row starts at byte 1, not bit 6.
	data := []byte{0x1c, 0xa8}
	decode := []float64{0.1, 0.9, 0.2, 0.8, 1, 0}
	if err := state.DrawColorImageBitsWithDecode(2, 2, 1, Identity(), data, decode); err != nil {
		t.Fatal(err)
	}
	want := []color.RGBA{
		{R: 26, G: 51, B: 255, A: 255},
		{R: 230, G: 204, B: 0, A: 255},
		{R: 230, G: 51, B: 0, A: 255},
		{R: 26, G: 204, B: 255, A: 255},
	}
	for index, expected := range want {
		x, y := index%2, index/2
		if got := surface.RGBA().RGBAAt(x, y); got != expected {
			t.Errorf("1-bit RGB pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
		}
	}
}

func TestImageDecodeRoundsFractionalHalfStepsConsistently(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	// The third 2-bit component is sample 1, whose Decode result is
	// mathematically 0.3 + (1/3)*(0.7-0.3) = 0.4333..., or 110.5
	// in 8-bit space. It must round half away from zero to 111.
	if err := state.DrawColorImageBitsWithDecode(1, 1, 2, Identity(), []byte{0x04}, []float64{0, 1, 0, 1, 0.3, 0.7}); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 0, B: 111, A: 255}) {
		t.Fatalf("fractional half-step RGB pixel = %+v; want {0 0 111 255}", got)
	}
}

func TestImageDecodeClipsExtremeOppositeSignEndpointsWithoutOverflow(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	// 2-bit samples 1 and 2 interpolate at 1/3 and 2/3. The naive
	// high-low expression overflows for these finite opposite-sign endpoints.
	decode := []float64{-math.MaxFloat64, math.MaxFloat64}
	if err := state.DrawImageWithDecode(2, 1, 2, Identity(), []byte{0x60}, decode); err != nil {
		t.Fatal(err)
	}
	want := []color.RGBA{
		{R: 0, G: 0, B: 0, A: 255},
		{R: 255, G: 255, B: 255, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("extreme Decode pixel %d = %+v; want %+v", x, got, expected)
		}
	}
}


func TestDeviceNImageDecodeClipsExtremeOppositeSignEndpointsWithoutOverflow(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Red"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			if len(tints) != 1 {
				t.Fatalf("DeviceN tint count = %d; want 1", len(tints))
			}
			return []float64{tints[0], 0, 0}, nil
		},
	}
	decode := []float64{-math.MaxFloat64, math.MaxFloat64}
	// Packed 2-bit samples 1 and 2 interpolate to opposite sides of zero.
	// Both results must remain finite and then clip to the tint interval.
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(2, 1, 2, Identity(), []byte{0x60}, decode, false, descriptor); err != nil {
		t.Fatal(err)
	}
	want := []color.RGBA{
		{R: 0, G: 0, B: 0, A: 255},
		{R: 255, G: 0, B: 0, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("extreme DeviceN Decode pixel %d = %+v; want %+v", x, got, expected)
		}
	}
}

func TestImageDecodeRejectsMalformedPairsAtomically(t *testing.T) {
	for _, decode := range [][]float64{
		{0, 1, 0, 1},
		{0, math.NaN()},
		{0, math.Inf(1)},
	} {
		surface, err := raster.NewSurface(1, 1)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		if err := state.DrawImageWithDecode(1, 1, 8, Identity(), []byte{0x80}, decode); !errors.Is(err, ErrInvalidImageDecode) {
			t.Fatalf("Decode %v error = %v; want ErrInvalidImageDecode", decode, err)
		}
		if got := len(state.ImageOperations()); got != 0 {
			t.Fatalf("invalid Decode recorded %d image operations; want none", got)
		}
	}
}


// TestShowRasterizesAdditionalLatinDiacritics verifies that glyphs already
// covered by the Core 14 Latin metric table do not silently fall back to the
// question-mark bitmap when their accent mask is available.
func TestShowRasterizesAdditionalLatinDiacritics(t *testing.T) {
	tests := []struct {
		glyph string
		base  string
	}{
		{"Ccedilla", "C"},
		{"ccedilla", "c"},
		{"Ccaron", "C"},
		{"ccaron", "c"},
		{"Ecaron", "E"},
		{"ecaron", "e"},
		{"Emacron", "E"},
		{"emacron", "e"},
		{"Ncaron", "N"},
		{"ncaron", "n"},
	}

	render := func(t *testing.T, glyphName string) []byte {
		t.Helper()
		surface, err := raster.NewSurface(32, 32)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil {
			t.Fatal(err)
		}
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(2, 26); err != nil {
			t.Fatal(err)
		}
		if err := state.Show([]byte{'X'}); err != nil {
			t.Fatalf("Show(%q): %v", glyphName, err)
		}
		return append([]byte(nil), surface.RGBA().Pix...)
	}

	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			if rasterAccentMask(test.glyph) == ([7]byte{}) {
				t.Fatalf("rasterAccentMask(%q) is empty", test.glyph)
			}
			got := render(t, test.glyph)
			wantBase := render(t, test.base)
			if bytes.Equal(got, wantBase) {
				t.Fatalf("rasterized %q is identical to its unaccented base glyph %q", test.glyph, test.base)
			}
			painted := false
			for offset := 3; offset < len(got); offset += 4 {
				if got[offset] != 0 {
					painted = true
					break
				}
			}
			if !painted {
				t.Fatalf("rasterized %q contains no painted pixels", test.glyph)
			}
		})
	}
}


// TestShowRasterizesCentralEuropeanDiacritics covers glyphs already present
// in the built-in Adobe glyph-name Unicode map but previously falling back to
// '?' because Core 14 advance and bitmap-accent mappings were incomplete.
func TestShowRasterizesCentralEuropeanDiacritics(t *testing.T) {
	tests := []struct {
		glyph string
		base  string
	}{
		{"Abreve", "A"}, {"abreve", "a"},
		{"Dcaron", "D"}, {"dcaron", "d"},
		{"Gbreve", "G"}, {"gbreve", "g"},
		{"Lacute", "L"}, {"lacute", "l"},
		{"Lcaron", "L"}, {"lcaron", "l"},
		{"Racute", "R"}, {"racute", "r"},
		{"Rcaron", "R"}, {"rcaron", "r"},
		{"Sacute", "S"}, {"sacute", "s"},
		{"Scaron", "S"}, {"scaron", "s"},
		{"Tcaron", "T"}, {"tcaron", "t"},
		{"Uhungarumlaut", "U"}, {"uhungarumlaut", "u"},
		{"Zacute", "Z"}, {"zacute", "z"},
		{"Zcaron", "Z"}, {"zcaron", "z"},
	}

	render := func(t *testing.T, glyphName string) []byte {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		return append([]byte(nil), surface.RGBA().Pix...)
	}

	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			unicodeText, ok := GlyphNameUnicodeSequence(test.glyph)
			if !ok || len(unicodeText) != 1 {
				t.Fatalf("Unicode mapping for %q = %v, %v; want one scalar", test.glyph, unicodeText, ok)
			}
			if rasterAccentMask(test.glyph) == ([7]byte{}) {
				t.Fatalf("rasterAccentMask(%q) is empty", test.glyph)
			}
			code, ok := rasterGlyphCode(test.glyph)
			if !ok || code != test.base[0] {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q", test.glyph, code, ok, test.base)
			}

			font, err := NewFont("Helvetica", Matrix{A: 1, D: 1})
			if err != nil { t.Fatal(err) }
			encoded := font.Encoding
			encoded['X'] = test.glyph
			base := font.Encoding
			base['X'] = test.base
			gotWidth, err := font.WithEncoding(encoded).StringWidth([]byte{'X'})
			if err != nil { t.Fatalf("StringWidth(%q): %v", test.glyph, err) }
			wantWidth, err := font.WithEncoding(base).StringWidth([]byte{'X'})
			if err != nil { t.Fatalf("StringWidth(base %q): %v", test.base, err) }
			if gotWidth != wantWidth {
				t.Fatalf("advance for %q = %+v; want base %q advance %+v", test.glyph, gotWidth, test.base, wantWidth)
			}

			got := render(t, test.glyph)
			wantBase := render(t, test.base)
			if bytes.Equal(got, wantBase) {
				t.Fatalf("rasterized %q is identical to unaccented base %q", test.glyph, test.base)
			}
		})
	}
}


func TestShowRasterizesLatinStrokeVariants(t *testing.T) {
	tests := []struct {
		glyph string
		base  string
	}{
		{"Eth", "D"}, {"eth", "d"},
		{"Thorn", "P"}, {"thorn", "p"},
		{"Oslash", "O"}, {"oslash", "o"},
		{"Lslash", "L"}, {"lslash", "l"},
	}
	render := func(t *testing.T, glyphName string) []byte {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		return append([]byte(nil), surface.RGBA().Pix...)
	}

	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			unicodeText, ok := GlyphNameUnicodeSequence(test.glyph)
			if !ok || len(unicodeText) != 1 {
				t.Fatalf("Unicode mapping for %q = %v, %v; want one scalar", test.glyph, unicodeText, ok)
			}
			if rasterAccentMask(test.glyph) == ([7]byte{}) {
				t.Fatalf("rasterAccentMask(%q) is empty", test.glyph)
			}
			code, ok := rasterGlyphCode(test.glyph)
			if !ok || code != test.base[0] {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q", test.glyph, code, ok, test.base)
			}
			got := render(t, test.glyph)
			base := render(t, test.base)
			if bytes.Equal(got, base) {
				t.Fatalf("rasterized %q is identical to base glyph %q", test.glyph, test.base)
			}
		})
	}
}


func TestShowRasterizesCore14Ligatures(t *testing.T) {
	render := func(t *testing.T, glyphName string) ([]byte, Point, string) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		operations := state.TextOperations()
		if len(operations) != 1 { t.Fatalf("text operation count = %d; want 1", len(operations)) }
		return append([]byte(nil), surface.RGBA().Pix...), position, operations[0].FontName
	}

	question, _, _ := render(t, "question")
	for glyphName, advance := range map[string]float64{"fi": 500, "fl": 500} {
		t.Run(glyphName, func(t *testing.T) {
			mask := rasterLigatureMask(glyphName)
			if mask == ([7]byte{}) { t.Fatalf("rasterLigatureMask(%q) is empty", glyphName) }
			got, position, fontName := render(t, glyphName)
			if bytes.Equal(got, question) {
				t.Fatalf("rasterized %q is identical to the question-mark fallback", glyphName)
			}
			if fontName != "Helvetica" { t.Fatalf("recorded font = %q; want Helvetica", fontName) }
			if math.Abs(position.X-(2+advance*0.02)) > 1e-9 || math.Abs(position.Y-26) > 1e-9 {
				t.Fatalf("text position after %q = %+v; want (%.2f,26)", glyphName, position, 2+advance*0.02)
			}
		})
	}
}


func TestShowRasterizesStandardEncodingLigatureSlots(t *testing.T) {
	render := func(t *testing.T, code byte) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		if err := state.SetFont(font); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{code}); err != nil { t.Fatalf("Show(StandardEncoding byte %d): %v", code, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	question, _ := render(t, '?')
	for _, test := range []struct{ code byte; name string }{{174, "fi"}, {175, "fl"}} {
		t.Run(test.name, func(t *testing.T) {
			got, position := render(t, test.code)
			if bytes.Equal(got, question) {
				t.Fatalf("StandardEncoding %q raster is identical to question-mark fallback", test.name)
			}
			if math.Abs(position.X-12) > 1e-9 || math.Abs(position.Y-26) > 1e-9 {
				t.Fatalf("text position after StandardEncoding %q = %+v; want (12,26)", test.name, position)
			}
		})
	}
}


func TestCore14StrokedGlyphRasterAliasesKeepAFMMetrics(t *testing.T) {
	for _, glyphName := range []string{"Oslash", "oslash", "Lslash", "lslash"} {
		if _, ok := latinAccentMetricCodes[glyphName]; ok {
			t.Errorf("%s incorrectly classified as an accent metric alias", glyphName)
		}
	}
	for fontName, glyphs := range core14ExtendedRomanMetricAdvances {
		for _, glyphName := range []string{"Oslash", "oslash", "Lslash", "lslash"} {
			want, ok := glyphs[glyphName]
			if !ok { t.Fatalf("missing %s AFM width for %s", glyphName, fontName) }
			t.Run(fontName+"/"+glyphName, func(t *testing.T) {
				font, err := NewFont(fontName, Matrix{A: 1, D: 1})
				if err != nil { t.Fatal(err) }
				var encoding [256]string
				encoding['X'] = glyphName
				got, err := font.WithEncoding(encoding).StringWidth([]byte{'X'})
				if err != nil { t.Fatalf("StringWidth(%q): %v", glyphName, err) }
				if got != (Point{X: float64(want)}) {
					t.Fatalf("AFM advance for %s/%s = %+v; want %d", fontName, glyphName, got, want)
				}
				rasterCode, ok := rasterGlyphCode(glyphName)
				baseCode := latinStrokeRasterCodes[glyphName]
				if !ok || rasterCode != baseCode {
					t.Fatalf("rasterGlyphCode(%q) = %q, %v; want base %q", glyphName, rasterCode, ok, baseCode)
				}
			})
		}
	}
}

 
// TestRectStrokeManyPaintsAllRectanglesAndValidatesAtomically verifies that
// multiple rectangle outlines share one stroke operation and invalid input
// does not replace an existing current path.
func TestRectStrokeManyPaintsAllRectanglesAndValidatesAtomically(t *testing.T) {
	surface, err := raster.NewSurface(18, 12)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetStrokeRGB(1, 0, 0); err != nil { t.Fatal(err) }
	if err := state.MoveTo(15, 9); err != nil { t.Fatal(err) }
	if err := state.LineTo(16, 9); err != nil { t.Fatal(err) }
	if err := state.RectStrokeMany([][4]float64{{1, 1, 4, 4}, {8, 1, 4, 4}}); err != nil { t.Fatal(err) }
	for _, point := range []struct{x, y int}{{1, 3}, {3, 1}, {5, 3}, {3, 5}, {8, 3}, {10, 1}, {12, 3}, {10, 5}} {
		got := surface.RGBA().RGBAAt(point.x, point.y)
		if got != (color.RGBA{R: 255, A: 255}) { t.Errorf("stroke pixel (%d,%d) = %+v; want opaque red", point.x, point.y, got) }
	}
	if got := surface.RGBA().RGBAAt(3, 3); got.A != 0 { t.Errorf("first rectangle interior = %+v; want transparent", got) }
	if got := surface.RGBA().RGBAAt(10, 3); got.A != 0 { t.Errorf("second rectangle interior = %+v; want transparent", got) }
	if len(state.Path()) != 0 { t.Fatal("RectStrokeMany did not consume the path") }

	if err := state.MoveTo(2, 8); err != nil { t.Fatal(err) }
	if err := state.LineTo(6, 8); err != nil { t.Fatal(err) }
	before := state.Path()
	if err := state.RectStrokeMany([][4]float64{{1, 1, 2, 2}, {math.NaN(), 0, 1, 1}}); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("invalid rectangle error = %v; want ErrInvalidNumber", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, before) { t.Fatalf("invalid RectStrokeMany changed current path: got %#v, want %#v", got, before) }

	// A finite CTM can still overflow when applied to finite rectangle
	// coordinates. This must not discard the existing path or append a
	// partial paint operation.
	if err := state.SetCTM(Matrix{A: 1e308, D: 1, TX: 0, TY: 0}); err != nil { t.Fatal(err) }
	operationsBefore := state.Operations()
	if err := state.RectStrokeMany([][4]float64{{2, 1, 1, 1}}); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("transformed overflow error = %v; want ErrInvalidNumber", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, before) { t.Fatalf("transformed overflow changed current path: got %#v, want %#v", got, before) }
	if got := state.Operations(); !reflect.DeepEqual(got, operationsBefore) { t.Fatalf("transformed overflow appended paint operations: got %d, want %d", len(got), len(operationsBefore)) }
	if err := state.RectStrokeMany(nil); err != nil { t.Fatalf("empty rectangle list: %v", err) }
	if len(state.Path()) != 0 { t.Fatal("empty RectStrokeMany did not replace current path") }
}


// TestRectFillManyPreservesPathWhenTransformedRectangleOverflows verifies
// that a late CTM overflow cannot replace the caller's path with a partial fill.
func TestRectFillManyPreservesPathWhenTransformedRectangleOverflows(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(2, 3); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(5, 3); err != nil {
		t.Fatal(err)
	}
	beforePath := state.Path()
	if err := state.SetCTM(Matrix{A: 1e308, D: 1, TX: 0, TY: 0}); err != nil {
		t.Fatal(err)
	}
	beforeOperations := state.Operations()

	// The first rectangle transforms to finite device coordinates; the
	// second overflows. Validation must finish before any path mutation.
	err = state.RectFillMany([][4]float64{
		{0, 1, 0.5, 1},
		{2, 1, 1, 1},
	})
	if !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("RectFillMany transformed overflow error = %v; want ErrInvalidNumber", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, beforePath) {
		t.Fatalf("transformed overflow changed current path: got %#v, want %#v", got, beforePath)
	}
	if got := state.Operations(); !reflect.DeepEqual(got, beforeOperations) {
		t.Fatalf("transformed overflow appended paint operations: got %d, want %d", len(got), len(beforeOperations))
	}
}


// TestRectStrokeManyWithMatrixSeparatesPathAndStrokeTransforms verifies that
// the optional rectstroke matrix is recorded for stroking while rectangle
// geometry remains defined by the original CTM and the caller path is intact.
func TestRectStrokeManyWithMatrixSeparatesPathAndStrokeTransforms(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 3, TY: 4}); err != nil { t.Fatal(err) }
	if err := state.MoveTo(20, 18); err != nil { t.Fatal(err) }
	if err := state.LineTo(24, 18); err != nil { t.Fatal(err) }
	callerPath := state.Path()
	originalCTM := state.CTM()
	optional := Matrix{A: 2, D: 2, TX: 5, TY: -2}
	if err := state.RectStrokeManyWithMatrix([][4]float64{{2, 3, 6, 5}}, optional); err != nil {
		t.Fatalf("RectStrokeManyWithMatrix: %v", err)
	}
	if got := state.Path(); !reflect.DeepEqual(got, callerPath) {
		t.Fatalf("rectstroke changed caller path: got %#v, want %#v", got, callerPath)
	}
	if got := state.CTM(); got != originalCTM {
		t.Fatalf("rectstroke changed caller CTM: got %+v, want %+v", got, originalCTM)
	}
	operations := state.Operations()
	if len(operations) != 1 { t.Fatalf("paint operation count = %d; want 1", len(operations)) }
	operation := operations[0]
	wantStrokeCTM := originalCTM.Multiply(optional)
	if operation.StrokeCTM != wantStrokeCTM {
		t.Fatalf("stroke CTM = %+v; want %+v", operation.StrokeCTM, wantStrokeCTM)
	}
	if len(operation.Path) != 1 || !reflect.DeepEqual(operation.Path[0].Points, []Point{{5, 7}, {11, 7}, {11, 12}, {5, 12}}) {
		t.Fatalf("rectangle path = %#v; want original-CTM geometry", operation.Path)
	}
}


// TestRectStrokeManyWithMatrixScalesRasterPen verifies that a uniform optional
// matrix scales the stroke width as well as the dash geometry.
func TestRectStrokeManyWithMatrixScalesRasterPen(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetLineWidth(4); err != nil { t.Fatal(err) }
	matrix := Matrix{A: 2, D: 2}
	if err := state.RectStrokeManyWithMatrix([][4]float64{{5, 5, 10, 8}}, matrix); err != nil {
		t.Fatalf("RectStrokeManyWithMatrix: %v", err)
	}
	operations := state.Operations()
	if len(operations) != 1 { t.Fatalf("paint operation count = %d; want 1", len(operations)) }
	if operations[0].LineWidth != 8 {
		t.Fatalf("recorded stroke width = %v; want 8 after uniform scale", operations[0].LineWidth)
	}
	if got := surface.RGBA().RGBAAt(10, 9); got.A == 0 {
		t.Fatalf("scaled stroke did not paint its outer edge pixel: %+v", got)
	}
	if got := state.lineWidth; got != 4 {
		t.Fatalf("rectstroke changed caller line width to %v; want 4", got)
	}
}


// TestRectStrokeManyWithMatrixHandlesLargeFiniteScale verifies that computing
// the geometric-mean pen scale does not overflow in the intermediate
// determinant when the resulting stroke width is still representable.
func TestRectStrokeManyWithMatrixHandlesLargeFiniteScale(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(1e-200); err != nil {
		t.Fatal(err)
	}
	matrix := Matrix{A: 1e200, D: 1e200}
	if err := state.RectStrokeManyWithMatrix([][4]float64{{2, 2, 8, 8}}, matrix); err != nil {
		t.Fatalf("RectStrokeManyWithMatrix with large finite scale: %v", err)
	}
	operations := state.Operations()
	if len(operations) != 1 {
		t.Fatalf("paint operation count = %d; want 1", len(operations))
	}
	if operations[0].LineWidth != 1 {
		t.Fatalf("recorded stroke width = %g; want 1", operations[0].LineWidth)
	}
	if state.lineWidth != 1e-200 {
		t.Fatalf("rectstroke changed caller line width to %g", state.lineWidth)
	}
}


// TestRectStrokeManyWithMatrixCombinesExtremeScaleWithWidth verifies that
// the final pen width is accepted when the intermediate matrix scale alone
// exceeds float64 but the product with the configured line width is finite.
func TestRectStrokeManyWithMatrixCombinesExtremeScaleWithWidth(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(1e-308); err != nil {
		t.Fatal(err)
	}
	matrix := Matrix{A: 1.7e308, B: 1.7e308, C: -1.7e308, D: 1.7e308}
	if err := state.RectStrokeManyWithMatrix([][4]float64{{2, 2, 8, 8}}, matrix); err != nil {
		t.Fatalf("RectStrokeManyWithMatrix with representable final width: %v", err)
	}
	operations := state.Operations()
	if len(operations) != 1 {
		t.Fatalf("paint operation count = %d; want 1", len(operations))
	}
	want := 1e-308 * 1.7e308 * math.Sqrt2
	if math.Abs(operations[0].LineWidth-want) > want*1e-14 {
		t.Fatalf("recorded stroke width = %.17g; want %.17g", operations[0].LineWidth, want)
	}
	if state.lineWidth != 1e-308 {
		t.Fatalf("rectstroke changed caller line width to %g", state.lineWidth)
	}
}

func TestImageOperationsReturnDetachedPixelSnapshots(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	want := []color.RGBA{{R: 0x80, G: 0x40, B: 0x20, A: 0xff}, {R: 0x10, G: 0x90, B: 0xe0, A: 0xff}}
	if err := state.DrawColorImage(2, 1, Identity(), []byte{0x80, 0x40, 0x20, 0x10, 0x90, 0xe0}); err != nil { t.Fatal(err) }
	first := state.ImageOperations()
	if len(first) != 1 || first[0].Pixels == nil { t.Fatalf("image snapshots = %#v; want one pixel-backed operation", first) }
	for x, expected := range want {
		if got := first[0].Pixels.RGBAAt(x, 0); got != expected { t.Errorf("snapshot pixel %d = %+v; want %+v", x, got, expected) }
	}
	first[0].Pixels.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	first[0].Matrix = Matrix{A: 99, D: 99}
	second := state.ImageOperations()
	if len(second) != 1 { t.Fatalf("second image snapshot count = %d; want 1", len(second)) }
	for x, expected := range want {
		if got := second[0].Pixels.RGBAAt(x, 0); got != expected { t.Errorf("stored pixel %d changed through returned snapshot: got %+v; want %+v", x, got, expected) }
	}
	if second[0].Matrix != Identity() { t.Fatalf("stored image matrix changed through returned snapshot: %+v", second[0].Matrix) }
}

func TestImageOperationsPreserveNonZeroBoundsAndPaddedStride(t *testing.T) {
	pixels := &image.RGBA{
		Pix: []byte{
			0x10, 0x20, 0x30, 0xff, 0x40, 0x50, 0x60, 0xff, 0xaa, 0xbb, 0xcc, 0xdd,
			0x70, 0x80, 0x90, 0xff, 0xa0, 0xb0, 0xc0, 0xff, 0xee, 0xff, 0x11, 0x22,
		},
		Stride: 12,
		Rect: image.Rect(3, 5, 5, 7),
	}
	state := &State{imageOperations: []ImageOperation{{Pixels: pixels, Matrix: Identity()}}}
	snapshots := state.ImageOperations()
	if len(snapshots) != 1 || snapshots[0].Pixels == nil { t.Fatalf("snapshots = %#v; want one pixel-backed operation", snapshots) }
	got := snapshots[0].Pixels
	if got.Bounds() != pixels.Bounds() { t.Fatalf("snapshot bounds = %v; want %v", got.Bounds(), pixels.Bounds()) }
	if got.Stride != pixels.Stride { t.Fatalf("snapshot stride = %d; want %d", got.Stride, pixels.Stride) }
	if !bytes.Equal(got.Pix, pixels.Pix) { t.Fatalf("snapshot backing bytes = %v; want %v", got.Pix, pixels.Pix) }
	for _, point := range []image.Point{{X: 3, Y: 5}, {X: 4, Y: 5}, {X: 3, Y: 6}, {X: 4, Y: 6}} {
		if gotPixel, wantPixel := got.RGBAAt(point.X, point.Y), pixels.RGBAAt(point.X, point.Y); gotPixel != wantPixel { t.Errorf("snapshot pixel at %v = %+v; want %+v", point, gotPixel, wantPixel) }
	}
	got.Pix[0] ^= 0xff
	if pixels.Pix[0] != 0x10 { t.Fatalf("mutating snapshot changed source backing buffer: %v", pixels.Pix) }
	if !bytes.Equal(state.ImageOperations()[0].Pixels.Pix, pixels.Pix) { t.Fatal("mutating snapshot changed the next snapshot's padded pixel buffer") }
}


func TestPaintOperationAccessorsDetachNestedClipSnapshots(t *testing.T) {
	clip := []ClipRegion{{
		Rule: ClipEvenOdd,
		Path: []Subpath{{
			Points: []Point{{X: 1, Y: 2}, {X: 7, Y: 2}},
			Segments: []PathSegment{{
				Command: PathSegmentCubic,
				Control1: Point{X: 3, Y: 4},
				Control2: Point{X: 5, Y: 6},
				End: Point{X: 7, Y: 2},
			}},
			Closed: true,
		}},
	}}
	state := &State{
		operations: []PaintOperation{{ClipPaths: cloneClipPaths(clip)}},
		textOperations: []TextOperation{{ClipPaths: cloneClipPaths(clip)}},
		imageOperations: []ImageOperation{{ClipPaths: cloneClipPaths(clip)}},
	}

	mutate := func(name string, paths []ClipRegion, snapshot func() []ClipRegion) {
		t.Helper()
		if len(paths) != 1 || len(paths[0].Path) != 1 {
			t.Fatalf("%s clip snapshot = %#v; want one region and one subpath", name, paths)
		}
		paths[0].Path[0].Points[0] = Point{X: 90, Y: 91}
		paths[0].Path[0].Segments[0].Control1 = Point{X: 92, Y: 93}
		paths[0].Path[0].Segments[0].End = Point{X: 94, Y: 95}
		paths[0].Rule = ClipNonZero

		again := snapshot()
		if len(again) != 1 || again[0].Rule != ClipEvenOdd {
			t.Fatalf("%s stored clip rule changed through returned snapshot: %#v", name, again)
		}
		subpath := again[0].Path[0]
		if got, want := subpath.Points[0], (Point{X: 1, Y: 2}); got != want {
			t.Errorf("%s stored clip point = %+v; want %+v", name, got, want)
		}
		if got, want := subpath.Segments[0].Control1, (Point{X: 3, Y: 4}); got != want {
			t.Errorf("%s stored clip control point = %+v; want %+v", name, got, want)
		}
		if got, want := subpath.Segments[0].End, (Point{X: 7, Y: 2}); got != want {
			t.Errorf("%s stored clip segment endpoint = %+v; want %+v", name, got, want)
		}
	}

	vector := state.Operations()
	mutate("vector", vector[0].ClipPaths, func() []ClipRegion { return state.Operations()[0].ClipPaths })
	text := state.TextOperations()
	mutate("text", text[0].ClipPaths, func() []ClipRegion { return state.TextOperations()[0].ClipPaths })
	images := state.ImageOperations()
	mutate("image", images[0].ClipPaths, func() []ClipRegion { return state.ImageOperations()[0].ClipPaths })
}

func TestResetPaintOperationsClearsSnapshotsAndPreservesGraphicsStateAndSequence(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 2, TY: 3}); err != nil {
		t.Fatal(err)
	}
	state.nextOperationSequence = 17
	state.operations = []PaintOperation{{Sequence: 14}}
	state.textOperations = []TextOperation{{Sequence: 15, Text: "stale"}}
	state.imageOperations = []ImageOperation{{Sequence: 16, Pixels: image.NewRGBA(image.Rect(0, 0, 1, 1))}}
	if err := state.MoveTo(2, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(4, 2); err != nil {
		t.Fatal(err)
	}
	pathBeforeReset := state.Path()

	state.ResetPaintOperations()

	if got := state.Operations(); len(got) != 0 {
		t.Fatalf("vector operations after reset = %d; want 0", len(got))
	}
	if got := state.TextOperations(); len(got) != 0 {
		t.Fatalf("text operations after reset = %d; want 0", len(got))
	}
	if got := state.ImageOperations(); len(got) != 0 {
		t.Fatalf("image operations after reset = %d; want 0", len(got))
	}
	if got, want := state.CTM(), (Matrix{A: 1, D: 1, TX: 2, TY: 3}); got != want {
		t.Fatalf("CTM after reset = %+v; want %+v", got, want)
	}
	if got := state.Path(); !reflect.DeepEqual(got, pathBeforeReset) {
		t.Fatalf("current path after reset = %#v; want preserved path %#v", got, pathBeforeReset)
	}

	if err := state.LineTo(8, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}
	operations := state.Operations()
	if len(operations) != 1 {
		t.Fatalf("vector operations after next paint = %d; want 1", len(operations))
	}
	if got := operations[0].Sequence; got != 17 {
		t.Fatalf("next operation sequence = %d; want 17 after reset", got)
	}
}



func TestRasterStrokeWidthFollowsNonUniformCTM(t *testing.T) {
	surface, err := raster.NewSurface(28, 24)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(Matrix{A:2, D:3}); err != nil { t.Fatal(err) }
	if err := state.SetLineWidth(2); err != nil { t.Fatal(err) }
	if err := state.SetLineCap(0); err != nil { t.Fatal(err) }
	if err := state.MoveTo(2, 4); err != nil { t.Fatal(err) }
	if err := state.LineTo(10, 4); err != nil { t.Fatal(err) }
	if err := state.Stroke(); err != nil { t.Fatal(err) }

	// The horizontal path is scaled by three in Y. A two-unit user-space
	// stroke therefore spans six device pixels, not two.
	if got := surface.RGBA().RGBAAt(10, 9).A; got == 0 {
		t.Fatal("affine stroke omitted a pixel inside its transformed width")
	}
	if got := surface.RGBA().RGBAAt(10, 8).A; got != 0 {
		t.Fatalf("affine stroke painted outside its transformed width: alpha=%d", got)
	}
}


func TestRasterAffineStrokeMatchesInverseMappedCoverage(t *testing.T) {
	tests := []struct {
		name   string
		matrix Matrix
	}{
		{name: "non-uniform scale", matrix: Matrix{A: 2, D: 3, TX: 4, TY: 3}},
		{name: "shear", matrix: Matrix{A: 1.5, B: 0.5, C: 0.75, D: 1.25, TX: 4, TY: 3}},
		{name: "reflected shear", matrix: Matrix{A: -1.5, B: 0.5, C: 0.75, D: 1.25, TX: 48.37, TY: 3.29}},
	}

	for _, test := range tests {
		for _, cap := range []int{0, 1, 2} {
			capNames := []string{"butt", "round", "square"}
			t.Run(test.name+"/"+capNames[cap], func(t *testing.T) {
				surface, err := raster.NewSurface(64, 64)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				if err := state.SetCTM(test.matrix); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineWidth(4); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineCap(cap); err != nil {
					t.Fatal(err)
				}
				if err := state.MoveTo(5, 8); err != nil {
					t.Fatal(err)
				}
				if err := state.LineTo(20, 14); err != nil {
					t.Fatal(err)
				}
				if err := state.Stroke(); err != nil {
					t.Fatal(err)
				}

				inverse, ok := test.matrix.Inverse()
				if !ok {
					t.Fatal("test matrix unexpectedly has no inverse")
				}
				start, end := Point{X: 5, Y: 8}, Point{X: 20, Y: 14}
				dx, dy := end.X-start.X, end.Y-start.Y
				lengthSquared := dx*dx + dy*dy
				radiusSquared := 4.0
				radius := math.Sqrt(radiusSquared)
				for y := 0; y < 64; y++ {
					for x := 0; x < 64; x++ {
						user := inverse.Transform(Point{X: float64(x) + 0.5, Y: float64(y) + 0.5})
						projection := ((user.X-start.X)*dx + (user.Y-start.Y)*dy) / lengthSquared
						want := false
						switch cap {
						case 0:
							// Inverting a device-space endpoint can place an exact
							// endpoint sample a few ULPs outside the segment. Treat
							// that round-trip noise as the mathematical boundary,
							// then clamp before evaluating the butt-stroke distance.
							const projectionTolerance = 1e-12
							if projection >= -projectionTolerance && projection <= 1+projectionTolerance {
								projection = math.Max(0, math.Min(1, projection))
								nearest := Point{X: start.X + projection*dx, Y: start.Y + projection*dy}
								offsetX, offsetY := user.X-nearest.X, user.Y-nearest.Y
								want = offsetX*offsetX+offsetY*offsetY <= radiusSquared
							}
						case 1:
							if projection < 0 || projection > 1 {
								endpoint := start
								if projection > 1 {
									endpoint = end
								}
								offsetX, offsetY := user.X-endpoint.X, user.Y-endpoint.Y
								want = offsetX*offsetX+offsetY*offsetY <= radiusSquared
							} else {
								nearest := Point{X: start.X + projection*dx, Y: start.Y + projection*dy}
								offsetX, offsetY := user.X-nearest.X, user.Y-nearest.Y
								want = offsetX*offsetX+offsetY*offsetY <= radiusSquared
							}
						case 2:
							extension := radius / math.Sqrt(lengthSquared)
							if projection >= -extension && projection <= 1+extension {
								normalDistance := ((user.X-start.X)*dy - (user.Y-start.Y)*dx) / math.Sqrt(lengthSquared)
								want = normalDistance*normalDistance <= radiusSquared
							}
						}
						got := surface.RGBA().RGBAAt(x, y).A != 0
						if got != want {
							normalDistance := ((user.X-start.X)*dy - (user.Y-start.Y)*dx) / math.Sqrt(lengthSquared)
							extension := radius / math.Sqrt(lengthSquared)
							t.Fatalf("cap %s pixel (%d,%d) coverage = %t; inverse-mapped stroke geometry wants %t (user=(%.17g,%.17g) projection=%.17g extension=%.17g normalDistance=%.17g radius=%.17g)", capNames[cap], x, y, got, want, user.X, user.Y, projection, extension, normalDistance, radius)
						}
					}
				}
			})
		}
	}
}

func TestRasterHairlineJoinsAreDeviceSpaceInvariant(t *testing.T) {
	for _, join := range []int{0, 1, 2} {
		affineSurface, err := raster.NewSurface(48, 56)
		if err != nil {
			t.Fatal(err)
		}
		affineState, err := NewState(affineSurface)
		if err != nil {
			t.Fatal(err)
		}
		if err := affineState.SetCTM(Matrix{A: 2, D: 3}); err != nil {
			t.Fatal(err)
		}
		if err := affineState.SetLineWidth(0); err != nil {
			t.Fatal(err)
		}
		if err := affineState.SetLineCap(0); err != nil {
			t.Fatal(err)
		}
		if err := affineState.SetLineJoin(join); err != nil {
			t.Fatal(err)
		}
		if err := affineState.MoveTo(4, 8); err != nil {
			t.Fatal(err)
		}
		if err := affineState.LineTo(10, 8); err != nil {
			t.Fatal(err)
		}
		if err := affineState.LineTo(10, 14); err != nil {
			t.Fatal(err)
		}
		if err := affineState.Stroke(); err != nil {
			t.Fatal(err)
		}

		deviceSurface, err := raster.NewSurface(48, 56)
		if err != nil {
			t.Fatal(err)
		}
		deviceState, err := NewState(deviceSurface)
		if err != nil {
			t.Fatal(err)
		}
		if err := deviceState.SetLineWidth(0); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.SetLineCap(0); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.SetLineJoin(join); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.MoveTo(8, 24); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.LineTo(20, 24); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.LineTo(20, 42); err != nil {
			t.Fatal(err)
		}
		if err := deviceState.Stroke(); err != nil {
			t.Fatal(err)
		}

		for y := 0; y < 56; y++ {
			for x := 0; x < 48; x++ {
				got := affineSurface.RGBA().RGBAAt(x, y)
				want := deviceSurface.RGBA().RGBAAt(x, y)
				if got != want {
					t.Fatalf("join style %d differs at device pixel (%d,%d): affine=%+v direct=%+v", join, x, y, got, want)
				}
			}
		}
	}
}

func TestRasterSingularCTMCollapsedSegmentCapsMatchDeviceSpace(t *testing.T) {
	// This rank-one transform discards the user-space Y axis. The first
	// source segment is nonzero but collapses to one device-space point.
	matrix := Matrix{A: 1, TX: 12, TY: 10}
	for _, capStyle := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "butt", 1: "round", 2: "square"}[capStyle], func(t *testing.T) {
			makeState := func() (*State, *raster.Surface) {
				surface, err := raster.NewSurface(36, 24)
				if err != nil { t.Fatal(err) }
				state, err := NewState(surface)
				if err != nil { t.Fatal(err) }
				if err := state.SetLineWidth(3); err != nil { t.Fatal(err) }
				if err := state.SetLineCap(capStyle); err != nil { t.Fatal(err) }
				return state, surface
			}

			affineState, affineSurface := makeState()
			if err := affineState.SetCTM(matrix); err != nil { t.Fatal(err) }
			if err := affineState.MoveTo(4, 2); err != nil { t.Fatal(err) }
			if err := affineState.LineTo(4, 8); err != nil { t.Fatal(err) }
			if err := affineState.LineTo(12, 8); err != nil { t.Fatal(err) }
			if err := affineState.Stroke(); err != nil { t.Fatal(err) }

			deviceState, deviceSurface := makeState()
			if err := deviceState.MoveTo(16, 10); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(16, 10); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(24, 10); err != nil { t.Fatal(err) }
			if err := deviceState.Stroke(); err != nil { t.Fatal(err) }

			for y := 0; y < 24; y++ {
				for x := 0; x < 36; x++ {
					got, want := affineSurface.RGBA().RGBAAt(x, y), deviceSurface.RGBA().RGBAAt(x, y)
					if got != want {
						t.Fatalf("singular-CTM collapsed segment with cap %d differs from device-space reference at (%d,%d): affine=%+v direct=%+v", capStyle, x, y, got, want)
					}
				}
			}
		})
	}
}

func TestRasterSingularCTMCollinearJoinsRespectDeviceSpaceClip(t *testing.T) {
	matrix := Matrix{A: 1, C: 2, TX: 10, TY: 12}
	for _, joinStyle := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "miter", 1: "round", 2: "bevel"}[joinStyle], func(t *testing.T) {
			makeState := func() (*State, *raster.Surface) {
				surface, err := raster.NewSurface(40, 24)
				if err != nil { t.Fatal(err) }
				state, err := NewState(surface)
				if err != nil { t.Fatal(err) }
				// Establish a device-space clip before installing the singular CTM.
				if err := state.MoveTo(15, 8); err != nil { t.Fatal(err) }
				if err := state.LineTo(20, 8); err != nil { t.Fatal(err) }
				if err := state.LineTo(20, 16); err != nil { t.Fatal(err) }
				if err := state.LineTo(15, 16); err != nil { t.Fatal(err) }
				if err := state.ClosePath(); err != nil { t.Fatal(err) }
				if err := state.Clip(); err != nil { t.Fatal(err) }
				return state, surface
			}

			affineState, affineSurface := makeState()
			if err := affineState.SetCTM(matrix); err != nil { t.Fatal(err) }
			if err := affineState.SetLineWidth(3); err != nil { t.Fatal(err) }
			if err := affineState.SetLineCap(0); err != nil { t.Fatal(err) }
			if err := affineState.SetLineJoin(joinStyle); err != nil { t.Fatal(err) }
			for _, point := range []Point{{X: 1, Y: 1}, {X: 3, Y: 2}, {X: 5, Y: 3}} {
				var err error
				if len(affineState.path) == 0 || len(affineState.path[len(affineState.path)-1].Points) == 0 {
					err = affineState.MoveTo(point.X, point.Y)
				} else {
					err = affineState.LineTo(point.X, point.Y)
				}
				if err != nil { t.Fatal(err) }
			}
			if err := affineState.Stroke(); err != nil { t.Fatal(err) }

			deviceState, deviceSurface := makeState()
			if err := deviceState.SetLineWidth(3); err != nil { t.Fatal(err) }
			if err := deviceState.SetLineCap(0); err != nil { t.Fatal(err) }
			if err := deviceState.SetLineJoin(joinStyle); err != nil { t.Fatal(err) }
			if err := deviceState.MoveTo(13, 12); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(17, 12); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(21, 12); err != nil { t.Fatal(err) }
			if err := deviceState.Stroke(); err != nil { t.Fatal(err) }

			for y := 0; y < 24; y++ {
				for x := 0; x < 40; x++ {
					got, want := affineSurface.RGBA().RGBAAt(x, y), deviceSurface.RGBA().RGBAAt(x, y)
					if got != want {
						t.Fatalf("singular-CTM join %d differs from clipped device-space stroke at (%d,%d): affine=%+v direct=%+v", joinStyle, x, y, got, want)
					}
					if (x < 15 || x >= 20 || y < 8 || y >= 16) && got.A != 0 {
						t.Fatalf("singular-CTM stroke escaped device-space clip at (%d,%d)", x, y)
					}
				}
			}
		})
	}
}

func TestRasterSingularCTMPositiveWidthCapsUseDeviceSpaceFallback(t *testing.T) {
	matrix := Matrix{A: 1, C: 2, TX: 10, TY: 12}
	for _, capStyle := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "butt", 1: "round", 2: "square"}[capStyle], func(t *testing.T) {
			affineSurface, err := raster.NewSurface(40, 24)
			if err != nil { t.Fatal(err) }
			affineState, err := NewState(affineSurface)
			if err != nil { t.Fatal(err) }
			if err := affineState.SetCTM(matrix); err != nil { t.Fatal(err) }
			if err := affineState.SetLineWidth(3); err != nil { t.Fatal(err) }
			if err := affineState.SetLineCap(capStyle); err != nil { t.Fatal(err) }
			if err := affineState.MoveTo(1, 1); err != nil { t.Fatal(err) }
			if err := affineState.LineTo(7, 4); err != nil { t.Fatal(err) }
			if err := affineState.Stroke(); err != nil { t.Fatal(err) }

			deviceSurface, err := raster.NewSurface(40, 24)
			if err != nil { t.Fatal(err) }
			deviceState, err := NewState(deviceSurface)
			if err != nil { t.Fatal(err) }
			if err := deviceState.SetLineWidth(3); err != nil { t.Fatal(err) }
			if err := deviceState.SetLineCap(capStyle); err != nil { t.Fatal(err) }
			if err := deviceState.MoveTo(13, 12); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(25, 12); err != nil { t.Fatal(err) }
			if err := deviceState.Stroke(); err != nil { t.Fatal(err) }

			for y := 0; y < 24; y++ {
				for x := 0; x < 40; x++ {
					got, want := affineSurface.RGBA().RGBAAt(x, y), deviceSurface.RGBA().RGBAAt(x, y)
					if got != want {
						t.Fatalf("singular-CTM stroke cap %d differs from device-space fallback at (%d,%d): affine=%+v direct=%+v", capStyle, x, y, got, want)
					}
				}
			}
		})
	}
}

func TestRasterHairlineSingularCTMFallsBackToDeviceSpace(t *testing.T) {
	matrix := Matrix{A: 1, C: 2, TX: 10, TY: 12}
	for _, capStyle := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "butt", 1: "round", 2: "square"}[capStyle], func(t *testing.T) {
			affineSurface, err := raster.NewSurface(40, 24)
			if err != nil { t.Fatal(err) }
			affineState, err := NewState(affineSurface)
			if err != nil { t.Fatal(err) }
			if err := affineState.SetCTM(matrix); err != nil { t.Fatal(err) }
			if err := affineState.SetLineWidth(0); err != nil { t.Fatal(err) }
			if err := affineState.SetLineCap(capStyle); err != nil { t.Fatal(err) }
			if err := affineState.MoveTo(1, 1); err != nil { t.Fatal(err) }
			if err := affineState.LineTo(7, 4); err != nil { t.Fatal(err) }
			if err := affineState.Stroke(); err != nil { t.Fatal(err) }

			deviceSurface, err := raster.NewSurface(40, 24)
			if err != nil { t.Fatal(err) }
			deviceState, err := NewState(deviceSurface)
			if err != nil { t.Fatal(err) }
			if err := deviceState.SetLineWidth(0); err != nil { t.Fatal(err) }
			if err := deviceState.SetLineCap(capStyle); err != nil { t.Fatal(err) }
			if err := deviceState.MoveTo(13, 12); err != nil { t.Fatal(err) }
			if err := deviceState.LineTo(25, 12); err != nil { t.Fatal(err) }
			if err := deviceState.Stroke(); err != nil { t.Fatal(err) }

			for y := 0; y < 24; y++ {
				for x := 0; x < 40; x++ {
					got, want := affineSurface.RGBA().RGBAAt(x, y), deviceSurface.RGBA().RGBAAt(x, y)
					if got != want {
						t.Fatalf("singular-CTM hairline cap %d differs from its device-space image at (%d,%d): affine=%+v direct=%+v", capStyle, x, y, got, want)
					}
				}
			}
		})
	}
}

func TestRasterHairlineMiterJoinSurvivesNonUniformCTM(t *testing.T) {
	surface, err := raster.NewSurface(32, 48)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 2, D: 3}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(0); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineCap(0); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineJoin(0); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(4, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(10, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(10, 14); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatal(err)
	}
	// The transformed vertex is (20,24). A device-space half-pixel
	// miter reaches the pixel centered at (20.5,23.5); this would be
	// omitted if a zero user-space width were sent through affine joins.
	if got := surface.RGBA().RGBAAt(20, 23).A; got == 0 {
		t.Fatal("zero-width miter hairline omitted its device-space join pixel")
	}
}

func TestRasterAffineMiterLimitBevelsTransformedJoin(t *testing.T) {
	cases := []struct {
		name   string
		matrix Matrix
		sample image.Point
	}{
		{
			name:   "non_uniform_shear",
			matrix: Matrix{A: 2, B: 0.5, C: 0.75, D: 1.5, TX: 8, TY: 5},
			sample: image.Pt(67, 48),
		},
		{
			name:   "reflected_shear",
			matrix: Matrix{A: -2, B: 0.5, C: 0.75, D: 1.5, TX: 60, TY: 5},
			sample: image.Pt(33, 48),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(miterLimit float64) *image.RGBA {
				surface, err := raster.NewSurface(96, 80)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				if err := state.SetCTM(tc.matrix); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineWidth(4); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineCap(0); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineJoin(0); err != nil {
					t.Fatal(err)
				}
				if err := state.SetMiterLimit(miterLimit); err != nil {
					t.Fatal(err)
				}
				if err := state.MoveTo(8, 20); err != nil {
					t.Fatal(err)
				}
				if err := state.LineTo(20, 20); err != nil {
					t.Fatal(err)
				}
				if err := state.LineTo(20, 8); err != nil {
					t.Fatal(err)
				}
				if err := state.Stroke(); err != nil {
					t.Fatal(err)
				}
				return surface.RGBA()
			}

			// A 90-degree join has a sqrt(2) miter ratio. The selected
			// pixel maps into the miter wedge but outside the bevel fallback.
			beveled := render(1.2)
			if got := beveled.RGBAAt(tc.sample.X, tc.sample.Y).A; got != 0 {
				t.Fatalf("miter-limit bevel fallback painted outer miter pixel (%d,%d): alpha=%d", tc.sample.X, tc.sample.Y, got)
			}
			mitered := render(2)
			if got := mitered.RGBAAt(tc.sample.X, tc.sample.Y).A; got == 0 {
				t.Fatalf("permitted miter omitted outer miter pixel (%d,%d)", tc.sample.X, tc.sample.Y)
			}

			// Compute the ratio from the same device-to-user round trip used
			// by drawJoinAffine. A theoretical sqrt(2) is not necessarily the
			// exact floating-point ratio after a sheared/reflected CTM.
			inverse, ok := tc.matrix.Inverse()
			if !ok {
				t.Fatal("test matrix unexpectedly has no inverse")
			}
			a := inverse.Transform(tc.matrix.Transform(Point{X: 8, Y: 20}))
			vertex := inverse.Transform(tc.matrix.Transform(Point{X: 20, Y: 20}))
			b := inverse.Transform(tc.matrix.Transform(Point{X: 20, Y: 8}))
			_, _, actualRatio, ratioOK := affineMiterVector(a, vertex, b)
			if !ratioOK || actualRatio <= 1 {
				t.Fatalf("invalid transformed miter ratio: %.17g (valid=%t)", actualRatio, ratioOK)
			}

			// The immediately smaller representable limit must bevel, while
			// the exact computed ratio and its successor must permit the miter.
			belowLimit := render(math.Nextafter(actualRatio, 0))
			if got := belowLimit.RGBAAt(tc.sample.X, tc.sample.Y).A; got != 0 {
				t.Fatalf("miter below exact transformed limit painted outer miter pixel (%d,%d): alpha=%d ratio=%.17g", tc.sample.X, tc.sample.Y, got, actualRatio)
			}
			exactLimit := render(actualRatio)
			if got := exactLimit.RGBAAt(tc.sample.X, tc.sample.Y).A; got == 0 {
				t.Fatalf("miter at exact transformed limit omitted outer miter pixel (%d,%d): ratio=%.17g", tc.sample.X, tc.sample.Y, actualRatio)
			}
			aboveLimit := render(math.Nextafter(actualRatio, math.Inf(1)))
			if got := aboveLimit.RGBAAt(tc.sample.X, tc.sample.Y).A; got == 0 {
				t.Fatalf("miter above exact transformed limit omitted outer miter pixel (%d,%d): ratio=%.17g", tc.sample.X, tc.sample.Y, actualRatio)
			}
		})
	}
}

func TestRasterAffineClosedPathMiterJoinsAtSubpathSeam(t *testing.T) {
	cases := []struct {
		name   string
		matrix Matrix
		sample image.Point
	}{
		{
			name:   "non_uniform_shear",
			matrix: Matrix{A: 2, B: 0.5, C: 0.25, D: 2, TX: 20, TY: 5},
			sample: image.Pt(33, 50),
		},
		{
			name:   "reflected_shear",
			matrix: Matrix{A: -2, B: 0.5, C: 0.25, D: 2, TX: 60, TY: 5},
			sample: image.Pt(57, 50),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(closePath bool) *image.RGBA {
				surface, err := raster.NewSurface(72, 64)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				if err := state.SetCTM(tc.matrix); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineWidth(4); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineCap(0); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineJoin(0); err != nil {
					t.Fatal(err)
				}
				if err := state.MoveTo(8, 20); err != nil {
					t.Fatal(err)
				}
				if err := state.LineTo(20, 20); err != nil {
					t.Fatal(err)
				}
				if err := state.LineTo(20, 8); err != nil {
					t.Fatal(err)
				}
				if closePath {
					if err := state.ClosePath(); err != nil {
						t.Fatal(err)
					}
				} else if err := state.LineTo(8, 20); err != nil {
					t.Fatal(err)
				}
				if err := state.Stroke(); err != nil {
					t.Fatal(err)
				}
				return surface.RGBA()
			}

			// This pixel lies in the miter wedge at the first vertex. The
			// explicit open path has the same three segments but no join at
			// that endpoint; only ClosePath should create the seam join.
			open := render(false)
			if got := open.RGBAAt(tc.sample.X, tc.sample.Y).A; got != 0 {
				t.Fatalf("open path unexpectedly painted seam-miter pixel (%d,%d): alpha=%d", tc.sample.X, tc.sample.Y, got)
			}
			closed := render(true)
			if got := closed.RGBAAt(tc.sample.X, tc.sample.Y).A; got == 0 {
				t.Fatalf("closed path omitted affine seam-miter pixel (%d,%d)", tc.sample.X, tc.sample.Y)
			}
		})
	}
}

func TestDashPathAffineCornerEndpointTopology(t *testing.T) {
	path := Subpath{Points: []Point{{X: 2, Y: 8}, {X: 10, Y: 8}, {X: 10, Y: 2}}}
	transforms := []struct {
		name string
		ctm  Matrix
	}{
		{name: "non_uniform_shear", ctm: Matrix{A: 1, B: 0.25, C: 0.5, D: 1, TX: 1}},
		{name: "reflected_shear", ctm: Matrix{A: -1, B: 0.25, C: 0.5, D: 1, TX: 24}},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			devicePath, ok := TransformSubpaths([]Subpath{path}, transform.ctm)
			if !ok {
				t.Fatal("failed to transform source path into device space")
			}
			beforeCorner := DashPath(devicePath, []float64{7.5, 4}, 0, transform.ctm)
			acrossCorner := DashPath(devicePath, []float64{8.5, 4}, 0, transform.ctm)
			if len(beforeCorner) == 0 || len(acrossCorner) == 0 {
				t.Fatalf("dash splitting returned no visible runs: before=%+v across=%+v", beforeCorner, acrossCorner)
			}
			before := beforeCorner[0].Points
			across := acrossCorner[0].Points
			if len(before) != 2 {
				t.Fatalf("dash ending before corner has %d points; want a single capped segment: %+v", len(before), before)
			}
			if len(across) != 3 {
				t.Fatalf("dash continuing through corner has %d points; want both corner segments in one joined run: %+v", len(across), across)
			}
			wantBefore := transform.ctm.Transform(Point{X: 9.5, Y: 8})
			wantAcross := []Point{
				transform.ctm.Transform(Point{X: 10, Y: 8}),
				transform.ctm.Transform(Point{X: 10, Y: 7.5}),
			}
			assertPoint := func(label string, got, want Point) {
				t.Helper()
				if math.Abs(got.X-want.X) > 1e-9 || math.Abs(got.Y-want.Y) > 1e-9 {
					t.Errorf("%s = %+v; want %+v", label, got, want)
				}
			}
			assertPoint("pre-corner dash endpoint", before[len(before)-1], wantBefore)
			assertPoint("continuous dash corner", across[1], wantAcross[0])
			assertPoint("post-corner dash endpoint", across[2], wantAcross[1])
		})
	}
}

func TestDashPathExactPatternBoundaryAtAffineCorner(t *testing.T) {
	path := Subpath{Points: []Point{{X: 2, Y: 8}, {X: 10, Y: 8}, {X: 10, Y: 2}}}
	transforms := []struct {
		name string
		ctm  Matrix
	}{
		{name: "sheared", ctm: Matrix{A: 1, B: 0.25, C: 0.5, D: 1, TX: 1}},
		{name: "reflected", ctm: Matrix{A: -1, B: 0.25, C: 0.5, D: 1, TX: 24}},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			devicePath, ok := TransformSubpaths([]Subpath{path}, transform.ctm)
			if !ok {
				t.Fatal("failed to transform source path into device space")
			}
			runs := DashPath(devicePath, []float64{8, 4}, 0, transform.ctm)
			if len(runs) != 2 {
				t.Fatalf("exact corner boundary produced %d runs; want the pre-corner on-run and the post-gap on-run: %+v", len(runs), runs)
			}
			if len(runs[0].Points) != 2 {
				t.Fatalf("first exact-boundary run has %d points; want one segment ending at the corner: %+v", len(runs[0].Points), runs[0])
			}
			if len(runs[1].Points) != 2 {
				t.Fatalf("second exact-boundary run has %d points; want one segment after the off interval: %+v", len(runs[1].Points), runs[1])
			}
			assertPoint := func(label string, got, want Point) {
				t.Helper()
				if math.Abs(got.X-want.X) > 1e-9 || math.Abs(got.Y-want.Y) > 1e-9 {
					t.Errorf("%s = %+v; want %+v", label, got, want)
				}
			}
			assertPoint("first run endpoint", runs[0].Points[1], transform.ctm.Transform(Point{X: 10, Y: 8}))
			assertPoint("second run start after exact 4-unit gap", runs[1].Points[0], transform.ctm.Transform(Point{X: 10, Y: 4}))
			assertPoint("second run endpoint", runs[1].Points[1], transform.ctm.Transform(Point{X: 10, Y: 2}))
		})
	}
}

func TestDashPathAffineClosedSeamOnAndOffTopology(t *testing.T) {
	source := Subpath{
		Points: []Point{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}},
		Closed: true,
	}
	transforms := []struct {
		name string
		ctm  Matrix
	}{
		{name: "non_uniform_shear", ctm: Matrix{A: 1.5, B: 0.25, C: 0.4, D: 1.1, TX: 7, TY: 3}},
		{name: "reflected_shear", ctm: Matrix{A: -1.2, B: 0.3, C: 0.5, D: 0.9, TX: 28, TY: 4}},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			device, ok := TransformSubpaths([]Subpath{source}, transform.ctm)
			if !ok {
				t.Fatal("failed to transform closed contour into device space")
			}
			seam := transform.ctm.Transform(source.Points[0])
			onAtSeam := DashPath(device, []float64{6, 4}, 2, transform.ctm)
			if len(onAtSeam) != 4 {
				t.Fatalf("seam-crossing pattern produced %d runs; want 4 after joining first and last fragments: %+v", len(onAtSeam), onAtSeam)
			}
			joined := onAtSeam[0].Points
			if len(joined) != 3 {
				t.Fatalf("merged seam run has %d points; want final fragment, seam vertex, and initial fragment: %+v", len(joined), joined)
			}
			if joined[1] != seam {
				t.Fatalf("merged seam vertex = %+v; want exactly one seam point %+v", joined[1], seam)
			}
			wantStart := transform.ctm.Transform(Point{X: 0, Y: 2})
			wantEnd := transform.ctm.Transform(Point{X: 4, Y: 0})
			if math.Abs(joined[0].X-wantStart.X) > 1e-9 ||
				math.Abs(joined[0].Y-wantStart.Y) > 1e-9 ||
				math.Abs(joined[2].X-wantEnd.X) > 1e-9 ||
				math.Abs(joined[2].Y-wantEnd.Y) > 1e-9 {
				t.Fatalf("merged seam run endpoints = %+v..%+v; want transformed (0,2)..(4,0) = %+v..%+v", joined[0], joined[2], wantStart, wantEnd)
			}
			if onAtSeam[0].Closed {
				t.Fatal("partial dash crossing the seam was incorrectly marked as a closed contour")
			}

			offAtSeam := DashPath(device, []float64{6, 4}, 7, transform.ctm)
			if len(offAtSeam) != 4 {
				t.Fatalf("gap-at-seam pattern produced %d runs; want 4 separate runs: %+v", len(offAtSeam), offAtSeam)
			}
			last := offAtSeam[len(offAtSeam)-1].Points
			first := offAtSeam[0].Points
			if len(first) == 0 || len(last) == 0 {
				t.Fatalf("gap-at-seam emitted an empty run: first=%+v last=%+v", first, last)
			}
			if first[0] == seam || last[len(last)-1] == seam {
				t.Fatalf("runs were incorrectly merged across an off interval at the seam: first=%+v last=%+v", first, last)
			}
		})
	}
}

func TestRasterAffineDashedClosedSeamPreservesJoinGeometry(t *testing.T) {
	path := Subpath{
		Points: []Point{{X: 10, Y: 10}, {X: 21, Y: 10}, {X: 21, Y: 20}, {X: 10, Y: 20}},
		Closed: true,
	}
	dash := []float64{2, 2}
	ctm := Matrix{A: 1.5, B: 0.4, C: 0.3, D: 1.2, TX: 20, TY: 10}
	// DashPath consumes device-space geometry, as does State's stroke path.
	// Transform the source contour before measuring its user-space dash metric.
	devicePath, ok := TransformSubpaths([]Subpath{path}, ctm)
	if !ok {
		t.Fatal("failed to transform closed contour into device space")
	}
	runs := DashPath(devicePath, dash, 0, ctm)
	if len(runs) != 10 {
		t.Fatalf("affine closed contour produced %d dash runs after seam merge; want 10: %+v", len(runs), runs)
	}
	seam := runs[0]
	wantSeam := []Point{
		ctm.Transform(Point{X: 10, Y: 12}),
		ctm.Transform(Point{X: 10, Y: 10}),
		ctm.Transform(Point{X: 12, Y: 10}),
	}
	if len(seam.Points) < len(wantSeam) {
		t.Fatalf("affine closed dash run has %d points; want at least %d: %+v", len(seam.Points), len(wantSeam), seam.Points)
	}
	for i, want := range wantSeam {
		got := seam.Points[i]
		if math.Abs(got.X-want.X) > 1e-9 || math.Abs(got.Y-want.Y) > 1e-9 {
			t.Fatalf("affine closed dash seam point %d = %+v; want %+v", i, got, want)
		}
	}

	transforms := []struct {
		name string
		ctm  Matrix
	}{
		{name: "non_uniform_shear", ctm: Matrix{A: 1.5, B: 0.4, C: 0.3, D: 1.2, TX: 20, TY: 10}},
		{name: "reflected_shear", ctm: Matrix{A: -1.5, B: 0.4, C: 0.3, D: 1.2, TX: 70, TY: 10}},
	}
	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			images := make([][]byte, 3)
			for join := 0; join < 3; join++ {
				surface, err := raster.NewSurface(96, 80)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				if err := state.SetCTM(transform.ctm); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineWidth(4); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineCap(0); err != nil {
					t.Fatal(err)
				}
				if err := state.SetLineJoin(join); err != nil {
					t.Fatal(err)
				}
				if err := state.SetDash(dash, 0); err != nil {
					t.Fatal(err)
				}
				if err := state.MoveTo(path.Points[0].X, path.Points[0].Y); err != nil {
					t.Fatal(err)
				}
				for _, point := range path.Points[1:] {
					if err := state.LineTo(point.X, point.Y); err != nil {
						t.Fatal(err)
					}
				}
				if err := state.ClosePath(); err != nil {
					t.Fatal(err)
				}
				if err := state.Stroke(); err != nil {
					t.Fatal(err)
				}
				images[join] = append([]byte(nil), surface.RGBA().Pix...)
			}
			for first := 0; first < len(images); first++ {
				for second := first + 1; second < len(images); second++ {
					if bytes.Equal(images[first], images[second]) {
						t.Fatalf("affine closed dash seam raster is identical for join styles %d and %d", first, second)
					}
				}
			}
		})
	}
}

func TestRasterStrokeJoinsFollowNonUniformCTM(t *testing.T) {
	for _, join := range []int{0, 1, 2} {
			surface, err := raster.NewSurface(32, 40)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetCTM(Matrix{A:2, D:3}); err != nil { t.Fatal(err) }
			if err := state.SetLineWidth(2); err != nil { t.Fatal(err) }
			if err := state.SetLineCap(0); err != nil { t.Fatal(err) }
			if err := state.SetLineJoin(join); err != nil { t.Fatal(err) }
			if err := state.MoveTo(4, 8); err != nil { t.Fatal(err) }
			if err := state.LineTo(10, 8); err != nil { t.Fatal(err) }
			if err := state.LineTo(10, 14); err != nil { t.Fatal(err) }
			if err := state.Stroke(); err != nil { t.Fatal(err) }
			// Each join style has a different outer footprint: miter extends
			// toward the miter intersection, while round and bevel cover the
			// corner near the vertex. Sample inside each transformed shape.
			sample := image.Point{X: 20, Y: 22}
			if join == 0 {
				sample = image.Point{X: 21, Y: 24}
			} else if join == 2 {
				sample = image.Point{X: 20, Y: 23}
			}
			if got := surface.RGBA().RGBAAt(sample.X, sample.Y).A; got == 0 {
				t.Fatalf("join style %d omitted transformed outer join pixel at %v", join, sample)
			}
	}
}


func TestRasterAffineStrokeJoinsRespectDeviceSpaceClip(t *testing.T) {
	matrix := Matrix{A: 2, B: 0.5, C: 0.75, D: 1.5, TX: 8, TY: 5}
	for _, join := range []struct {
		name  string
		style int
	}{
		{name: "miter", style: 0},
		{name: "round", style: 1},
		{name: "bevel", style: 2},
	} {
		t.Run(join.name, func(t *testing.T) {
			surface, err := raster.NewSurface(96, 80)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}

			// Establish the clip in device coordinates before applying the
			// affine user-space transform. The transformed miter extends past
			// the clip's right edge, while both stroke segments remain visible.
			if err := state.MoveTo(0, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(64, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(64, 80); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(0, 80); err != nil {
				t.Fatal(err)
			}
			if err := state.ClosePath(); err != nil {
				t.Fatal(err)
			}
			if err := state.Clip(); err != nil {
				t.Fatal(err)
			}
			if err := state.SetCTM(matrix); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineWidth(4); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineCap(0); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineJoin(join.style); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(8, 20); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(20, 20); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(20, 8); err != nil {
				t.Fatal(err)
			}
			if err := state.Stroke(); err != nil {
				t.Fatal(err)
			}

			paintedInside := 0
			for y := 0; y < surface.RGBA().Bounds().Dy(); y++ {
				for x := 0; x < surface.RGBA().Bounds().Dx(); x++ {
					if surface.RGBA().RGBAAt(x, y).A == 0 {
						continue
					}
					if x >= 64 {
						t.Fatalf("%s join escaped device-space clip at (%d,%d)", join.name, x, y)
					}
					paintedInside++
				}
			}
			if paintedInside == 0 {
				t.Fatalf("%s join produced no visible clipped stroke", join.name)
			}
		})
	}
}


// TestRasterAffineRoundJoinMatchesInverseMappedCoverage checks the complete
// pixel footprint of affine round joins against an independent user-space
// geometry oracle, including both butt-capped segments meeting at the join.
func TestWithinSquaredRadiusUsesULPBoundaryTolerance(t *testing.T) {
	const radius = 2.0
	radiusSquared := radius * radius

	within := radiusSquared
	for i := 0; i < 16; i++ {
		within = math.Nextafter(within, math.Inf(1))
	}
	if distance := math.Sqrt(within); !withinSquaredRadius(distance, 0, radius) {
		t.Fatalf("expected a boundary perturbation of 16 ULPs to remain covered")
	}

	outside := radiusSquared
	for i := 0; i < 64; i++ {
		outside = math.Nextafter(outside, math.Inf(1))
	}
	if distance := math.Sqrt(outside); withinSquaredRadius(distance, 0, radius) {
		t.Fatalf("expected a boundary perturbation of 64 ULPs to remain outside")
	}

	if withinSquaredRadius(1, 0, 0) {
		t.Fatal("zero-radius geometry must not acquire visible area")
	}
}

func TestRasterAffineRoundJoinMatchesInverseMappedCoverage(t *testing.T) {
	transforms := []struct {
		name   string
		matrix Matrix
	}{
		{name: "non-uniform scale", matrix: Matrix{A: 2, D: 3, TX: 4, TY: 3}},
		{name: "shear", matrix: Matrix{A: 1.5, B: 0.5, C: 0.75, D: 1.25, TX: 4, TY: 3}},
		{name: "reflected shear", matrix: Matrix{A: -1.5, B: 0.5, C: 0.75, D: 1.25, TX: 48, TY: 3}},
	}
	points := []Point{{X: 8, Y: 12}, {X: 24, Y: 12}, {X: 24, Y: 28}}
	const halfWidth = 2.0

	for _, transform := range transforms {
		t.Run(transform.name, func(t *testing.T) {
			surface, err := raster.NewSurface(80, 80)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			if err := state.SetCTM(transform.matrix); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineWidth(2 * halfWidth); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineCap(0); err != nil {
				t.Fatal(err)
			}
			if err := state.SetLineJoin(1); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(points[0].X, points[0].Y); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(points[1].X, points[1].Y); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(points[2].X, points[2].Y); err != nil {
				t.Fatal(err)
			}
			if err := state.Stroke(); err != nil {
				t.Fatal(err)
			}

			inverse, ok := transform.matrix.Inverse()
			if !ok {
				t.Fatal("test matrix unexpectedly has no inverse")
			}
			// Keep the oracle independent from the renderer's coverage helper:
			// allow only 32 representable squared-distance steps at the circle
			// boundary, rather than a fixed absolute epsilon.
			withinOracleRadius := func(dx, dy float64) bool {
				distanceSquared := dx*dx + dy*dy
				limit := halfWidth * halfWidth
				for step := 0; step < 32 && distanceSquared > limit; step++ {
					limit = math.Nextafter(limit, math.Inf(1))
				}
				return distanceSquared <= limit
			}
			for y := 0; y < 80; y++ {
				for x := 0; x < 80; x++ {
					user := inverse.Transform(Point{X: float64(x) + 0.5, Y: float64(y) + 0.5})
					want := false
					for i := 0; i < len(points)-1; i++ {
						a, b := points[i], points[i+1]
						dx, dy := b.X-a.X, b.Y-a.Y
						lengthSquared := dx*dx + dy*dy
						projection := ((user.X-a.X)*dx + (user.Y-a.Y)*dy) / lengthSquared
						// Butt-capped segments include only their closed longitudinal
						// interval. Do not clamp a near-outside projection to an endpoint:
						// that would silently turn the endpoint into a round cap.
						// Permit only inverse-transform round-off at a mathematically
						// exact endpoint; this is not geometric cap extension.
						const endpointTolerance = 32 * 2.220446049250313e-16
						if projection < -endpointTolerance || projection > 1+endpointTolerance {
							continue
						}
						projection = math.Max(0, math.Min(1, projection))
						nearest := Point{X: a.X + projection*dx, Y: a.Y + projection*dy}
						offsetX, offsetY := user.X-nearest.X, user.Y-nearest.Y
						if withinOracleRadius(offsetX, offsetY) {
							want = true
							break
						}
					}
					if !want {
						dx, dy := user.X-points[1].X, user.Y-points[1].Y
						want = withinOracleRadius(dx, dy)
					}
					got := surface.RGBA().RGBAAt(x, y).A != 0
					if got != want {
						t.Fatalf("round-join pixel (%d,%d) coverage = %t; inverse-mapped geometry wants %t (user=(%.17g,%.17g))",
							x, y, got, want, user.X, user.Y)
					}
				}
			}
		})
	}
}


// affineJoinOracleContains evaluates a butt-capped polyline and its outer
// join wedge in user space. It intentionally does not call renderer helpers.
func affineJoinOracleContains(point Point, points []Point, halfWidth float64, join int, miterLimit float64) bool {
	for i := 0; i+1 < len(points); i++ {
		a, b := points[i], points[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		lengthSquared := dx*dx + dy*dy
		projection := ((point.X-a.X)*dx + (point.Y-a.Y)*dy) / lengthSquared
		// The source path uses butt caps. Permit only a few ULPs of
		// inverse-transform noise at the closed endpoint; a broader clamp
		// would add round-cap coverage to the segment body.
		const endpointTolerance = 32 * 2.220446049250313e-16
		if projection < -endpointTolerance || projection > 1+endpointTolerance {
			continue
		}
		projection = math.Max(0, math.Min(1, projection))
		nearest := Point{X: a.X + projection*dx, Y: a.Y + projection*dy}
		ox, oy := point.X-nearest.X, point.Y-nearest.Y
		distanceSquared := ox*ox + oy*oy
		distanceLimit := halfWidth * halfWidth
		for step := 0; step < 32 && distanceSquared > distanceLimit; step++ {
			distanceLimit = math.Nextafter(distanceLimit, math.Inf(1))
		}
		if distanceSquared <= distanceLimit {
			return true
		}
	}
	if len(points) < 3 {
		return false
	}

	vertex := points[1]
	d1x, d1y := vertex.X-points[0].X, vertex.Y-points[0].Y
	d2x, d2y := points[2].X-vertex.X, points[2].Y-vertex.Y
	l1, l2 := math.Hypot(d1x, d1y), math.Hypot(d2x, d2y)
	if l1 == 0 || l2 == 0 {
		return false
	}
	d1x, d1y, d2x, d2y = d1x/l1, d1y/l1, d2x/l2, d2y/l2
	cross := d1x*d2y - d1y*d2x
	if math.Abs(cross) < 1e-12 {
		return false
	}
	sign := 1.0
	if cross > 0 {
		sign = -1
	}
	n1 := Point{X: sign * -d1y, Y: sign * d1x}
	n2 := Point{X: sign * -d2y, Y: sign * d2x}
	a := Point{X: vertex.X + n1.X*halfWidth, Y: vertex.Y + n1.Y*halfWidth}
	b := Point{X: vertex.X + n2.X*halfWidth, Y: vertex.Y + n2.Y*halfWidth}
	c := vertex
	if join == 0 {
		dot := n1.X*n2.X + n1.Y*n2.Y
		denom := 1 + dot
		if denom > 1e-12 {
			mx, my := (n1.X+n2.X)/denom, (n1.Y+n2.Y)/denom
			if math.Hypot(mx, my) <= miterLimit {
				c = Point{X: vertex.X + mx*halfWidth, Y: vertex.Y + my*halfWidth}
			}
		}
	}
	orient := func(p, q, r Point) float64 {
		return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X)
	}
	u, v, w := orient(a, b, point), orient(b, c, point), orient(c, a, point)
	return (u >= -1e-9 && v >= -1e-9 && w >= -1e-9) ||
		(u <= 1e-9 && v <= 1e-9 && w <= 1e-9)
}

// TestRasterAffineMiterAndBevelJoinCoverage compares complete affine join
// masks against an independent user-space segment-and-wedge geometry oracle.
// The reflected transform uses a fractional translation so pixel centers do
// not land exactly on stroke edges, whose inclusion follows rasterizer fill rules.
func TestRasterAffineMiterAndBevelJoinCoverage(t *testing.T) {
	transforms := []struct {
		name   string
		matrix Matrix
	}{
		{name: "non-uniform scale", matrix: Matrix{A: 2, D: 3, TX: 4, TY: 3}},
		{name: "shear", matrix: Matrix{A: 1.5, B: 0.5, C: 0.75, D: 1.25, TX: 4.37, TY: 3.29}},
		{name: "reflected shear", matrix: Matrix{A: -1.5, B: 0.5, C: 0.75, D: 1.25, TX: 48.37, TY: 3.29}},
	}
	paths := []struct {
		name   string
		points []Point
	}{
		{name: "right angle", points: []Point{{X: 8, Y: 12}, {X: 24, Y: 12}, {X: 24, Y: 28}}},
		{name: "acute turn", points: []Point{{X: 8, Y: 28}, {X: 24, Y: 28}, {X: 35, Y: 17}}},
		{name: "obtuse turn", points: []Point{{X: 8, Y: 28}, {X: 24, Y: 28}, {X: 13, Y: 17}}},
		{name: "near reversal", points: []Point{{X: 8, Y: 28}, {X: 24, Y: 28}, {X: 8.24, Y: 25.22}}},
	}
	const halfWidth = 2.0
	joins := []struct {
		name       string
		style      int
		miterLimit float64
	}{
		{name: "miter", style: 0, miterLimit: 10},
		{name: "bevel", style: 2, miterLimit: 10},
		{name: "miter limit bevel fallback", style: 0, miterLimit: 1.2},
	}

	for _, transform := range transforms {
		for _, path := range paths {
			for _, join := range joins {
				t.Run(transform.name+"/"+path.name+"/"+join.name, func(t *testing.T) {
					surface, err := raster.NewSurface(100, 100)
					if err != nil {
						t.Fatal(err)
					}
					state, err := NewState(surface)
					if err != nil {
						t.Fatal(err)
					}
					if err := state.SetCTM(transform.matrix); err != nil {
						t.Fatal(err)
					}
					if err := state.SetLineWidth(2 * halfWidth); err != nil {
						t.Fatal(err)
					}
					if err := state.SetLineCap(0); err != nil {
						t.Fatal(err)
					}
					if err := state.SetLineJoin(join.style); err != nil {
						t.Fatal(err)
					}
					if err := state.SetMiterLimit(join.miterLimit); err != nil {
						t.Fatal(err)
					}
					if err := state.MoveTo(path.points[0].X, path.points[0].Y); err != nil {
						t.Fatal(err)
					}
					if err := state.LineTo(path.points[1].X, path.points[1].Y); err != nil {
						t.Fatal(err)
					}
					if err := state.LineTo(path.points[2].X, path.points[2].Y); err != nil {
						t.Fatal(err)
					}
					if err := state.Stroke(); err != nil {
						t.Fatal(err)
					}

					inverse, ok := transform.matrix.Inverse()
					if !ok {
						t.Fatal("test matrix unexpectedly has no inverse")
					}
					for y := 0; y < 100; y++ {
						for x := 0; x < 100; x++ {
							user := inverse.Transform(Point{X: float64(x) + 0.5, Y: float64(y) + 0.5})
							want := affineJoinOracleContains(user, path.points, halfWidth, join.style, join.miterLimit)
							got := surface.RGBA().RGBAAt(x, y).A != 0
							if got != want {
								t.Fatalf("join pixel (%d,%d) coverage = %t; %s oracle wants %t (user=(%.17g,%.17g))",
									x, y, got, join.name, want, user.X, user.Y)
							}
						}
					}
				})
			}
		}
	}
}

func TestShowWithDisplacementsRejectsInvalidRunBeforePainting(t *testing.T) {
	tests := []struct {
		name          string
		displacements []Point
		wantErr       error
	}{
		{
			name:          "non-finite later displacement",
			displacements: []Point{{X: 1}, {X: math.NaN()}, {X: 1}},
			wantErr:       ErrInvalidNumber,
		},
		{
			name:          "accumulated position overflow",
			displacements: []Point{{X: math.MaxFloat64}, {X: math.MaxFloat64}, {}},
			wantErr:       ErrInvalidNumber,
		},
		{
			name:          "displacement count mismatch",
			displacements: []Point{{X: 1}, {X: 1}},
			wantErr:       ErrInvalidNumber,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 32)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
			if err != nil {
				t.Fatal(err)
			}
			if err := state.SetFont(font); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(10, 20); err != nil {
				t.Fatal(err)
			}
			before := append([]byte(nil), surface.RGBA().Pix...)
			if err := state.ShowWithDisplacements([]byte("ABC"), test.displacements); !errors.Is(err, test.wantErr) {
				t.Fatalf("ShowWithDisplacements error = %v; want %v", err, test.wantErr)
			}
			if operations := state.TextOperations(); len(operations) != 0 {
				t.Fatalf("failed xshow recorded %d glyph operations", len(operations))
			}
			position, err := state.TextPosition()
			if err != nil {
				t.Fatal(err)
			}
			if position != (Point{X: 10, Y: 20}) {
				t.Fatalf("failed xshow advanced text position to %+v", position)
			}
			if !bytes.Equal(surface.RGBA().Pix, before) {
				t.Fatal("failed xshow painted pixels before rejecting the run")
			}
		})
	}
}


func TestFlattenPathConvertsNativeCurvesAndPreservesSubpathState(t *testing.T) {
	surface,err:=raster.NewSurface(64,64);if err!=nil{t.Fatal(err)}
	state,err:=NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(0,0);err!=nil{t.Fatal(err)}
	if err:=state.CurveTo(0,10,10,10,10,0);err!=nil{t.Fatal(err)}
	if err:=state.ClosePath();err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(20,20);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(30,30);err!=nil{t.Fatal(err)}
	before:=state.Path()
	if len(before)!=2||before[0].Segments[0].Command!=PathSegmentCubic{t.Fatalf("precondition path=%+v",before)}
	if err:=state.FlattenPath();err!=nil{t.Fatal(err)}
	after:=state.Path()
	if len(after)!=2{t.Fatalf("subpath count=%d; want 2",len(after))}
	if !after[0].Closed{t.Fatal("flattening lost closed subpath state")}
	if after[1].Closed{t.Fatal("flattening changed open subpath state")}
	for i,subpath:=range after{
		if len(subpath.Segments)!=len(subpath.Points)-1{t.Fatalf("subpath %d points=%d segments=%d",i,len(subpath.Points),len(subpath.Segments))}
		for j,segment:=range subpath.Segments{
			if segment.Command!=PathSegmentLine{t.Fatalf("subpath %d segment %d command=%q; want line",i,j,segment.Command)}
			if segment.End!=subpath.Points[j+1]{t.Fatalf("subpath %d segment %d endpoint=%+v; want %+v",i,j,segment.End,subpath.Points[j+1])}
		}
	}
	if len(after[0].Points)!=len(before[0].Points){t.Fatal("flattening changed already generated raster geometry")}
}



func TestRasterGlyphCodeUsesReadablePunctuationApproximations(t *testing.T) {
	tests := []struct {
		glyph string
		want  byte
	}{
		{glyph: "endash", want: '-'},
		{glyph: "emdash", want: '-'},
		{glyph: "minus", want: '-'},
		{glyph: "quoteleft", want: '\''},
		{glyph: "quoteright", want: '\''},
		{glyph: "quotesinglbase", want: '\''},
		{glyph: "quotedblleft", want: '"'},
		{glyph: "quotedblright", want: '"'},
		{glyph: "quotedblbase", want: '"'},
		{glyph: "bullet", want: '*'},
		{glyph: "ellipsis", want: '.'},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			got, ok := rasterGlyphCode(test.glyph)
			if !ok || got != test.want {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, got, ok, test.want)
			}
		})
	}
}


func TestRasterSpecialGlyphMasksPreserveBulletAndEllipsisShapes(t *testing.T) {
	tests := []struct {
		glyph string
		want  [7]byte
	}{
		{glyph: "bullet", want: [7]byte{0, 0, 0, 0b01110, 0b01110, 0, 0}},
		{glyph: "ellipsis", want: [7]byte{0, 0, 0, 0, 0, 0b10101, 0}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			got := rasterSpecialGlyphMask(test.glyph)
			if got != test.want {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, got, test.want)
			}
		})
	}
	if got := rasterSpecialGlyphMask("period"); got != ([7]byte{}) {
		t.Fatalf("rasterSpecialGlyphMask(period) = %07b; want empty mask", got)
	}
}


func TestRasterMathematicalGlyphCodesUseReadableFallbacks(t *testing.T) {
	tests := []struct {
		glyph string
		want  byte
	}{
		{glyph: "degree", want: 'o'},
		{glyph: "plusminus", want: '+'},
		{glyph: "multiply", want: 'x'},
		{glyph: "divide", want: '/'},
		{glyph: "lessequal", want: '<'},
		{glyph: "greaterequal", want: '>'},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			got, ok := rasterGlyphCode(test.glyph)
			if !ok || got != test.want {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, got, ok, test.want)
			}
			if advance := glyphNameAdvance("Helvetica", test.glyph); advance <= 0 {
				t.Fatalf("glyphNameAdvance(Helvetica, %q) = %v; want positive AFM fallback advance", test.glyph, advance)
			}
		})
	}
}

func TestRasterMathematicalGlyphMasks(t *testing.T) {
	tests := []struct {
		glyph string
		want  [7]byte
	}{
		{glyph: "degree", want: [7]byte{0b00110, 0b01001, 0b01001, 0b00110}},
		{glyph: "plusminus", want: [7]byte{0, 0b00100, 0b00100, 0b11111, 0b00100, 0b11111, 0}},
		{glyph: "multiply", want: [7]byte{0b10001, 0b01010, 0b00100, 0b01010, 0b10001}},
		{glyph: "divide", want: [7]byte{0b00100, 0, 0b11111, 0, 0b00100}},
		{glyph: "lessequal", want: [7]byte{0b01000, 0b00100, 0b00010, 0b00100, 0b01000, 0b11111}},
		{glyph: "greaterequal", want: [7]byte{0b00010, 0b00100, 0b01000, 0b00100, 0b00010, 0b11111}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			if got := rasterSpecialGlyphMask(test.glyph); got != test.want {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, got, test.want)
			}
		})
	}
}


func TestRasterStandardEncodingSymbolFallbacks(t *testing.T) {
	tests := []struct {
		glyph string
		code  byte
		mask  [7]byte
	}{
		{glyph: "periodcentered", code: '.', mask: [7]byte{0, 0, 0b00100}},
		{glyph: "guilsinglleft", code: '<', mask: [7]byte{0b01000, 0b00100, 0b00010}},
		{glyph: "guilsinglright", code: '>', mask: [7]byte{0b00010, 0b00100, 0b01000}},
		{glyph: "guillemotleft", code: '<', mask: [7]byte{0b10100, 0b01010, 0b00101}},
		{glyph: "guillemotright", code: '>', mask: [7]byte{0b00101, 0b01010, 0b10100}},
		{glyph: "dagger", code: '+', mask: [7]byte{0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00100, 0b00100}},
		{glyph: "daggerdbl", code: '+', mask: [7]byte{0b10101, 0b10101, 0b11111, 0b10101, 0b10101, 0b10101, 0b10101}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			gotCode, ok := rasterGlyphCode(test.glyph)
			if !ok || gotCode != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, gotCode, ok, test.code)
			}
			if gotMask := rasterSpecialGlyphMask(test.glyph); gotMask != test.mask {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, gotMask, test.mask)
			}
			if advance := glyphNameAdvance("Helvetica", test.glyph); advance <= 0 {
				t.Fatalf("glyphNameAdvance(Helvetica, %q) = %v; want positive AFM advance", test.glyph, advance)
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			code, found := StandardEncodingCode(test.glyph)
			if !found { t.Fatalf("StandardEncodingCode(%q) not found", test.glyph) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{code}); err != nil {
				t.Fatalf("Show(StandardEncoding %q): %v", test.glyph, err)
			}
			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 { painted = true; break }
			}
			if !painted { t.Fatalf("StandardEncoding %q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding[code] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}


func TestRasterStandardEncodingCurrencyAndFractionSymbols(t *testing.T) {
	tests := []struct {
		glyph string
		code  byte
		mask  [7]byte
	}{
		{glyph: "cent", code: 'c', mask: [7]byte{0b00110, 0b01001, 0b01000, 0b11110, 0b01000, 0b01001, 0b00110}},
		{glyph: "sterling", code: 'S', mask: [7]byte{0b00111, 0b01000, 0b01000, 0b11110, 0b01000, 0b01000, 0b11111}},
		{glyph: "yen", code: 'Y', mask: [7]byte{0b10001, 0b01010, 0b00100, 0b11111, 0b00100, 0b11111, 0b00100}},
		{glyph: "currency", code: 'o', mask: [7]byte{0b01110, 0b10001, 0b10101, 0b10101, 0b10101, 0b10001, 0b01110}},
		{glyph: "florin", code: 'f', mask: [7]byte{0b00111, 0b01000, 0b01110, 0b01000, 0b01000, 0b01000, 0b01000}},
		{glyph: "fraction", code: '/', mask: [7]byte{0b00001, 0b00010, 0b00010, 0b00100, 0b01000, 0b01000, 0b10000}},
		{glyph: "perthousand", code: '%', mask: [7]byte{0b11001, 0b11010, 0b00100, 0b01000, 0b10110, 0b00110, 0}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			gotCode, ok := rasterGlyphCode(test.glyph)
			if !ok || gotCode != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, gotCode, ok, test.code)
			}
			if gotMask := rasterSpecialGlyphMask(test.glyph); gotMask != test.mask {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, gotMask, test.mask)
			}
			for _, face := range []string{"Courier", "Helvetica", "Times-Roman"} {
				if advance := glyphNameAdvance(face, test.glyph); advance <= 0 {
					t.Errorf("glyphNameAdvance(%s, %q) = %v; want positive AFM advance", face, test.glyph, advance)
				}
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			encodedByte, found := StandardEncodingCode(test.glyph)
			if !found { t.Fatalf("StandardEncodingCode(%q) not found", test.glyph) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{encodedByte}); err != nil {
				t.Fatalf("Show(StandardEncoding %q): %v", test.glyph, err)
			}
			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 { painted = true; break }
			}
			if !painted { t.Fatalf("StandardEncoding %q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding[encodedByte] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}

func TestStandardEncodingCurrencyAdvancesRemainFontSpecific(t *testing.T) {
	tests := []struct {
		face string
		glyph string
		want float64
	}{
		{"Courier", "cent", 600}, {"Courier", "fraction", 600}, {"Courier", "perthousand", 600},
		{"Helvetica", "cent", 556}, {"Helvetica", "fraction", 167}, {"Helvetica", "perthousand", 1000},
		{"Helvetica-Bold", "cent", 556}, {"Helvetica-Bold", "fraction", 167}, {"Helvetica-Bold", "perthousand", 1000},
		{"Times-Roman", "cent", 500}, {"Times-Roman", "fraction", 167}, {"Times-Roman", "perthousand", 1000},
		{"Times-Bold", "cent", 500}, {"Times-Bold", "fraction", 167}, {"Times-Bold", "perthousand", 1000},
	}
	for _, test := range tests {
		t.Run(test.face+"/"+test.glyph, func(t *testing.T) {
			if got := glyphNameAdvance(test.face, test.glyph); got != test.want {
				t.Fatalf("glyphNameAdvance(%s, %s) = %v; want %v", test.face, test.glyph, got, test.want)
			}
		})
	}
}


func TestRasterStandardEncodingLatinSymbols(t *testing.T) {
	tests := []struct {
		glyph string
		code  byte
		mask  [7]byte
	}{
		{"exclamdown", '!', [7]byte{0b00100, 0, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100}},
		{"questiondown", '?', [7]byte{0b00100, 0, 0b00100, 0b00010, 0b00100, 0b01000, 0b00111}},
		{"section", 'S', [7]byte{0b01110, 0b10000, 0b01100, 0b10010, 0b01100, 0b00010, 0b11100}},
		{"paragraph", 'P', [7]byte{0b11110, 0b10010, 0b11110, 0b10010, 0b11110, 0b00010, 0b00010}},
		{"ordfeminine", 'a', [7]byte{0, 0b01110, 0b00001, 0b01111, 0b10001, 0b01111, 0}},
		{"ordmasculine", 'o', [7]byte{0, 0b01110, 0b10001, 0b10001, 0b01111, 0, 0}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			gotCode, ok := rasterGlyphCode(test.glyph)
			if !ok || gotCode != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, gotCode, ok, test.code)
			}
			if gotMask := rasterSpecialGlyphMask(test.glyph); gotMask != test.mask {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, gotMask, test.mask)
			}
			for _, face := range []string{"Courier", "Helvetica", "Times-Roman"} {
				if advance := glyphNameAdvance(face, test.glyph); advance <= 0 {
					t.Errorf("glyphNameAdvance(%s, %q) = %v; want positive AFM advance", face, test.glyph, advance)
				}
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			encodedByte, found := StandardEncodingCode(test.glyph)
			if !found { t.Fatalf("StandardEncodingCode(%q) not found", test.glyph) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{encodedByte}); err != nil {
				t.Fatalf("Show(StandardEncoding %q): %v", test.glyph, err)
			}
			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 { painted = true; break }
			}
			if !painted { t.Fatalf("StandardEncoding %q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding[encodedByte] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}

func TestStandardEncodingLatinSymbolAdvancesRemainFontSpecific(t *testing.T) {
	tests := []struct {
		face string
		glyph string
		want float64
	}{
		{"Courier", "exclamdown", 600}, {"Courier", "questiondown", 600}, {"Courier", "section", 600},
		{"Helvetica", "exclamdown", 333}, {"Helvetica", "questiondown", 611}, {"Helvetica", "section", 556},
		{"Helvetica-Bold", "exclamdown", 333}, {"Helvetica-Bold", "questiondown", 611}, {"Helvetica-Bold", "section", 556},
		{"Times-Roman", "exclamdown", 333}, {"Times-Roman", "questiondown", 444}, {"Times-Roman", "section", 500},
		{"Times-Bold", "exclamdown", 333}, {"Times-Bold", "questiondown", 500}, {"Times-Bold", "section", 500},
	}
	for _, test := range tests {
		t.Run(test.face+"/"+test.glyph, func(t *testing.T) {
			if got := glyphNameAdvance(test.face, test.glyph); got != test.want {
				t.Fatalf("glyphNameAdvance(%s, %s) = %v; want %v", test.face, test.glyph, got, test.want)
			}
		})
	}
}


func TestRasterStandaloneLatinDiacritics(t *testing.T) {
	tests := []struct {
		glyph string
		code byte
		mask [7]byte
	}{
		{"grave", '`', [7]byte{0b01000, 0b00100}},
		{"acute", '`', [7]byte{0b00100, 0b01000}},
		{"circumflex", '^', [7]byte{0b00100, 0b01010}},
		{"tilde", '~', [7]byte{0b01010, 0b10100}},
		{"macron", '-', [7]byte{0b01110}},
		{"breve", '^', [7]byte{0b01010, 0b00100, 0b01110}},
		{"dotaccent", '.', [7]byte{0b00100}},
		{"dieresis", '"', [7]byte{0b01010}},
		{"ring", 'o', [7]byte{0b00100, 0b01010, 0b01110}},
		{"cedilla", ',', [7]byte{0, 0, 0, 0, 0, 0b00100, 0b01000}},
		{"ogonek", ',', [7]byte{0, 0, 0, 0, 0, 0b01000, 0b00100}},
		{"caron", '^', [7]byte{0b01010, 0b00100}},
		{"hungarumlaut", '"', [7]byte{0b01010, 0b01010}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			gotCode, ok := rasterGlyphCode(test.glyph)
			if !ok || gotCode != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, gotCode, ok, test.code)
			}
			if gotMask := rasterSpecialGlyphMask(test.glyph); gotMask != test.mask {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, gotMask, test.mask)
			}
			if _, ok := GlyphNameUnicodeSequence(test.glyph); !ok {
				t.Errorf("GlyphNameUnicodeSequence(%q) has no Unicode mapping", test.glyph)
			}
			if advance := glyphNameAdvance("Helvetica", test.glyph); advance <= 0 {
				t.Errorf("glyphNameAdvance(Helvetica, %q) = %v; want positive AFM advance", test.glyph, advance)
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			font.Encoding['A'] = test.glyph
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{'A'}); err != nil {
				t.Fatalf("Show(custom encoding %q): %v", test.glyph, err)
			}
			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 { painted = true; break }
			}
			if !painted { t.Fatalf("custom-encoded %q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding['A'] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}


func TestRasterExtendedRomanLigatures(t *testing.T) {
	tests := []struct {
		glyph string
		code byte
		mask [7]byte
	}{
		{"AE", 'A', [7]byte{0b01110, 0b10001, 0b11111, 0b10001, 0b11111, 0b10001, 0b10001}},
		{"OE", 'A', [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10000, 0b10001, 0b01110}},
		{"ae", 'a', [7]byte{0, 0b01110, 0b00001, 0b01111, 0b10001, 0b11111, 0}},
		{"oe", 'a', [7]byte{0, 0b01110, 0b10001, 0b10001, 0b11111, 0b10000, 0b01111}},
		{"germandbls", 'B', [7]byte{0b01100, 0b01010, 0b01010, 0b01100, 0b01010, 0b01010, 0b01100}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			gotCode, ok := rasterGlyphCode(test.glyph)
			if !ok || gotCode != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, gotCode, ok, test.code)
			}
			if gotMask := rasterLigatureMask(test.glyph); gotMask != test.mask {
				t.Fatalf("rasterLigatureMask(%q) = %07b; want %07b", test.glyph, gotMask, test.mask)
			}
			if sequence, ok := GlyphNameUnicodeSequence(test.glyph); !ok || len(sequence) != 1 {
				t.Fatalf("GlyphNameUnicodeSequence(%q) = %U, %v; want one Unicode scalar", test.glyph, sequence, ok)
			}
			for _, face := range []string{"Courier", "Helvetica", "Times-Roman"} {
				if advance := glyphNameAdvance(face, test.glyph); advance <= 0 {
					t.Errorf("glyphNameAdvance(%s, %q) = %v; want positive AFM advance", face, test.glyph, advance)
				}
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			font.Encoding['A'] = test.glyph
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 25); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{'A'}); err != nil {
				t.Fatalf("Show(custom encoding %q): %v", test.glyph, err)
			}
			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 { painted = true; break }
			}
			if !painted { t.Fatalf("custom-encoded %q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding['A'] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}

func TestExtendedRomanLigatureAdvancesRemainFontSpecific(t *testing.T) {
	tests := []struct {
		face string
		glyph string
		want float64
	}{
		{"Courier", "AE", 600}, {"Courier", "OE", 600}, {"Courier", "ae", 600}, {"Courier", "oe", 600}, {"Courier", "germandbls", 600},
		{"Helvetica", "AE", 1000}, {"Helvetica", "OE", 1000}, {"Helvetica", "ae", 889}, {"Helvetica", "oe", 944}, {"Helvetica", "germandbls", 611},
		{"Helvetica-Bold", "AE", 1000}, {"Helvetica-Bold", "OE", 1000}, {"Helvetica-Bold", "ae", 889}, {"Helvetica-Bold", "oe", 944}, {"Helvetica-Bold", "germandbls", 611},
		{"Times-Roman", "AE", 889}, {"Times-Roman", "OE", 889}, {"Times-Roman", "ae", 667}, {"Times-Roman", "oe", 722}, {"Times-Roman", "germandbls", 500},
		{"Times-Bold", "AE", 1000}, {"Times-Bold", "OE", 1000}, {"Times-Bold", "ae", 722}, {"Times-Bold", "oe", 722}, {"Times-Bold", "germandbls", 556},
	}
	for _, test := range tests {
		t.Run(test.face+"/"+test.glyph, func(t *testing.T) {
			if got := glyphNameAdvance(test.face, test.glyph); got != test.want {
				t.Fatalf("glyphNameAdvance(%s, %s) = %v; want %v", test.face, test.glyph, got, test.want)
			}
		})
	}
}


// TestShowRasterizesDotlessI verifies that StandardEncoding's dotless-i glyph
// paints a dedicated stem without the dot while retaining the lowercase-i
// fallback advance and the original glyph-name/Unicode mapping.
func TestShowRasterizesDotlessI(t *testing.T) {
	if got := rasterSpecialGlyphMask("dotlessi"); got != ([7]byte{0, 0, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110}) {
		t.Fatalf("dotless-i mask = %07b; want a dotted-i-free stem", got)
	}
	if got, ok := rasterGlyphCode("dotlessi"); !ok || got != 'i' {
		t.Fatalf("rasterGlyphCode(dotlessi) = %q, %v; want 'i', true", got, ok)
	}
	if got, ok := GlyphNameUnicodeSequence("dotlessi"); !ok || string(got) != "\u0131" {
		t.Fatalf("dotlessi Unicode mapping = %q, %v; want U+0131", string(got), ok)
	}

	render := func(t *testing.T, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil {
			t.Fatal(err)
		}
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(2, 26); err != nil {
			t.Fatal(err)
		}
		if err := state.Show([]byte{'X'}); err != nil {
			t.Fatalf("Show(%q): %v", glyphName, err)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), surface.RGBA().Pix...), position
	}

	dotless, position := render(t, "dotlessi")
	dotted, _ := render(t, "i")
	question, _ := render(t, "question")
	if bytes.Equal(dotless, dotted) {
		t.Fatal("dotless-i raster is identical to dotted lowercase i")
	}
	if bytes.Equal(dotless, question) {
		t.Fatal("dotless-i raster unexpectedly uses the question-mark fallback")
	}
	wantX := 2 + glyphNameAdvance("Helvetica", "i")*0.02
	if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-26) > 1e-9 {
		t.Fatalf("text position after dotless-i = %+v; want (%.3f,26)", position, wantX)
	}
	if got, want := glyphNameAdvance("Helvetica", "dotlessi"), glyphNameAdvance("Helvetica", "i"); got != want {
		t.Fatalf("dotless-i fallback advance = %v; want lowercase-i advance %v", got, want)
	}
}


// TestShowRasterizesEuroSymbol verifies that the Euro glyph keeps its Unicode
// mapping while painting a dedicated bitmap instead of the generic fallback.
func TestShowRasterizesEuroSymbol(t *testing.T) {
	wantMask := [7]byte{0b01110, 0b10000, 0b11110, 0b11111, 0b11110, 0b10000, 0b01110}
	if got := rasterSpecialGlyphMask("Euro"); got != wantMask {
		t.Fatalf("Euro mask = %07b; want %07b", got, wantMask)
	}
	if got, ok := rasterGlyphCode("Euro"); !ok || got != 'E' {
		t.Fatalf("rasterGlyphCode(Euro) = %q, %v; want E, true", got, ok)
	}
	if got, ok := GlyphNameUnicodeSequence("Euro"); !ok || string(got) != string(rune(0x20ac)) {
		t.Fatalf("Euro Unicode mapping = %q, %v; want U+20AC", string(got), ok)
	}
	render := func(t *testing.T, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	euro, position := render(t, "Euro")
	question, _ := render(t, "question")
	if bytes.Equal(euro, question) { t.Fatal("Euro raster is identical to the question-mark fallback") }
	wantX := 2 + glyphNameAdvance("Helvetica", "Euro")*0.02
	if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-26) > 1e-9 {
		t.Fatalf("text position after Euro = %+v; want (%.3f,26)", position, wantX)
	}
}


// TestShowRasterizesLegalMarkSymbols verifies dedicated raster forms for
// copyright, registered, and trademark glyphs while preserving Unicode text
// extraction and each glyph's Core 14 fallback advance.
func TestShowRasterizesLegalMarkSymbols(t *testing.T) {
	tests := []struct {
		name string
		rune rune
		code byte
		mask [7]byte
	}{
		{"copyright", 0x00a9, 'C', [7]byte{0b01110, 0b10001, 0b10111, 0b10100, 0b10111, 0b10001, 0b01110}},
		{"registered", 0x00ae, 'R', [7]byte{0b01110, 0b10001, 0b10110, 0b10100, 0b10110, 0b10001, 0b01110}},
		{"trademark", 0x2122, 'T', [7]byte{0b11111, 0b01010, 0b01010, 0b01010, 0b01010, 0b01010, 0b01010}},
	}
	render := func(t *testing.T, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil {
			t.Fatal(err)
		}
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(2, 26); err != nil {
			t.Fatal(err)
		}
		if err := state.Show([]byte{'X'}); err != nil {
			t.Fatalf("Show(%s): %v", glyphName, err)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	questionPixels, _ := render(t, "question")
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rasterSpecialGlyphMask(test.name); got != test.mask {
				t.Fatalf("%s mask = %07b; want %07b", test.name, got, test.mask)
			}
			if got, ok := rasterGlyphCode(test.name); !ok || got != test.code {
				t.Fatalf("rasterGlyphCode(%s) = %q, %v; want %q, true", test.name, got, ok, test.code)
			}
			if got, ok := GlyphNameUnicodeSequence(test.name); !ok || string(got) != string(test.rune) {
				t.Fatalf("%s Unicode mapping = %q, %v; want U+%04X", test.name, string(got), ok, test.rune)
			}
			pixels, position := render(t, test.name)
			if bytes.Equal(pixels, questionPixels) {
				t.Fatalf("%s raster is identical to the question-mark fallback", test.name)
			}
			wantX := 2 + glyphNameAdvance("Helvetica", test.name)*0.02
			if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-26) > 1e-9 {
				t.Fatalf("text position after %s = %+v; want (%.3f,26)", test.name, position, wantX)
			}
		})
	}
}

 
// TestRasterTypographicDashesAndQuotes verifies that common StandardEncoding
// punctuation uses dedicated compact masks rather than plain ASCII substitutes.
func TestRasterTypographicDashesAndQuotes(t *testing.T) {
	tests := []struct {
		glyph string
		code byte
		mask [7]byte
	}{
		{"endash", '-', [7]byte{0, 0, 0, 0b01110, 0, 0, 0}},
		{"emdash", '-', [7]byte{0, 0, 0b11111, 0b11111, 0b11111, 0, 0}},
		{"minus", '-', [7]byte{0, 0, 0, 0b11111, 0, 0, 0}},
		{"quoteleft", '\'', [7]byte{0b00110, 0b00100, 0b01000}},
		{"quoteright", '\'', [7]byte{0b01100, 0b00100, 0b00010}},
		{"quotedblleft", '"', [7]byte{0b01010, 0b01010, 0b10100}},
		{"quotedblright", '"', [7]byte{0b10100, 0b01010, 0b01010}},
		{"quotesinglbase", '\'', [7]byte{0, 0, 0, 0, 0b00100, 0b01000, 0b01000}},
		{"quotedblbase", '"', [7]byte{0, 0, 0, 0, 0b01010, 0b10100, 0b10100}},
	}
	for _, test := range tests {
		t.Run(test.glyph, func(t *testing.T) {
			if got, ok := rasterGlyphCode(test.glyph); !ok || got != test.code {
				t.Fatalf("rasterGlyphCode(%q) = %q, %v; want %q, true", test.glyph, got, ok, test.code)
			}
			if got := rasterSpecialGlyphMask(test.glyph); got != test.mask {
				t.Fatalf("rasterSpecialGlyphMask(%q) = %07b; want %07b", test.glyph, got, test.mask)
			}
			if glyphNameAdvance("Helvetica", test.glyph) <= 0 {
				t.Fatalf("glyphNameAdvance(Helvetica, %q) must be positive", test.glyph)
			}
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			encoding := font.Encoding
			encoding['X'] = test.glyph
			if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", test.glyph, err) }
			painted := false
			for _, value := range surface.RGBA().Pix { if value != 0 { painted = true; break } }
			if !painted { t.Fatalf("%q produced no raster pixels", test.glyph) }
			operations := state.TextOperations()
			if len(operations) != 1 || !operations[0].EncodingSet || operations[0].Encoding['X'] != test.glyph {
				t.Fatalf("text operation lost glyph mapping for %q: %+v", test.glyph, operations)
			}
		})
	}
}


// TestRasterMathematicalAndFractionGlyphs verifies dedicated raster masks for
// Unicode-mapped symbols that previously fell back to a generic question mark.
func TestRasterMathematicalAndFractionGlyphs(t *testing.T) {
	tests := []struct {
		name string
		unicode rune
		mask [7]byte
	}{
		{"logicalnot", 0x00ac, [7]byte{0b11111, 0b10000, 0b10000, 0b10000}},
		{"onesuperior", 0x00b9, [7]byte{0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110}},
		{"twosuperior", 0x00b2, [7]byte{0b01110, 0b10001, 0b00010, 0b00100, 0b01000, 0b11111}},
		{"threesuperior", 0x00b3, [7]byte{0b11110, 0b00001, 0b00110, 0b00001, 0b00001, 0b11110}},
		{"onequarter", 0x00bc, [7]byte{0b10000, 0b10000, 0b10100, 0b01000, 0b00100, 0b00010, 0b00001}},
		{"onehalf", 0x00bd, [7]byte{0b10000, 0b10000, 0b10110, 0b01100, 0b00110, 0b00001, 0b00001}},
		{"threequarters", 0x00be, [7]byte{0b11000, 0b00100, 0b00110, 0b01100, 0b00110, 0b00001, 0b00001}},
		{"notequal", 0x2260, [7]byte{0b00001, 0b11110, 0b00100, 0b01000, 0b11110, 0b10000}},
		{"infinity", 0x221e, [7]byte{0, 0b01010, 0b10101, 0b10001, 0b10101, 0b01010}},
		{"partialdiff", 0x2202, [7]byte{0b00110, 0b01001, 0b01000, 0b11100, 0b01000, 0b01000, 0b00111}},
		{"summation", 0x2211, [7]byte{0b11111, 0b10000, 0b01000, 0b00100, 0b01000, 0b10000, 0b11111}},
		{"product", 0x220f, [7]byte{0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11111}},
		{"radical", 0x221a, [7]byte{0b00001, 0b00010, 0b00010, 0b10010, 0b10100, 0b11000, 0b10000}},
		{"integral", 0x222b, [7]byte{0b00011, 0b00100, 0b00100, 0b01100, 0b00100, 0b00100, 0b11000}},
		{"approxequal", 0x2248, [7]byte{0, 0b01001, 0b10110, 0, 0b01001, 0b10110}},
		{"Delta", 0x2206, [7]byte{0b00100, 0b01010, 0b01010, 0b10001, 0b10001, 0b11111}},
		{"Omega", 0x2126, [7]byte{0b01110, 0b10001, 0b10001, 0b10001, 0b01010, 0b11011}},
		{"mu", 0x00b5, [7]byte{0, 0, 0b10001, 0b10001, 0b10011, 0b11101, 0b10000}},
		{"alpha", 0x03b1, [7]byte{0, 0, 0b01110, 0b10001, 0b11111, 0b10001, 0b01111}},
		{"beta", 0x03b2, [7]byte{0b10000, 0b10000, 0b10110, 0b11001, 0b10001, 0b11001, 0b10110}},
		{"pi", 0x03c0, [7]byte{0, 0, 0b11111, 0b01010, 0b01010, 0b01010, 0b01001}},
		{"sigma", 0x03c3, [7]byte{0, 0, 0b11111, 0b10000, 0b01110, 0b00001, 0b11110}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rasterSpecialGlyphMask(test.name); got != test.mask {
				t.Fatalf("mask(%q) = %07b; want %07b", test.name, got, test.mask)
			}
			values, ok := GlyphNameUnicodeSequence(test.name)
			if !ok || !reflect.DeepEqual(values, []rune{test.unicode}) {
				t.Fatalf("Unicode mapping for %q = %U, %v; want %U", test.name, values, ok, test.unicode)
			}
			if _, ok := rasterGlyphCode(test.name); !ok {
				t.Fatalf("rasterGlyphCode(%q) rejected Unicode-mapped glyph", test.name)
			}
			if glyphNameAdvance("Helvetica", test.name) <= 0 {
				t.Fatalf("glyphNameAdvance(%q) must be positive", test.name)
			}
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil { t.Fatal(err) }
			encoding := font.Encoding
			encoding['X'] = test.name
			if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", test.name, err) }
			painted := false
			for _, value := range surface.RGBA().Pix { if value != 0 { painted = true; break } }
			if !painted { t.Fatalf("%q produced no raster pixels", test.name) }
		})
	}
}


// TestRasterAdditionalGreekGlyphs verifies that common lowercase Greek glyphs
// retain their Unicode mappings and render dedicated masks instead of '?'.
func TestRasterAdditionalGreekGlyphs(t *testing.T) {
	tests := []struct {
		name    string
		unicode rune
		mask    [7]byte
	}{
		{name: "gamma", unicode: 947, mask: [7]byte{0b00111, 0b01000, 0b01000, 0b01110, 0b01000, 0b01000, 0b00111}},
		{name: "delta", unicode: 948, mask: [7]byte{0b00001, 0b00010, 0b00100, 0b01010, 0b10001, 0b11111, 0b00000}},
		{name: "epsilon", unicode: 949, mask: [7]byte{0b01110, 0b10000, 0b11110, 0b10000, 0b10000, 0b01110, 0b00000}},
		{name: "zeta", unicode: 950, mask: [7]byte{0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b10000, 0b11111}},
		{name: "eta", unicode: 951, mask: [7]byte{0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001}},
		{name: "theta", unicode: 952, mask: [7]byte{0b01110, 0b10001, 0b10101, 0b11111, 0b10101, 0b10001, 0b01110}},
		{name: "iota", unicode: 953, mask: [7]byte{0b00100, 0b00000, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110}},
		{name: "kappa", unicode: 954, mask: [7]byte{0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001}},
		{name: "lambda", unicode: 955, mask: [7]byte{0b00010, 0b00100, 0b00100, 0b01010, 0b01010, 0b10001, 0b10001}},
		{name: "nu", unicode: 957, mask: [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b01010, 0b00100, 0b00100}},
		{name: "xi", unicode: 958, mask: [7]byte{0b01110, 0b00001, 0b01110, 0b00001, 0b01110, 0b10000, 0b01111}},
		{name: "rho", unicode: 961, mask: [7]byte{0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000}},
		{name: "tau", unicode: 964, mask: [7]byte{0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100}},
		{name: "upsilon", unicode: 965, mask: [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100}},
		{name: "phi", unicode: 966, mask: [7]byte{0b00100, 0b01110, 0b10101, 0b10101, 0b10101, 0b01110, 0b00100}},
		{name: "chi", unicode: 967, mask: [7]byte{0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b01010, 0b10001}},
		{name: "psi", unicode: 968, mask: [7]byte{0b10101, 0b10101, 0b10101, 0b01110, 0b00100, 0b00100, 0b00100}},
		{name: "omega", unicode: 969, mask: [7]byte{0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11111, 0b00000}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rasterSpecialGlyphMask(test.name); got != test.mask {
				t.Fatalf("mask(%q) = %07b; want %07b", test.name, got, test.mask)
			}
			values, ok := GlyphNameUnicodeSequence(test.name)
			if !ok || !reflect.DeepEqual(values, []rune{test.unicode}) {
				t.Fatalf("Unicode mapping for %q = %U, %v; want %U", test.name, values, ok, test.unicode)
			}
			if _, ok := rasterGlyphCode(test.name); !ok {
				t.Fatalf("rasterGlyphCode(%q) rejected Unicode-mapped glyph", test.name)
			}
			if glyphNameAdvance("Helvetica", test.name) <= 0 {
				t.Fatalf("glyphNameAdvance(%q) must be positive", test.name)
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil {
				t.Fatal(err)
			}
			encoding := font.Encoding
			encoding['X'] = test.name
			if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(2, 26); err != nil {
				t.Fatal(err)
			}
			if err := state.Show([]byte{'X'}); err != nil {
				t.Fatalf("Show(%q): %v", test.name, err)
			}

			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 {
					painted = true
					break
				}
			}
			if !painted {
				t.Fatalf("%q produced no raster pixels", test.name)
			}
		})
	}
}


// TestRasterUppercaseGreekGlyphs verifies that common uppercase Greek glyphs
// rEtain their Unicode mappings and render dedicated masks instead of '?'.
func TestRasterUppercaseGreekGlyphs(t *testing.T) {
	tests := []struct {
		name    string
		unicode rune
		mask    [7]byte
	}{
		{name: "Alpha", unicode: 913, mask: [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001}},
		{name: "Beta", unicode: 914, mask: [7]byte{0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110}},
		{name: "Gamma", unicode: 915, mask: [7]byte{0b11111, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000}},
		{name: "Theta", unicode: 920, mask: [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b01110}},
		{name: "Lambda", unicode: 923, mask: [7]byte{0b00100, 0b01010, 0b01010, 0b10001, 0b10001, 0b10001, 0b10001}},
		{name: "Xi", unicode: 926, mask: [7]byte{0b11111, 0b00100, 0b00100, 0b01110, 0b00100, 0b00100, 0b11111}},
		{name: "Pi", unicode: 928, mask: [7]byte{0b11111, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001}},
		{name: "Sigma", unicode: 931, mask: [7]byte{0b11111, 0b10000, 0b01000, 0b00100, 0b01000, 0b10000, 0b11111}},
		{name: "Upsilon", unicode: 933, mask: [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100}},
		{name: "Phi", unicode: 934, mask: [7]byte{0b00100, 0b01110, 0b10101, 0b10101, 0b10101, 0b01110, 0b00100}},
		{name: "Psi", unicode: 936, mask: [7]byte{0b10101, 0b10101, 0b10101, 0b01110, 0b00100, 0b00100, 0b00100}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rasterSpecialGlyphMask(test.name); got != test.mask {
				t.Fatalf("mask(%q) = %07b; want %07b", test.name, got, test.mask)
			}
			values, ok := GlyphNameUnicodeSequence(test.name)
			if !ok || !reflect.DeepEqual(values, []rune{test.unicode}) {
				t.Fatalf("Unicode mapping for %q = %U, %v; want %U", test.name, values, ok, test.unicode)
			}
			if _, ok := rasterGlyphCode(test.name); !ok {
				t.Fatalf("rasterGlyphCode(%q) rejected Unicode-mapped glyph", test.name)
			}
			if glyphNameAdvance("Helvetica", test.name) <= 0 {
				t.Fatalf("glyphNameAdvance(%q) must be positive", test.name)
			}

			surface, err := raster.NewSurface(64, 32)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
			if err != nil {
				t.Fatal(err)
			}
			encoding := font.Encoding
			encoding['X'] = test.name
			if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
				t.Fatal(err)
			}
			if err := state.MoveTo(2, 26); err != nil {
				t.Fatal(err)
			}
			if err := state.Show([]byte{'X'}); err != nil {
				t.Fatalf("Show(%q): %v", test.name, err)
			}

			painted := false
			for _, value := range surface.RGBA().Pix {
				if value != 0 {
					painted = true
					break
				}
			}
			if !painted {
				t.Fatalf("%q produced no raster pixels", test.name)
			}
		})
	}
}


// TestShowOperatorsRejectUnknownFontMetricsAtomically verifies that a font
// without known AFM data is diagnosed before painting or moving the text cursor.
func TestShowOperatorsRejectUnknownFontMetricsAtomically(t *testing.T) {
	tests := []struct {
		name string
		show func(*State) error
	}{
		{name: "show", show: func(state *State) error { return state.Show([]byte("ABC")) }},
		{name: "ashow", show: func(state *State) error { return state.AShow([]byte("ABC"), 1, 0) }},
		{name: "widthshow", show: func(state *State) error { return state.WidthShow([]byte("ABC"), 1, 0, 'B') }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(48, 24)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("UnregisteredTestFont", Matrix{A: 0.01, D: 0.01})
			if err != nil { t.Fatal(err) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(3, 7); err != nil { t.Fatal(err) }
			before, err := state.TextPosition()
			if err != nil { t.Fatal(err) }
			pixelsBefore := append([]uint8(nil), surface.RGBA().Pix...)

			if err := test.show(state); !errors.Is(err, ErrUnsupportedFontMetrics) {
				t.Fatalf("%s error = %v, want ErrUnsupportedFontMetrics", test.name, err)
			}
			after, err := state.TextPosition()
			if err != nil { t.Fatal(err) }
			if after != before {
				t.Errorf("text position changed after rejected %s: got %+v, want %+v", test.name, after, before)
			}
			if operations := state.TextOperations(); len(operations) != 0 {
				t.Errorf("rejected %s recorded %d text operations, want none", test.name, len(operations))
			}
			if !bytes.Equal(surface.RGBA().Pix, pixelsBefore) {
				t.Errorf("rejected %s modified raster pixels", test.name)
			}
		})
	}
}


// TestSymbolAndZapfDingbatsShowAdvanceWithTheirOwnAFMMetrics checks text
// cursor movement against the face-specific Adobe AFM widths.
func TestSymbolAndZapfDingbatsShowAdvanceWithTheirOwnAFMMetrics(t *testing.T) {
	tests := []struct {
		name string
		code byte
		want float64
	}{
		{name: "Symbol", code: 65, want: 1 + 7.22},
		{name: "ZapfDingbats", code: 33, want: 1 + 9.74},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont(test.name, Matrix{A: 0.01, D: 0.01})
			if err != nil { t.Fatal(err) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(1, 5); err != nil { t.Fatal(err) }
			if err := state.Show([]byte{test.code}); err != nil { t.Fatal(err) }
			position, err := state.TextPosition()
			if err != nil { t.Fatal(err) }
			if math.Abs(position.X-test.want) > 1e-9 || position.Y != 5 {
				t.Fatalf("%s text position = %+v; want (%.2f,5)", test.name, position, test.want)
			}
		})
	}
}


func TestZapfDingbatsAFMOnlyGlyphsRemainVectorTextWithoutRasterBitmap(t *testing.T) {
	tests := []struct {
		name string
		apply func(*State) error
		extraAdvance float64
	}{
		{name: "show", apply: func(s *State) error { return s.Show([]byte("!")) }},
		{name: "ashow", apply: func(s *State) error { return s.AShow([]byte("!"), 1, 0) }, extraAdvance: 1},
		{name: "widthshow", apply: func(s *State) error { return s.WidthShow([]byte("!"), 2, 0, '!') }, extraAdvance: 2},
		{name: "xshow", apply: func(s *State) error { return s.ShowWithDisplacements([]byte("!"), []Point{{X: 3}}) }, extraAdvance: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(40, 24)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			font, err := NewFont("ZapfDingbats", Matrix{A: 0.01, D: 0.01})
			if err != nil { t.Fatal(err) }
			if err := state.SetFont(font); err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 12); err != nil { t.Fatal(err) }

			if err := test.apply(state); err != nil {
				t.Fatalf("AFM-only Zapf glyph failed: %v", err)
			}
			position, err := state.TextPosition()
			if err != nil { t.Fatal(err) }
			wantX := 2 + 9.74 + test.extraAdvance
			if math.Abs(position.X-wantX) > 1e-9 || math.Abs(position.Y-12) > 1e-9 {
				t.Fatalf("text position = %+v; want (%.2f,12)", position, wantX)
			}
			operations := state.TextOperations()
			if len(operations) != 1 || operations[0].Text != "!" || operations[0].FontName != "ZapfDingbats" {
				t.Fatalf("vector text operations = %+v; want one ZapfDingbats byte run", operations)
			}
			if glyph := operations[0].Encoding['!']; glyph != "a1" {
				t.Fatalf("recorded ZapfDingbats Encoding[!] = %q; want a1", glyph)
			}
			for y := 0; y < surface.RGBA().Bounds().Dy(); y++ {
				for x := 0; x < surface.RGBA().Bounds().Dx(); x++ {
					if pixel := surface.RGBA().RGBAAt(x, y); pixel.A != 0 {
						t.Fatalf("AFM-only glyph unexpectedly painted raster pixel (%d,%d): %+v", x, y, pixel)
					}
				}
			}
		})
	}
}

// TestZapfDingbatsCompleteEncodingPreservesRasterAndVectorContract checks
// every defined built-in Dingbats code: raster output must not substitute a
// question mark, while vector events and face-specific advances remain intact.
func TestZapfDingbatsCompleteEncodingPreservesRasterAndVectorContract(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("ZapfDingbats", Matrix{A: 0.01, D: -0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}

	data := make([]byte, 0, 256)
	expectedNames := make([]string, 0, 256)
	for code := 0; code < 256; code++ {
		name, ok := font.GlyphName(byte(code))
		if !ok || name == ".notdef" {
			continue
		}
		sequence, mapped := GlyphNameUnicodeSequenceForFont("ZapfDingbats", name)
		if !mapped || len(sequence) != 1 {
			t.Fatalf("ZapfDingbats code 0x%02X glyph %q has no single-scalar Unicode mapping", code, name)
		}
		data = append(data, byte(code))
		expectedNames = append(expectedNames, name)
	}
	if len(data) == 0 {
		t.Fatal("built-in ZapfDingbats encoding has no defined glyphs")
	}
	if err := state.MoveTo(2, 12); err != nil {
		t.Fatal(err)
	}
	wantAdvance, err := font.StringWidth(data)
	if err != nil {
		t.Fatalf("measure complete ZapfDingbats encoding: %v", err)
	}
	if err := state.Show(data); err != nil {
		t.Fatalf("show complete ZapfDingbats encoding: %v", err)
	}
	position, err := state.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	wantPosition := Point{X: 2 + wantAdvance.X, Y: 12 + wantAdvance.Y}
	if math.Abs(position.X-wantPosition.X) > 1e-9 || math.Abs(position.Y-wantPosition.Y) > 1e-9 {
		t.Fatalf("complete ZapfDingbats text position = %+v; want %+v", position, wantPosition)
	}

	operations := state.TextOperations()
	if len(operations) != len(data) {
		t.Fatalf("complete ZapfDingbats text operation count = %d; want %d", len(operations), len(data))
	}
	for index, operation := range operations {
		code := data[index]
		if operation.Text != string([]byte{code}) || operation.FontName != "ZapfDingbats" {
			t.Errorf("operation %d = %+v; want original byte 0x%02X in ZapfDingbats", index, operation, code)
		}
		if got := operation.Encoding[code]; got != expectedNames[index] {
			t.Errorf("operation %d Encoding[0x%02X] = %q; want %q", index, code, got, expectedNames[index])
		}
	}

	for y := 0; y < surface.RGBA().Bounds().Dy(); y++ {
		for x := 0; x < surface.RGBA().Bounds().Dx(); x++ {
			if pixel := surface.RGBA().RGBAAt(x, y); pixel.A != 0 {
				t.Fatalf("AFM-only Dingbats rasterized a substitute pixel at (%d,%d): %+v", x, y, pixel)
			}
		}
	}
}

func TestShowPreservesUnknownEncodedGlyphForVectorBackends(t *testing.T) {
	surface, err := raster.NewSurface(32, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.012, D: 0.012})
	if err != nil {
		t.Fatal(err)
	}
	var encoding [256]string
	encoding['A'] = "customGlyphWithoutUnicode"
	if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(3, 7); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte{'A'}); err != nil {
		t.Fatalf("Show must preserve an unknown encoded glyph for vector backends: %v", err)
	}
	operations := state.TextOperations()
	if len(operations) != 1 {
		t.Fatalf("text operation count = %d; want 1", len(operations))
	}
	if operations[0].Text != "A" || operations[0].Encoding['A'] != "customGlyphWithoutUnicode" || !operations[0].EncodingSet {
		t.Fatalf("recorded text operation lost source encoding: %+v", operations[0])
	}
	position, err := state.TextPosition()
	if err != nil {
		t.Fatal(err)
	}
	if position != (Point{X: 3, Y: 7}) {
		t.Fatalf("unknown glyph advanced text position to %+v; want zero-advance (3,7)", position)
	}
	if got := surface.RGBA().RGBAAt(3, 7); got != (color.RGBA{}) {
		t.Fatalf("unknown glyph unexpectedly painted raster pixels: %+v", got)
	}
}


func TestStandardFontMetricsTreatAllUnicodeMarkCategoriesAsZeroAdvance(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	tests := []struct {
		code byte
		name string
		rune rune
	}{
		{code: 'X', name: "uni0301", rune: '\u0301'}, // Mn: nonspacing mark
		{code: 'Y', name: "uni0903", rune: '\u0903'}, // Mc: spacing combining mark
		{code: 'Z', name: "uni20DD", rune: '\u20DD'}, // Me: enclosing mark
	}
	for _, test := range tests {
		encoding[test.code] = test.name
	}
	font = font.WithEncoding(encoding)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sequence, ok := GlyphNameUnicodeSequenceForFont(font.Name, test.name)
			if !ok || len(sequence) != 1 || sequence[0] != test.rune {
				t.Fatalf("%s Unicode mapping = %U, %v; want %U", test.name, sequence, ok, test.rune)
			}
			if got, err := font.StringWidth([]byte{test.code}); err != nil || got != (Point{}) {
				t.Fatalf("StringWidth(%s) = %+v, %v; want zero advance", test.name, got, err)
			}
		})
	}

	base, err := font.StringWidth([]byte("A"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := font.StringWidth([]byte{'A', 'X', 'Y', 'Z'}); err != nil || got != base {
		t.Fatalf("StringWidth(base + Mn + Mc + Me) = %+v, %v; want base advance %+v", got, err, base)
	}
}


func TestStandardFontMetricsPreserveBaseAdvanceForDecomposedGlyphName(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	encoding['X'] = "uni00410301"
	font = font.WithEncoding(encoding)

	sequence, ok := GlyphNameUnicodeSequenceForFont(font.Name, "uni00410301")
	if !ok || string(sequence) != "A\u0301" {
		t.Fatalf("decomposed glyph mapping = %U, %v; want A + U+0301", sequence, ok)
	}
	base, err := font.StringWidth([]byte("A"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := font.StringWidth([]byte{'X'})
	if err != nil || got != base {
		t.Fatalf("StringWidth(decomposed A + acute) = %+v, %v; want base advance %+v", got, err, base)
	}
}


func TestStandardFontMetricsPreservePrecomposedLatinBaseAdvanceForDecomposedGlyphName(t *testing.T) {
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	encoding := font.Encoding
	encoding['X'] = "uni00C10301"
	encoding['Y'] = "Aacute"
	font = font.WithEncoding(encoding)

	sequence, ok := GlyphNameUnicodeSequenceForFont(font.Name, "uni00C10301")
	if !ok || string(sequence) != "\u00C1\u0301" {
		t.Fatalf("decomposed glyph mapping = %U, %v; want U+00C1 + U+0301", sequence, ok)
	}
	base, err := font.StringWidth([]byte{'Y'})
	if err != nil {
		t.Fatal(err)
	}
	got, err := font.StringWidth([]byte{'X'})
	if err != nil || got != base {
		t.Fatalf("StringWidth(decomposed Á + acute) = %+v, %v; want precomposed base advance %+v", got, err, base)
	}
}

func TestStandardFontMetricsPreservePrecomposedLatinBaseAdvanceAcrossCore14Faces(t *testing.T) {
	faces := []string{
		"Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique",
		"Helvetica", "Helvetica-Bold", "Helvetica-Oblique", "Helvetica-BoldOblique",
		"Times-Roman", "Times-Bold", "Times-Italic", "Times-BoldItalic",
	}
	glyphs := []struct {
		name       string
		decomposed string
		precomposed string
	}{
		{name: "uppercase A acute", decomposed: "uni00C10301", precomposed: "Aacute"},
		{name: "lowercase e acute", decomposed: "uni00E90301", precomposed: "eacute"},
	}
	for _, face := range faces {
		t.Run(face, func(t *testing.T) {
			font, err := NewFont(face, Matrix{A: 0.001, D: 0.001})
			if err != nil {
				t.Fatal(err)
			}
			for _, glyph := range glyphs {
				t.Run(glyph.name, func(t *testing.T) {
					encoding := font.Encoding
					encoding['X'] = glyph.decomposed
					encoding['Y'] = glyph.precomposed
					encodedFont := font.WithEncoding(encoding)
					want, err := encodedFont.StringWidth([]byte{'Y'})
					if err != nil {
						t.Fatalf("StringWidth(precomposed %s): %v", glyph.precomposed, err)
					}
					got, err := encodedFont.StringWidth([]byte{'X'})
					if err != nil || got != want {
						t.Fatalf("StringWidth(decomposed %s) = %+v, %v; want %s advance %+v", glyph.decomposed, got, err, glyph.precomposed, want)
					}
				})
			}
		})
	}
}

func TestRasterDecomposedGlyphNamesPaintBaseAndCombiningMark(t *testing.T) {
	render := func(glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	basePixels, basePosition := render("A")
	decomposedPixels, decomposedPosition := render("uni00410301")
	if bytes.Equal(decomposedPixels, basePixels) {
		t.Fatal("decomposed A + acute rendered without combining-mark ink")
	}
	if math.Abs(decomposedPosition.X-basePosition.X) > 1e-9 ||
		math.Abs(decomposedPosition.Y-basePosition.Y) > 1e-9 {
		t.Fatalf("decomposed glyph position = %+v; want base A position %+v", decomposedPosition, basePosition)
	}
	questionPixels, _ := render("question")
	if bytes.Equal(decomposedPixels, questionPixels) {
		t.Fatal("decomposed glyph rendered as the generic question-mark fallback")
	}
}

func TestRasterCombiningMarkMasksResolveDecomposedGlyphs(t *testing.T) {
	tests := []struct {
		name string
		glyph string
		mark rune
	}{
		{name: "grave", glyph: "uni00410300", mark: '\u0300'},
		{name: "acute", glyph: "uni00410301", mark: '\u0301'},
		{name: "circumflex", glyph: "uni00410302", mark: '\u0302'},
		{name: "tilde", glyph: "uni00410303", mark: '\u0303'},
		{name: "macron", glyph: "uni00410304", mark: '\u0304'},
		{name: "breve", glyph: "uni00410306", mark: '\u0306'},
		{name: "dot-above", glyph: "uni00410307", mark: '\u0307'},
		{name: "diaeresis", glyph: "uni00410308", mark: '\u0308'},
		{name: "ring-above", glyph: "uni0041030A", mark: '\u030A'},
		{name: "double-acute", glyph: "uni0041030B", mark: '\u030B'},
		{name: "caron", glyph: "uni0041030C", mark: '\u030C'},
		{name: "cedilla", glyph: "uni00410327", mark: '\u0327'},
		{name: "ogonek", glyph: "uni00410328", mark: '\u0328'},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantMask, ok := rasterCombiningMarkMask(test.mark)
			if !ok || wantMask == ([7]byte{}) {
				t.Fatalf("rasterCombiningMarkMask(%U) = %07b, %v", test.mark, wantMask, ok)
			}
			code, gotMask, ok := rasterGlyphPresentation("Helvetica", test.glyph)
			if !ok || code != 'A' {
				t.Fatalf("rasterGlyphPresentation(%q) = %q, %07b, %v; want A with mark mask", test.glyph, code, gotMask, ok)
			}
			if gotMask != wantMask {
				t.Fatalf("rasterGlyphPresentation(%q) mask = %07b; want %07b", test.glyph, gotMask, wantMask)
			}
		})
	}
	if mask, ok := rasterCombiningMarkMask('x'); ok || mask != ([7]byte{}) {
		t.Fatalf("unsupported combining mark mask = %07b, %v; want zero, false", mask, ok)
	}
}

func TestRasterDecomposedCombiningMarksPaintVisibleInk(t *testing.T) {
	tests := []struct {
		name string
		glyph string
	}{
		{name: "grave", glyph: "uni00410300"},
		{name: "acute", glyph: "uni00410301"},
		{name: "circumflex", glyph: "uni00410302"},
		{name: "tilde", glyph: "uni00410303"},
		{name: "macron", glyph: "uni00410304"},
		{name: "breve", glyph: "uni00410306"},
		{name: "dot-above", glyph: "uni00410307"},
		{name: "diaeresis", glyph: "uni00410308"},
		{name: "ring-above", glyph: "uni0041030A"},
		{name: "double-acute", glyph: "uni0041030B"},
		{name: "caron", glyph: "uni0041030C"},
		{name: "cedilla", glyph: "uni00410327"},
		{name: "ogonek", glyph: "uni00410328"},
	}
	render := func(t *testing.T, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(40, 32)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.02, D: -0.02})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(2, 26); err != nil { t.Fatal(err) }
		if err := state.Show([]byte{'X'}); err != nil { t.Fatalf("Show(%q): %v", glyphName, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	basePixels, basePosition := render(t, "A")
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pixels, position := render(t, test.glyph)
			if bytes.Equal(pixels, basePixels) {
				t.Fatalf("%s produced no visible pixel difference from plain A", test.name)
			}
			if math.Abs(position.X-basePosition.X) > 1e-9 || math.Abs(position.Y-basePosition.Y) > 1e-9 {
				t.Fatalf("%s text position = %+v; want base A position %+v", test.name, position, basePosition)
			}
		})
	}
}

func TestRasterStandaloneCombiningMarksOverlayPreviousGlyphWithoutAdvance(t *testing.T) {
	marks := []struct {
		name string
		glyph string
	}{
		{name: "acute", glyph: "uni0301"},
		{name: "diaeresis", glyph: "uni0308"},
		{name: "cedilla", glyph: "uni0327"},
	}
	render := func(t *testing.T, includeMark bool, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(64, 40)
		if err != nil { t.Fatal(err) }
		state, err := NewState(surface)
		if err != nil { t.Fatal(err) }
		font, err := NewFont("Helvetica", Matrix{A: 0.012, D: -0.012})
		if err != nil { t.Fatal(err) }
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil { t.Fatal(err) }
		if err := state.MoveTo(3, 30); err != nil { t.Fatal(err) }
		text := []byte{'A', 'B'}
		if includeMark { text = []byte{'A', 'X', 'B'} }
		if err := state.Show(text); err != nil { t.Fatalf("Show(%q): %v", text, err) }
		position, err := state.TextPosition()
		if err != nil { t.Fatal(err) }
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	controlPixels, controlPosition := render(t, false, "")
	for _, mark := range marks {
		t.Run(mark.name, func(t *testing.T) {
			pixels, position := render(t, true, mark.glyph)
			if bytes.Equal(pixels, controlPixels) {
				t.Fatalf("standalone %s produced no visible raster ink", mark.name)
			}
			if math.Abs(position.X-controlPosition.X) > 1e-9 || math.Abs(position.Y-controlPosition.Y) > 1e-9 {
				t.Fatalf("standalone %s changed text position: got %+v, want %+v", mark.name, position, controlPosition)
			}
		})
	}
}

func TestRasterLeadingCombiningMarkAnchorsToFollowingGlyph(t *testing.T) {
	marks := []struct {
		name string
		glyph string
	}{
		{name: "grave", glyph: "uni0300"},
		{name: "acute", glyph: "uni0301"},
		{name: "circumflex", glyph: "uni0302"},
		{name: "tilde", glyph: "uni0303"},
		{name: "macron", glyph: "uni0304"},
		{name: "breve", glyph: "uni0306"},
		{name: "dot", glyph: "uni0307"},
		{name: "diaeresis", glyph: "uni0308"},
		{name: "ring", glyph: "uni030A"},
		{name: "double-acute", glyph: "uni030B"},
		{name: "caron", glyph: "uni030C"},
		{name: "cedilla", glyph: "uni0327"},
		{name: "ogonek", glyph: "uni0328"},
	}
	render := func(t *testing.T, includeMark bool, glyphName string) ([]byte, Point) {
		t.Helper()
		surface, err := raster.NewSurface(64, 40)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.012, D: -0.012})
		if err != nil {
			t.Fatal(err)
		}
		encoding := font.Encoding
		encoding['X'] = glyphName
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(3, 30); err != nil {
			t.Fatal(err)
		}
		text := []byte{'A', 'B'}
		if includeMark {
			text = []byte{'X', 'A', 'B'}
		}
		if err := state.Show(text); err != nil {
			t.Fatalf("Show(%q): %v", text, err)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		return append([]byte(nil), surface.RGBA().Pix...), position
	}
	controlPixels, controlPosition := render(t, false, "")
	for _, mark := range marks {
		t.Run(mark.name, func(t *testing.T) {
			pixels, position := render(t, true, mark.glyph)
			if bytes.Equal(pixels, controlPixels) {
				t.Fatalf("leading %s produced no visible raster ink", mark.name)
			}
			if math.Abs(position.X-controlPosition.X) > 1e-9 || math.Abs(position.Y-controlPosition.Y) > 1e-9 {
				t.Fatalf("leading %s changed text position: got %+v, want %+v", mark.name, position, controlPosition)
			}
		})
	}
}


func TestRasterPrecomposedLatinBaseRetainsAdditionalCombiningMark(t *testing.T) {
	tests := []struct {
		name   string
		glyph  string
		base   byte
		accent string
	}{
		{name: "A acute plus diaeresis", glyph: "uni00C10308", base: 'A', accent: "Aacute"},
		{name: "e acute plus cedilla", glyph: "uni00E90327", base: 'e', accent: "eacute"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			extraMark := rune(0x0308)
			if test.glyph == "uni00E90327" {
				extraMark = 0x0327
			}
			markMask, ok := rasterCombiningMarkMask(extraMark)
			if !ok {
				t.Fatalf("rasterCombiningMarkMask(%U) is unsupported", extraMark)
			}
			wantMask := rasterAccentMask(test.accent)
			for row := range wantMask {
				wantMask[row] |= markMask[row]
			}
			code, gotMask, ok := rasterGlyphPresentation("Helvetica", test.glyph)
			if !ok || code != test.base {
				t.Fatalf("rasterGlyphPresentation(%q) = %q, %07b, %v; want base %q", test.glyph, code, gotMask, ok, test.base)
			}
			if gotMask != wantMask {
				t.Fatalf("rasterGlyphPresentation(%q) mask = %07b; want precomposed and additional accents %07b", test.glyph, gotMask, wantMask)
			}
		})
	}
}


func TestCharPathSupportsZeroAdvanceCombiningMarks(t *testing.T) {
	render := func(t *testing.T, text string) ([]Subpath, Point) {
		t.Helper()
		surface, err := raster.NewSurface(96, 48)
		if err != nil {
			t.Fatal(err)
		}
		state, err := NewState(surface)
		if err != nil {
			t.Fatal(err)
		}
		font, err := NewFont("Helvetica", Matrix{A: 0.01, D: -0.01})
		if err != nil {
			t.Fatal(err)
		}
		encoding := font.Encoding
		encoding['X'] = "uni0301"
		if err := state.SetFont(font.WithEncoding(encoding)); err != nil {
			t.Fatal(err)
		}
		if err := state.MoveTo(8, 32); err != nil {
			t.Fatal(err)
		}
		if err := state.CharPath([]byte(text), false); err != nil {
			t.Fatalf("CharPath(%q): %v", text, err)
		}
		position, err := state.TextPosition()
		if err != nil {
			t.Fatal(err)
		}
		return state.Path(), position
	}

	controlPath, controlPosition := render(t, "AB")
	for _, tc := range []struct {
		name string
		text string
	}{
		{name: "mark after base", text: "AXB"},
		{name: "leading mark", text: "XAB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, position := render(t, tc.text)
			if len(path) <= len(controlPath) {
				t.Fatalf("CharPath(%q) added no combining-mark contours: got %d subpaths, control %d", tc.text, len(path), len(controlPath))
			}
			if math.Abs(position.X-controlPosition.X) > 1e-9 || math.Abs(position.Y-controlPosition.Y) > 1e-9 {
				t.Fatalf("CharPath(%q) position = %+v; want plain AB position %+v", tc.text, position, controlPosition)
			}
			foundAboveEm := false
			for _, subpath := range path {
				for _, point := range subpath.Points {
					if point.Y < 21.9 {
						foundAboveEm = true
						break
					}
				}
			}
			if !foundAboveEm {
				t.Fatalf("CharPath(%q) did not place acute-mark contours above the base em box", tc.text)
			}
		})
	}
}


func TestGlyphMaskBoundaryLoopsExcludeSharedCellEdges(t *testing.T) {
	for glyph, mask := range rasterGlyph5x7 {
		t.Run(string(glyph), func(t *testing.T) {
			if mask == ([7]byte{}) {
				t.Skip("blank glyph has no boundary")
			}
			loops := glyphMaskBoundaryLoops(mask, 0, 7)
			if len(loops) == 0 {
				t.Fatal("nonblank glyph produced no closed boundary loops")
			}
			inkCells, exposedEdges, sharedCellAdjacencies := 0, 0, 0
			for row := 0; row < 7; row++ {
				for column := 0; column < 5; column++ {
					ink := mask[row]&(byte(1<<uint(4-column))) != 0
					if !ink {
						continue
					}
					inkCells++
					if column < 4 && mask[row]&(byte(1<<uint(3-column))) != 0 {
						sharedCellAdjacencies++
					}
					if row < 6 && mask[row+1]&(byte(1<<uint(4-column))) != 0 {
						sharedCellAdjacencies++
					}
					if row == 0 || mask[row-1]&(byte(1<<uint(4-column))) == 0 {
						exposedEdges++
					}
					if row == 6 || mask[row+1]&(byte(1<<uint(4-column))) == 0 {
						exposedEdges++
					}
					if column == 0 || mask[row]&(byte(1<<uint(5-column))) == 0 {
						exposedEdges++
					}
					if column == 4 || mask[row]&(byte(1<<uint(3-column))) == 0 {
						exposedEdges++
					}
				}
			}
			gotEdges := 0
			for _, loop := range loops {
				if len(loop) < 4 || loop[0] != loop[len(loop)-1] {
					t.Fatalf("boundary is not closed: %v", loop)
				}
				gotEdges += len(loop) - 1
			}
			if gotEdges != exposedEdges {
				t.Fatalf("boundary edges = %d, want exposed cell edges %d", gotEdges, exposedEdges)
			}
			wantBoundaryEdges := inkCells*4 - 2*sharedCellAdjacencies
			if gotEdges != wantBoundaryEdges {
				t.Fatalf("boundary has %d edges, want %d after excluding %d shared cell edges", gotEdges, wantBoundaryEdges, 2*sharedCellAdjacencies)
			}
		})
	}
}


func TestGlyphMaskBoundaryLoopsMatchExposedEdgesForAllThreeByThreeMasks(t *testing.T) {
	for bits := 0; bits < 1<<9; bits++ {
		var mask [7]byte
		for row := 0; row < 3; row++ {
			for column := 0; column < 3; column++ {
				bit := row*3 + column
				if bits&(1<<uint(bit)) != 0 {
					mask[row+2] |= byte(1 << uint(4-(column+1)))
				}
			}
		}

		want := make(map[glyphGridEdge]bool)
		inkCells := 0
		ink := func(row, column int) bool {
			return row >= 0 && row < 7 && column >= 0 && column < 5 &&
				mask[row]&(byte(1<<uint(4-column))) != 0
		}
		for row := 0; row < 7; row++ {
			for column := 0; column < 5; column++ {
				if !ink(row, column) {
					continue
				}
				inkCells++
				y := 6 - row
				if !ink(row+1, column) {
					want[glyphGridEdge{glyphGridPoint{column, y}, glyphGridPoint{column + 1, y}}] = true
				}
				if !ink(row, column+1) {
					want[glyphGridEdge{glyphGridPoint{column + 1, y}, glyphGridPoint{column + 1, y + 1}}] = true
				}
				if !ink(row-1, column) {
					want[glyphGridEdge{glyphGridPoint{column + 1, y + 1}, glyphGridPoint{column, y + 1}}] = true
				}
				if !ink(row, column-1) {
					want[glyphGridEdge{glyphGridPoint{column, y + 1}, glyphGridPoint{column, y}}] = true
				}
			}
		}

		loops := glyphMaskBoundaryLoops(mask, 0, 7)
		got := make(map[glyphGridEdge]bool)
		signedArea := 0
		for _, loop := range loops {
			if len(loop) < 4 || loop[0] != loop[len(loop)-1] {
				t.Fatalf("mask %09b produced an open contour: %#v", bits, loop)
			}
			for index := 0; index+1 < len(loop); index++ {
				signedArea += loop[index].x*loop[index+1].y - loop[index+1].x*loop[index].y
				edge := glyphGridEdge{from: loop[index], to: loop[index+1]}
				if got[edge] {
					t.Fatalf("mask %09b duplicated boundary edge: %#v", bits, edge)
				}
				got[edge] = true
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("mask %09b boundary mismatch: got %d directed edges, want %d", bits, len(got), len(want))
		}
		if signedArea != 2*inkCells {
			t.Fatalf("mask %09b signed boundary area = %d, want %d for %d ink cells", bits, signedArea, 2*inkCells, inkCells)
		}
	}
}

func TestGlyphMaskBoundaryLoopsPreserveWindingAndDiagonalComponents(t *testing.T) {
	signedArea := func(loop []glyphGridPoint) int {
		area := 0
		for i := 0; i+1 < len(loop); i++ {
			area += loop[i].x*loop[i+1].y - loop[i+1].x*loop[i].y
		}
		return area
	}
	tests := []struct {
		name      string
		mask      [7]byte
		wantAreas []int
		wantEdges int
	}{
		{
			name:      "counterclockwise exterior and clockwise hole",
			mask:      [7]byte{0, 0, 14, 10, 14, 0, 0},
			wantAreas: []int{18, -2},
			wantEdges: 16,
		},
		{
			name:      "diagonally touching cells remain separate (northwest-southeast)",
			mask:      [7]byte{0, 8, 4, 0, 0, 0, 0},
			wantAreas: []int{2, 2},
			wantEdges: 8,
		},
		{
			name:      "diagonally touching cells remain separate (southwest-northeast)",
			mask:      [7]byte{0, 4, 8, 0, 0, 0, 0},
			wantAreas: []int{2, 2},
			wantEdges: 8,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loops := glyphMaskBoundaryLoops(tc.mask, 0, 7)
			if len(loops) != len(tc.wantAreas) {
				t.Fatalf("got %d boundary loops, want %d: %#v", len(loops), len(tc.wantAreas), loops)
			}
			edges := 0
			for _, loop := range loops {
				edges += len(loop) - 1
			}
			if edges != tc.wantEdges {
				t.Fatalf("boundary edges = %d, want %d", edges, tc.wantEdges)
			}
			areas := make([]int, 0, len(loops))
			for _, loop := range loops {
				if len(loop) < 4 || loop[0] != loop[len(loop)-1] {
					t.Fatalf("boundary is not a closed loop: %#v", loop)
				}
				area := signedArea(loop)
				if area == 0 {
					t.Fatalf("boundary has zero signed area: %#v", loop)
				}
				areas = append(areas, area)
			}
			sort.Ints(areas)
			want := append([]int(nil), tc.wantAreas...)
			sort.Ints(want)
			if !reflect.DeepEqual(areas, want) {
				t.Fatalf("signed loop areas = %v, want %v", areas, want)
			}
		})
	}
}


func TestDrawImageInterpolationUsesBilinearSamplesAndSnapshotsHint(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	// The 2x1 source is expanded to 4x1 device pixels. Nearest-neighbor
	// sampling would produce [0 0 255 255]; interpolation blends the middle.
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}
	want := []uint8{0, 64, 191, 255}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got.R != expected || got.A != 255 {
			t.Errorf("interpolated pixel %d = %+v; want red=%d alpha=255", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || !operations[0].Interpolate {
		t.Fatalf("image operation snapshot = %#v; want Interpolate=true", operations)
	}
	operations[0].Interpolate = false
	if !state.ImageOperations()[0].Interpolate {
		t.Fatal("mutating returned image snapshot changed stored interpolation hint")
	}
}

func TestSetHSBColorConvertsAndValidatesComponents(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		h, s, b float64
		want color.RGBA
	}{
		{name: "red", h: 0, s: 1, b: 1, want: color.RGBA{R: 255, A: 255}},
		{name: "green", h: 1.0 / 3, s: 1, b: 1, want: color.RGBA{G: 255, A: 255}},
		{name: "blue", h: 2.0 / 3, s: 1, b: 1, want: color.RGBA{B: 255, A: 255}},
		{name: "cyan", h: 0.5, s: 1, b: 1, want: color.RGBA{G: 255, B: 255, A: 255}},
		{name: "gray", h: 0.75, s: 0, b: 0.5, want: color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{name: "black", h: 0.2, s: 1, b: 0, want: color.RGBA{A: 255}},
		{name: "wrapped hue", h: 1, s: 1, b: 1, want: color.RGBA{R: 255, A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := state.SetHSBColor(test.h, test.s, test.b); err != nil {
				t.Fatalf("SetHSBColor: %v", err)
			}
			if err := state.MoveTo(0, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.LineTo(1, 0); err != nil {
				t.Fatal(err)
			}
			if err := state.Stroke(); err != nil {
				t.Fatal(err)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("stroke color = %+v, want %+v", got, test.want)
			}
		})
	}
	for _, invalid := range [][3]float64{
		{-0.1, 0, 0}, {1.1, 0, 0}, {0, -0.1, 0}, {0, 1.1, 0},
		{0, 0, -0.1}, {0, 0, 1.1}, {math.NaN(), 0, 0}, {0, math.Inf(1), 0},
	} {
		if err := state.SetHSBColor(invalid[0], invalid[1], invalid[2]); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("SetHSBColor(%v) error = %v, want ErrInvalidNumber", invalid, err)
		}
	}
	var nilState *State
	if err := nilState.SetHSBColor(0, 0, 0); !errors.Is(err, ErrNilSurface) {
		t.Fatalf("nil SetHSBColor error = %v, want ErrNilSurface", err)
	}
}


func TestCurrentHSBColorReturnsNormalizedFillColor(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	tests := []struct {
		name string
		r, g, b float64
		wantH, wantS, wantB float64
	}{
		{name:"red", r:1, wantH:0, wantS:1, wantB:1},
		{name:"green", g:1, wantH:1.0/3, wantS:1, wantB:1},
		{name:"blue", b:1, wantH:2.0/3, wantS:1, wantB:1},
		{name:"yellow", r:1, g:1, wantH:1.0/6, wantS:1, wantB:1},
		{name:"gray", r:0.5, g:0.5, b:0.5, wantH:0, wantS:0, wantB:128.0/255},
		{name:"black", wantH:0, wantS:0, wantB:0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := state.SetRGB(test.r,test.g,test.b); err != nil { t.Fatal(err) }
			h,s,b := state.CurrentHSBColor()
			if math.Abs(h-test.wantH)>1e-9 || math.Abs(s-test.wantS)>1e-9 || math.Abs(b-test.wantB)>1e-9 {
				t.Fatalf("CurrentHSBColor() = (%g,%g,%g), want (%g,%g,%g)",h,s,b,test.wantH,test.wantS,test.wantB)
			}
		})
	}
	var nilState *State
	if h,s,b := nilState.CurrentHSBColor(); h != 0 || s != 0 || b != 0 {
		t.Fatalf("nil CurrentHSBColor() = (%g,%g,%g), want zeros",h,s,b)
	}
}


func TestCurrentRGBColorAndGrayReflectFillColor(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	tests := []struct {
		name string
		r, g, b float64
		wantGray float64
	}{
		{name:"red",r:1,wantGray:0.3},
		{name:"green",g:1,wantGray:0.59},
		{name:"blue",b:1,wantGray:0.11},
		{name:"gray",r:128.0/255,g:128.0/255,b:128.0/255,wantGray:128.0/255},
	}
	for _, test := range tests {
		t.Run(test.name,func(t *testing.T) {
			if err:=state.SetRGB(test.r,test.g,test.b); err!=nil {t.Fatal(err)}
			r,g,b:=state.CurrentRGBColor()
			if math.Abs(r-test.r)>1e-12 || math.Abs(g-test.g)>1e-12 || math.Abs(b-test.b)>1e-12 {
				t.Fatalf("CurrentRGBColor() = (%g,%g,%g), want (%g,%g,%g)",r,g,b,test.r,test.g,test.b)
			}
			if gray:=state.CurrentGray(); math.Abs(gray-test.wantGray)>1e-12 {
				t.Fatalf("CurrentGray() = %g, want %g",gray,test.wantGray)
			}
		})
	}
	var nilState *State
	if r,g,b:=nilState.CurrentRGBColor(); r!=0 || g!=0 || b!=0 {t.Fatalf("nil RGB = (%g,%g,%g)",r,g,b)}
	if got:=nilState.CurrentGray(); got!=0 {t.Fatalf("nil gray = %g, want 0",got)}
}

func TestCurrentCMYKColorConvertsFillColor(t *testing.T) {
	surface,err:=raster.NewSurface(1,1); if err!=nil {t.Fatal(err)}
	state,err:=NewState(surface); if err!=nil {t.Fatal(err)}
	tests:=[]struct{name string;r,g,b float64;want [4]float64}{
		{name:"red",r:1,want:[4]float64{0,1,1,0}},
		{name:"green",g:1,want:[4]float64{1,0,1,0}},
		{name:"blue",b:1,want:[4]float64{1,1,0,0}},
		{name:"white",r:1,g:1,b:1,want:[4]float64{0,0,0,0}},
		{name:"black",want:[4]float64{0,0,0,1}},
		{name:"gray",r:128.0/255,g:128.0/255,b:128.0/255,want:[4]float64{0,0,0,127.0/255}},
	}
	for _,test:=range tests {
		t.Run(test.name,func(t *testing.T) {
			if err:=state.SetRGB(test.r,test.g,test.b); err!=nil {t.Fatal(err)}
			c,m,y,k:=state.CurrentCMYKColor()
			got:=[4]float64{c,m,y,k}
			for i:=range got {if math.Abs(got[i]-test.want[i])>1e-12 {t.Fatalf("CurrentCMYKColor() = %v, want %v",got,test.want)}}
		})
	}
	var nilState *State
	if c,m,y,k:=nilState.CurrentCMYKColor(); c!=0 || m!=0 || y!=0 || k!=1 {
		t.Fatalf("nil CMYK = (%g,%g,%g,%g), want (0,0,0,1)",c,m,y,k)
	}
}

func TestSetCMYKAndCurrentCMYKColorReflectQuantizedFillColor(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		c, m, y, k float64
		want [4]float64
	}{
		{name: "mixed", c: 0.1, m: 0.2, y: 0.3, k: 0.1, want: [4]float64{0, 0.1111111111111111, 0.2222222222222222, 48.0/255}},
		{name: "cyan with black", c: 1, k: 0.25, want: [4]float64{1, 0, 0, 0.25}},
		{name: "process black", c: 0.4, m: 0.6, y: 0.2, k: 1, want: [4]float64{0, 0, 0, 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := state.SetCMYK(test.c, test.m, test.y, test.k); err != nil {
				t.Fatal(err)
			}
			c, m, y, k := state.CurrentCMYKColor()
			got := [4]float64{c, m, y, k}
			for i := range got {
				if math.Abs(got[i]-test.want[i]) > 1.0/255+1e-12 {
					t.Fatalf("CurrentCMYKColor() = %v, want approximately %v", got, test.want)
				}
			}
		})
	}
}

func TestGraphicsStateNestedSaveRestoreDepthAndLIFO(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("initial graphics state depth = %d; want 0", got)
	}

	if err := state.SetFillRGB(1, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	if got := state.GraphicsStateDepth(); got != 1 {
		t.Fatalf("depth after outer Save = %d; want 1", got)
	}
	if err := state.SetFillRGB(0, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	if got := state.GraphicsStateDepth(); got != 2 {
		t.Fatalf("depth after inner Save = %d; want 2", got)
	}
	if err := state.SetFillRGB(0, 1, 0); err != nil {
		t.Fatal(err)
	}

	if err := state.Restore(); err != nil {
		t.Fatalf("restore inner frame: %v", err)
	}
	if got := state.GraphicsStateDepth(); got != 1 {
		t.Fatalf("depth after inner Restore = %d; want 1", got)
	}
	if err := state.RectFill(1, 1, 2, 2); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("inner Restore did not reinstate outer blue fill: %+v", got)
	}

	if err := state.Restore(); err != nil {
		t.Fatalf("restore outer frame: %v", err)
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("depth after outer Restore = %d; want 0", got)
	}
	if err := state.RectFill(4, 1, 2, 2); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(4, 1); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("outer Restore did not reinstate base red fill: %+v", got)
	}
}

func TestGraphicsStateRestoreUnderflowLeavesStateUnchanged(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFillRGB(0, 1, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.SetLineWidth(3); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(5, 2); err != nil {
		t.Fatal(err)
	}
	pathBefore := state.Path()
	matrixBefore := state.CTM()
	depthBefore := state.GraphicsStateDepth()
	if err := state.Restore(); !errors.Is(err, ErrGraphicsStateStackUnderflow) {
		t.Fatalf("Restore on empty stack = %v; want ErrGraphicsStateStackUnderflow", err)
	}
	if got := state.GraphicsStateDepth(); got != depthBefore {
		t.Fatalf("depth after underflow = %d; want %d", got, depthBefore)
	}
	if got := state.CTM(); got != matrixBefore {
		t.Fatalf("CTM after underflow = %+v; want %+v", got, matrixBefore)
	}
	if got := state.Path(); !reflect.DeepEqual(got, pathBefore) {
		t.Fatalf("path after underflow = %#v; want %#v", got, pathBefore)
	}
	if err := state.RectFill(1, 4, 2, 2); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(1, 4); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("fill color after underflow = %+v; want opaque green", got)
	}
}

func TestGraphicsStateNestedRestoreRestoresClipAndFontEncoding(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	baseFont, err := NewFont("Times-Roman", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(baseFont); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}

	var encoding [256]string
	encoding['A'] = "Alpha"
	outerFont, err := NewFont("Helvetica", Matrix{A: 0.002, D: 0.002})
	if err != nil {
		t.Fatal(err)
	}
	outerFont = outerFont.WithEncoding(encoding)
	if err := state.SetFont(outerFont); err != nil {
		t.Fatal(err)
	}
	addRectPath := func(x, y, width, height float64) {
		t.Helper()
		points := []Point{{X: x, Y: y}, {X: x + width, Y: y}, {X: x + width, Y: y + height}, {X: x, Y: y + height}}
		for i, point := range points {
			if i == 0 {
				err = state.MoveTo(point.X, point.Y)
			} else {
				err = state.LineTo(point.X, point.Y)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := state.ClosePath(); err != nil {
			t.Fatal(err)
		}
	}
	addRectPath(1, 1, 6, 6)
	if err := state.Clip(); err != nil {
		t.Fatal(err)
	}
	state.NewPath()
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}

	innerFont, err := NewFont("Courier", Matrix{A: 0.003, D: 0.003})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(innerFont); err != nil {
		t.Fatal(err)
	}
	addRectPath(3, 3, 2, 2)
	if err := state.ClipEvenOdd(); err != nil {
		t.Fatal(err)
	}
	state.NewPath()

	if err := state.Restore(); err != nil {
		t.Fatalf("restore inner frame: %v", err)
	}
	if got, ok := state.CurrentFont(); !ok || got != outerFont {
		t.Fatalf("font after inner restore = %+v, selected=%v; want outer font and encoding", got, ok)
	}
	state.NewPath()
	if err := state.SetFillRGB(0, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.RectFill(0, 0, 12, 12); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(2, 2); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("outer clip interior = %+v; want blue", got)
	}
	if got := surface.RGBA().RGBAAt(8, 8); got.A != 0 {
		t.Fatalf("outer clip leaked outside saved region: %+v", got)
	}

	if err := state.Restore(); err != nil {
		t.Fatalf("restore base frame: %v", err)
	}
	if got, ok := state.CurrentFont(); !ok || got != baseFont {
		t.Fatalf("font after base restore = %+v, selected=%v; want base font", got, ok)
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("graphics state depth after both restores = %d; want 0", got)
	}
	if err := state.SetFillRGB(1, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.RectFill(0, 0, 12, 12); err != nil {
		t.Fatal(err)
	}
	if got := surface.RGBA().RGBAAt(8, 8); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("base clip after restore still constrained painting: %+v", got)
	}
}

func TestGraphicsStateSaveRestoreSnapshotsMutableDashAndFontData(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	inputDash := []float64{4, 2, 1}
	if err := state.SetDash(inputDash, 1.5); err != nil {
		t.Fatal(err)
	}
	inputDash[0] = 99
	inputDash[1] = 99
	if got, phase := state.Dash(); !reflect.DeepEqual(got, []float64{4, 2, 1}) || phase != 1.5 {
		t.Fatalf("SetDash retained caller-owned slice: %v phase %v", got, phase)
	}

	var encoding [256]string
	encoding['A'] = "Alpha"
	font, err := NewFont("Helvetica", Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	font = font.WithEncoding(encoding)
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	encoding['A'] = "Beta"
	font.Encoding['A'] = "Gamma"
	if got, ok := state.CurrentFont(); !ok || got.Encoding['A'] != "Alpha" {
		t.Fatalf("SetFont retained caller-owned encoding: selected=%v encoding=%q", ok, got.Encoding['A'])
	}

	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	returnedDash, _ := state.Dash()
	returnedDash[0] = 77
	returnedFont, _ := state.CurrentFont()
	returnedFont.Encoding['A'] = "Delta"

	if err := state.SetDash([]float64{8, 3}, 2); err != nil {
		t.Fatal(err)
	}
	changedFont, err := NewFont("Courier", Matrix{A: 0.002, D: 0.002})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(changedFont); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil {
		t.Fatal(err)
	}

	if got, phase := state.Dash(); !reflect.DeepEqual(got, []float64{4, 2, 1}) || phase != 1.5 {
		t.Fatalf("restored dash = %v phase %v; want original detached snapshot", got, phase)
	}
	if got, ok := state.CurrentFont(); !ok || got.Name != "Helvetica" || got.Encoding['A'] != "Alpha" {
		t.Fatalf("restored font = %+v selected=%v; want Helvetica with Alpha encoding", got, ok)
	}

	restoredDash, _ := state.Dash()
	restoredDash[0] = 123
	restoredFont, _ := state.CurrentFont()
	restoredFont.Encoding['A'] = "Mutated"
	if got, phase := state.Dash(); !reflect.DeepEqual(got, []float64{4, 2, 1}) || phase != 1.5 {
		t.Fatalf("mutating post-restore dash snapshot changed state: %v phase %v", got, phase)
	}
	if got, ok := state.CurrentFont(); !ok || got.Encoding['A'] != "Alpha" {
		t.Fatalf("mutating post-restore font snapshot changed state: %+v selected=%v", got, ok)
	}
}

func TestGraphicsStateNestedRestoreDeepCopiesClipPathGeometry(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	original := []ClipRegion{{
		Rule: ClipEvenOdd,
		Path: []Subpath{{
			Points: []Point{{X: 1, Y: 2}, {X: 3, Y: 4}, {X: 5, Y: 6}},
			Segments: []PathSegment{{
				Command: PathSegmentCubic,
				Control1: Point{X: 7, Y: 8},
				Control2: Point{X: 9, Y: 10},
				End: Point{X: 11, Y: 12},
			}},
			Closed: true,
		}},
	}}
	state.clipPaths = cloneClipPaths(original)
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}

	// Mutate every nested slice in the live state after the outer snapshot.
	state.clipPaths[0].Path[0].Points[0].X = 101
	state.clipPaths[0].Path[0].Segments[0].Control1.X = 102
	state.clipPaths[0].Path[0].Segments[0].Control2.Y = 103
	state.clipPaths[0].Path[0].Segments[0].End.X = 104
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}

	// Mutate the inner live state independently, then restore the inner frame.
	state.clipPaths[0].Path[0].Points[1].Y = 201
	state.clipPaths[0].Path[0].Segments[0].Control1.Y = 202
	if err := state.Restore(); err != nil {
		t.Fatalf("restore inner frame: %v", err)
	}
	outerExpected := cloneClipPaths(original)
	outerExpected[0].Path[0].Points[0].X = 101
	outerExpected[0].Path[0].Segments[0].Control1.X = 102
	outerExpected[0].Path[0].Segments[0].Control2.Y = 103
	outerExpected[0].Path[0].Segments[0].End.X = 104
	if !reflect.DeepEqual(state.clipPaths, outerExpected) {
		t.Fatalf("inner restore clip geometry = %#v; want outer snapshot %#v", state.clipPaths, outerExpected)
	}

	// The outer saved frame must still contain the original, unmutated geometry.
	savedOuter := state.stack[0].clipPaths
	if err := state.Restore(); err != nil {
		t.Fatalf("restore outer frame: %v", err)
	}
	if !reflect.DeepEqual(state.clipPaths, original) {
		t.Fatalf("outer restore clip geometry = %#v; want original %#v", state.clipPaths, original)
	}

	// Restore must clone from its saved frame, not expose the popped snapshot's backing arrays.
	savedOuter[0].Path[0].Points[0].Y = 301
	savedOuter[0].Path[0].Segments[0].Control1.X = 302
	savedOuter[0].Path[0].Segments[0].Control2.Y = 303
	savedOuter[0].Path[0].Segments[0].End.X = 304
	if !reflect.DeepEqual(state.clipPaths, original) {
		t.Fatalf("mutating popped snapshot changed restored clip geometry: %#v", state.clipPaths)
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("graphics state depth = %d; want 0", got)
	}
}

func TestRecordedOperationsRetainClipGeometryAfterLiveStateMutation(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	original := []ClipRegion{{
		Rule: ClipEvenOdd,
		Path: []Subpath{{
			Points: []Point{{X: 1, Y: 1}, {X: 7, Y: 1}, {X: 7, Y: 7}},
			Segments: []PathSegment{{
				Command: PathSegmentCubic,
				Control1: Point{X: 2, Y: 3},
				Control2: Point{X: 4, Y: 5},
				End: Point{X: 7, Y: 7},
			}},
			Closed: true,
		}},
	}}
	state.clipPaths = cloneClipPaths(original)

	font, err := NewFont("Courier", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := state.DrawImage(1, 1, 8, Identity(), []byte{0x80}); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(6, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(6, 6); err != nil {
		t.Fatal(err)
	}
	if err := state.Fill(); err != nil {
		t.Fatal(err)
	}

	if got := len(state.TextOperations()); got != 1 {
		t.Fatalf("text operation count = %d; want 1", got)
	}
	if got := len(state.ImageOperations()); got != 1 {
		t.Fatalf("image operation count = %d; want 1", got)
	}
	if got := len(state.Operations()); got != 1 {
		t.Fatalf("vector operation count = %d; want 1", got)
	}

	// Change all mutable levels in the live clip stack after all three
	// operation kinds have captured their paint-time clipping geometry.
	state.clipPaths[0].Rule = ClipNonZero
	state.clipPaths[0].Path[0].Points[0].X = 101
	state.clipPaths[0].Path[0].Segments[0].Control1.Y = 102
	state.clipPaths[0].Path[0].Segments[0].Control2.X = 103
	state.clipPaths[0].Path[0].Segments[0].End.Y = 104

	assertOriginal := func(name string, paths []ClipRegion) {
		t.Helper()
		if !reflect.DeepEqual(paths, original) {
			t.Errorf("%s captured clip = %#v; want immutable paint-time geometry %#v", name, paths, original)
		}
	}
	assertOriginal("vector", state.Operations()[0].ClipPaths)
	assertOriginal("text", state.TextOperations()[0].ClipPaths)
	assertOriginal("image", state.ImageOperations()[0].ClipPaths)
}

func TestMixedPaintOperationSequenceSurvivesResetAndAccessorReads(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Courier", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}

	paintVector := func(y float64) {
		t.Helper()
		if err := state.MoveTo(1, y); err != nil {
			t.Fatal(err)
		}
		if err := state.LineTo(6, y); err != nil {
			t.Fatal(err)
		}
		if err := state.Stroke(); err != nil {
			t.Fatal(err)
		}
	}
	paintVector(1) // sequence 0
	if err := state.MoveTo(1, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatal(err)
	} // sequence 1
	if err := state.DrawImage(1, 1, 8, Identity(), []byte{0x80}); err != nil {
		t.Fatal(err)
	} // sequence 2
	paintVector(3) // sequence 3

	assertSequence := func(phase string, wantPaint, wantText, wantImage []uint64) {
		t.Helper()
		paints, texts, images := state.Operations(), state.TextOperations(), state.ImageOperations()
		gotPaint := make([]uint64, len(paints))
		for i := range paints {
			gotPaint[i] = paints[i].Sequence
		}
		gotText := make([]uint64, len(texts))
		for i := range texts {
			gotText[i] = texts[i].Sequence
		}
		gotImage := make([]uint64, len(images))
		for i := range images {
			gotImage[i] = images[i].Sequence
		}
		if !reflect.DeepEqual(gotPaint, wantPaint) || !reflect.DeepEqual(gotText, wantText) || !reflect.DeepEqual(gotImage, wantImage) {
			t.Fatalf("%s operation sequences = vector %v, text %v, image %v; want %v, %v, %v",
				phase, gotPaint, gotText, gotImage, wantPaint, wantText, wantImage)
		}
	}
	assertSequence("before reset", []uint64{0, 3}, []uint64{1}, []uint64{2})

	// Reading each accessor repeatedly must not consume or renumber operations.
	_ = state.ImageOperations()
	_ = state.Operations()
	_ = state.TextOperations()
	assertSequence("after accessor reads", []uint64{0, 3}, []uint64{1}, []uint64{2})

	state.ResetPaintOperations()
	if len(state.Operations()) != 0 || len(state.TextOperations()) != 0 || len(state.ImageOperations()) != 0 {
		t.Fatal("reset did not clear every operation collection")
	}

	paintVector(4) // sequence 4; reset must not rewind the global counter
	if err := state.MoveTo(1, 5); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("B")); err != nil {
		t.Fatal(err)
	} // sequence 5
	if err := state.DrawImage(1, 1, 8, Identity(), []byte{0x40}); err != nil {
		t.Fatal(err)
	} // sequence 6
	assertSequence("after reset", []uint64{4}, []uint64{5}, []uint64{6})
}



func TestDrawImageInterpolationRespectsTranslatedCTM(t *testing.T) {
	surface, err := raster.NewSurface(6, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 1}); err != nil {
		t.Fatal(err)
	}
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel before translated image = %+v, want transparent", got)
	}
	want := []uint8{0, 64, 191, 255}
	for x, expected := range want {
		got := surface.RGBA().RGBAAt(x+1, 0)
		if got.R != expected || got.A != 255 {
			t.Errorf("translated interpolated pixel %d = %+v, want gray=%d alpha=255", x, got, expected)
		}
	}
	if got := surface.RGBA().RGBAAt(5, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after translated image = %+v, want transparent", got)
	}
}

func TestDrawImageInterpolationRespectsReflectedCTM(t *testing.T) {
	surface, err := raster.NewSurface(5, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	// Reflect the user-space x axis while translating the image into the
	// visible surface. Image samples must be interpolated in source space,
	// not in the reflected device-space direction.
	if err := state.SetCTM(Matrix{A: -1, D: 1, TX: 4}); err != nil {
		t.Fatal(err)
	}
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	want := []uint8{255, 191, 64, 0}
	for x, expected := range want {
		got := surface.RGBA().RGBAAt(x, 0)
		if got.R != expected || got.A != 255 {
			t.Errorf("reflected interpolated pixel %d = %+v, want gray=%d alpha=255", x, got, expected)
		}
	}
	if got := surface.RGBA().RGBAAt(4, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside reflected image = %+v, want transparent", got)
	}
}

func TestDrawImageInterpolationRespectsRotatedCTM(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	// Rotate the image counter-clockwise and translate it back into the
	// surface. The source samples must follow the inverse device transform.
	if err := state.SetCTM(Matrix{A: 0, B: 1, C: -1, D: 0, TX: 2}); err != nil {
		t.Fatal(err)
	}
	if err := state.DrawImageWithDecodeAndInterpolation(2, 2, 8, Identity(), []byte{0, 64, 191, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	want := [2][2]uint8{{191, 0}, {255, 64}}
	for y := range want {
		for x, expected := range want[y] {
			got := surface.RGBA().RGBAAt(x, y)
			if got.R != expected || got.G != expected || got.B != expected || got.A != 255 {
				t.Errorf("rotated interpolated pixel (%d,%d) = %+v, want gray=%d alpha=255", x, y, got, expected)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || !operations[0].Interpolate {
		t.Fatalf("rotated image operations = %+v, want one interpolated image", operations)
	}
}

func TestDrawImageInterpolationBlendsBothAxesAcrossScaledImage(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 2, D: 2}); err != nil {
		t.Fatal(err)
	}
	// Distinct corner values make both horizontal and vertical interpolation
	// observable in the rendered 4×4 result.
	if err := state.DrawImageWithDecodeAndInterpolation(2, 2, 8, Identity(), []byte{0, 100, 200, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	want := [4][4]uint8{
		{0, 25, 75, 100},
		{50, 72, 117, 139},
		{150, 167, 200, 216},
		{200, 214, 241, 255},
	}
	for y := range want {
		for x, expected := range want[y] {
			got := surface.RGBA().RGBAAt(x, y)
			if got.R != expected || got.G != expected || got.B != expected || got.A != 255 {
				t.Errorf("bilinear image pixel (%d,%d) = %+v, want gray=%d alpha=255", x, y, got, expected)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || !operations[0].Interpolate {
		t.Fatalf("scaled image operations = %+v, want one interpolated image", operations)
	}
}

func TestDrawImageInterpolationHonorsClipPath(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(1, 1); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	want := []color.RGBA{
		{},
		{R: 64, G: 64, B: 64, A: 255},
		{R: 191, G: 191, B: 191, A: 255},
		{},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("clipped interpolated pixel %d = %+v, want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || len(operations[0].ClipPaths) == 0 {
		t.Fatalf("image operation clip snapshot = %+v, want retained clip geometry", operations)
	}
}

func TestDrawImageInterpolationTracksSavedAndRestoredGraphicsState(t *testing.T) {
	surface, err := raster.NewSurface(8, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.Save(); err != nil { t.Fatal(err) }

	if err := state.MoveTo(1, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(1, 1); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	state.NewPath()
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}
	if err := state.Restore(); err != nil { t.Fatal(err) }

	if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 4}); err != nil { t.Fatal(err) }
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
		t.Fatal(err)
	}

	want := []color.RGBA{
		{}, {R: 64, G: 64, B: 64, A: 255}, {R: 191, G: 191, B: 191, A: 255}, {},
		{A: 255}, {R: 64, G: 64, B: 64, A: 255}, {R: 191, G: 191, B: 191, A: 255}, {R: 255, G: 255, B: 255, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("saved/restored interpolated pixel %d = %+v, want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 2 {
		t.Fatalf("image operation count = %d, want 2", len(operations))
	}
	if len(operations[0].ClipPaths) == 0 {
		t.Fatal("first image operation lost its saved clip snapshot")
	}
	if len(operations[1].ClipPaths) != 0 {
		t.Fatalf("second image operation inherited restored clip: %+v", operations[1].ClipPaths)
	}
	if !operations[0].Interpolate || !operations[1].Interpolate {
		t.Fatal("interpolation hint was not preserved across graphics-state restore")
	}
}

func TestDrawImageInterpolationPreservesNestedClipSnapshotsAcrossRestore(t *testing.T) {
	surface, err := raster.NewSurface(6, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	addClip := func(left, right float64) {
		t.Helper()
		if err := state.MoveTo(left, 0); err != nil { t.Fatal(err) }
		if err := state.LineTo(right, 0); err != nil { t.Fatal(err) }
		if err := state.LineTo(right, 1); err != nil { t.Fatal(err) }
		if err := state.LineTo(left, 1); err != nil { t.Fatal(err) }
		if err := state.ClosePath(); err != nil { t.Fatal(err) }
		if err := state.Clip(); err != nil { t.Fatal(err) }
		state.NewPath()
	}
	draw := func() {
		t.Helper()
		if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0, 255}, nil, true); err != nil {
			t.Fatal(err)
		}
	}

	if err := state.Save(); err != nil { t.Fatal(err) }
	addClip(0, 5)
	if err := state.Save(); err != nil { t.Fatal(err) }
	addClip(1, 4)
	draw()
	if err := state.Restore(); err != nil { t.Fatalf("restore inner clip: %v", err) }
	draw()
	if err := state.Restore(); err != nil { t.Fatalf("restore outer clip: %v", err) }
	draw()

	operations := state.ImageOperations()
	if len(operations) != 3 { t.Fatalf("image operation count = %d, want 3", len(operations)) }
	wantClipCounts := []int{2, 1, 0}
	for i, want := range wantClipCounts {
		if got := len(operations[i].ClipPaths); got != want {
			t.Errorf("image operation %d clip count = %d, want %d", i, got, want)
		}
		if !operations[i].Interpolate {
			t.Errorf("image operation %d lost Interpolate=true", i)
		}
	}
	if got := state.GraphicsStateDepth(); got != 0 {
		t.Fatalf("graphics-state depth after nested restores = %d, want 0", got)
	}
	if got := len(state.clipPaths); got != 0 {
		t.Fatalf("live clip count after outer restore = %d, want 0", got)
	}
}

func TestInterpolatedImageOperationSnapshotsAreFullyDetached(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(3, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 1); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	state.NewPath()

	matrix := Matrix{A: 0.5, D: 1, TX: 0.25}
	if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, matrix, []byte{0x20, 0xe0}, nil, true); err != nil {
		t.Fatal(err)
	}
	first := state.ImageOperations()
	if len(first) != 1 || first[0].Pixels == nil { t.Fatalf("image operations = %#v; want one pixel-backed operation", first) }
	if !first[0].Interpolate { t.Fatal("recorded image lost Interpolate=true") }
	if len(first[0].ClipPaths) != 1 { t.Fatalf("recorded clip count = %d, want 1", len(first[0].ClipPaths)) }

	first[0].Pixels.Pix[0] ^= 0xff
	first[0].Matrix = Matrix{A: 99, D: 99}
	first[0].Interpolate = false
	first[0].ClipPaths[0].Rule = ClipEvenOdd
	first[0].ClipPaths[0].Path[0].Points[0] = Point{X: 88, Y: 89}

	second := state.ImageOperations()
	if len(second) != 1 || second[0].Pixels == nil { t.Fatalf("second image operations = %#v; want one pixel-backed operation", second) }
	if got := second[0].Pixels.Pix[0]; got == first[0].Pixels.Pix[0] {
		t.Fatalf("stored image pixels were modified through returned snapshot: got first byte %#02x", got)
	}
	expectedMatrix := Matrix{A: 2, D: 1, TX: -0.5}
	if second[0].Matrix != expectedMatrix { t.Fatalf("stored image matrix = %+v, want device-to-image matrix %+v", second[0].Matrix, expectedMatrix) }
	if !second[0].Interpolate { t.Fatal("stored Interpolate flag changed through returned snapshot") }
	if len(second[0].ClipPaths) != 1 || second[0].ClipPaths[0].Rule != ClipNonZero {
		t.Fatalf("stored clip snapshot changed through returned snapshot: %#v", second[0].ClipPaths)
	}
	if got, want := second[0].ClipPaths[0].Path[0].Points[0], (Point{X: 0, Y: 0}); got != want {
		t.Fatalf("stored clip point = %+v, want %+v", got, want)
	}
}

func TestResetPaintOperationsPreservesInterpolatedImageGraphicsState(t *testing.T) {
	surface, err := raster.NewSurface(6, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	ctm := Matrix{A: 1, D: 1, TX: 1}
	if err := state.SetCTM(ctm); err != nil { t.Fatal(err) }
	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(4, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(4, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 1); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Clip(); err != nil { t.Fatal(err) }
	state.NewPath()

	draw := func() {
		t.Helper()
		if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, []byte{0x20, 0xe0}, nil, true); err != nil {
			t.Fatal(err)
		}
	}
	draw()
	before := state.ImageOperations()
	if len(before) != 1 { t.Fatalf("initial image operation count = %d, want 1", len(before)) }
	firstSequence := before[0].Sequence
	if !before[0].Interpolate || len(before[0].ClipPaths) != 1 {
		t.Fatalf("initial image snapshot lost interpolation or clip: %+v", before[0])
	}

	state.ResetPaintOperations()
	if got := state.ImageOperations(); len(got) != 0 { t.Fatalf("image operations after reset = %d, want 0", len(got)) }
	if got := state.CTM(); got != ctm { t.Fatalf("CTM after reset = %+v, want %+v", got, ctm) }
	if got := len(state.clipPaths); got != 1 { t.Fatalf("live clip count after reset = %d, want 1", got) }

	draw()
	after := state.ImageOperations()
	if len(after) != 1 { t.Fatalf("image operation count after reset and redraw = %d, want 1", len(after)) }
	if got, want := after[0].Sequence, firstSequence+1; got != want {
		t.Fatalf("image sequence after reset = %d, want %d", got, want)
	}
	if !after[0].Interpolate { t.Fatal("redrawn image lost Interpolate=true") }
	if len(after[0].ClipPaths) != 1 { t.Fatalf("redrawn image clip count = %d, want 1", len(after[0].ClipPaths)) }
}

func TestResetPaintOperationsKeepsPreviouslyReturnedImageSnapshotStable(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	draw := func(samples []byte) {
		t.Helper()
		if err := state.DrawImageWithDecodeAndInterpolation(2, 1, 8, Matrix{A: 0.5, D: 1}, samples, nil, true); err != nil {
			t.Fatal(err)
		}
	}
	draw([]byte{0x20, 0xe0})
	held := state.ImageOperations()
	if len(held) != 1 || held[0].Pixels == nil { t.Fatalf("held snapshots = %#v; want one pixel-backed operation", held) }
	heldPixels := append([]byte(nil), held[0].Pixels.Pix...)
	heldMatrix := held[0].Matrix
	heldSequence := held[0].Sequence
	if !held[0].Interpolate { t.Fatal("held snapshot lost Interpolate=true") }

	state.ResetPaintOperations()
	draw([]byte{0x90, 0x40})
	current := state.ImageOperations()
	if len(current) != 1 || current[0].Pixels == nil { t.Fatalf("current snapshots = %#v; want one pixel-backed operation", current) }
	if current[0].Sequence != heldSequence+1 {
		t.Fatalf("new operation sequence = %d, want %d", current[0].Sequence, heldSequence+1)
	}
	if !bytes.Equal(held[0].Pixels.Pix, heldPixels) {
		t.Fatalf("held pixel snapshot changed after reset and redraw: got %v, want %v", held[0].Pixels.Pix, heldPixels)
	}
	if held[0].Matrix != heldMatrix || !held[0].Interpolate {
		t.Fatalf("held image metadata changed after reset and redraw: matrix=%+v interpolate=%t", held[0].Matrix, held[0].Interpolate)
	}
	if bytes.Equal(current[0].Pixels.Pix, heldPixels) {
		t.Fatal("new image operation unexpectedly reused the previous image pixel snapshot")
	}
}

func TestInterpolateImageSampleClampsEdgesAndBlendsBothAxes(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))
	pixels.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	pixels.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	pixels.SetRGBA(0, 1, color.RGBA{B: 255, A: 255})
	pixels.SetRGBA(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	tests := []struct {
		name string
		x, y float64
		want color.RGBA
	}{
		{name: "top-left edge clamp", x: 0, y: 0, want: color.RGBA{R: 255, A: 255}},
		{name: "top-right edge clamp", x: 2, y: 0, want: color.RGBA{G: 255, A: 255}},
		{name: "bottom-left edge clamp", x: 0, y: 2, want: color.RGBA{B: 255, A: 255}},
		{name: "bottom-right edge clamp", x: 2, y: 2, want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "top edge midpoint", x: 1, y: 0.5, want: color.RGBA{R: 128, G: 128, A: 255}},
		{name: "left edge midpoint", x: 0.5, y: 1, want: color.RGBA{R: 128, B: 128, A: 255}},
		{name: "four sample center", x: 1, y: 1, want: color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{name: "bottom edge midpoint", x: 1, y: 1.5, want: color.RGBA{R: 128, G: 128, B: 255, A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := interpolateImageSample(pixels, test.x, test.y); got != test.want {
				t.Fatalf("interpolateImageSample(%v, %v) = %+v, want %+v", test.x, test.y, got, test.want)
			}
		})
	}
}

func TestInterpolateImageSamplePreservesPremultipliedAlphaForNonZeroBounds(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(7, 11, 9, 12))
	pixels.SetRGBA(7, 11, color.RGBA{A: 0})
	pixels.SetRGBA(8, 11, color.RGBA{B: 255, A: 255})

	got := interpolateImageSample(pixels, 1, 0.5)
	want := color.RGBA{B: 128, A: 128}
	if got != want {
		t.Fatalf("interpolated transparent-to-blue sample = %+v, want premultiplied %+v", got, want)
	}
}

// TestDeviceNImageDecodeRejectsMalformedDecodePairsAtomically verifies that
// DeviceN image decoding applies the same finite, correctly-sized Decode
// validation as ordinary image channels before invoking the tint transform.
func TestDeviceNImageDecodeRejectsMalformedDecodePairsAtomically(t *testing.T) {
	tests := []struct {
		name   string
		decode []float64
	}{
		{name: "wrong component count", decode: []float64{0, 1, 0, 1}},
		{name: "NaN low endpoint", decode: []float64{math.NaN(), 1}},
		{name: "positive infinity high endpoint", decode: []float64{0, math.Inf(1)}},
		{name: "negative infinity low endpoint", decode: []float64{math.Inf(-1), 1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}

			transformCalls := 0
			descriptor := DeviceNColorSpace{
				Colorants: []string{"Red"},
				Alternate: DeviceNAlternateRGB,
				TintTransform: func(tints []float64) ([]float64, error) {
					transformCalls++
					return []float64{tints[0], 0, 0}, nil
				},
			}
			err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
				1, 1, 8, Identity(), []byte{0x80}, test.decode, false, descriptor,
			)
			if !errors.Is(err, ErrInvalidImageDecode) {
				t.Fatalf("DeviceN Decode %v error = %v; want ErrInvalidImageDecode", test.decode, err)
			}
			if transformCalls != 0 {
				t.Fatalf("TintTransform calls = %d; want 0 for invalid Decode", transformCalls)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid Decode recorded %d image operations; want none", got)
			}
		})
	}
}


// TestImageDecodeSupportsReversedAndDegenerateIntervalsAcrossDeviceNAndGray
// verifies valid Decode pairs that reverse or collapse the component range.
func TestImageDecodeSupportsReversedAndDegenerateIntervalsAcrossDeviceNAndGray(t *testing.T) {
	tests := []struct {
		name   string
		decode []float64
		want   []uint8
	}{
		{name: "reversed", decode: []float64{1, 0}, want: []uint8{255, 170, 85, 0}},
		{name: "equal endpoints", decode: []float64{0.5, 0.5}, want: []uint8{128, 128, 128, 128}},
	}

	for _, test := range tests {
		for _, deviceN := range []bool{false, true} {
			name := "gray"
			if deviceN {
				name = "DeviceN"
			}
			t.Run(test.name+"/"+name, func(t *testing.T) {
				surface, err := raster.NewSurface(4, 1)
				if err != nil {
					t.Fatal(err)
				}
				state, err := NewState(surface)
				if err != nil {
					t.Fatal(err)
				}
				data := []byte{0x1b} // Four packed 2-bit samples: 0, 1, 2, 3.
				if deviceN {
					descriptor := DeviceNColorSpace{
						Colorants: []string{"Red"},
						Alternate: DeviceNAlternateRGB,
						TintTransform: func(tints []float64) ([]float64, error) {
							return []float64{tints[0], 0, 0}, nil
						},
					}
					err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(4, 1, 2, Identity(), data, test.decode, false, descriptor)
				} else {
					err = state.DrawImageWithDecode(4, 1, 2, Identity(), data, test.decode)
				}
				if err != nil {
					t.Fatalf("draw image with Decode %v: %v", test.decode, err)
				}
				for x, component := range test.want {
					want := color.RGBA{R: component, G: component, B: component, A: 255}
					if deviceN {
						want = color.RGBA{R: component, A: 255}
					}
					if got := surface.RGBA().RGBAAt(x, 0); got != want {
						t.Errorf("pixel %d = %+v, want %+v", x, got, want)
					}
				}
			})
		}
	}
}


// TestImageDecodeFractionalIntervalsQuantizeConsistently checks exact rational
// Decode intervals through both the ordinary Gray and DeviceN paths.
func TestImageDecodeFractionalIntervalsQuantizeConsistently(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			samples := make([]int, maxSample+1)
			for sample := range samples { samples[sample] = sample }
			data := make([]byte, (len(samples)*bits+7)/8)
			for i, sample := range samples {
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<uint(bits-1-bit)) == 0 { continue }
					offset := i*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
			}
			for _, mapping := range []struct {
				name string
				decode []float64
				reversed bool
			}{
				{name: "fractional", decode: []float64{0.1, 0.9}},
				{name: "fractional-reversed", decode: []float64{0.9, 0.1}, reversed: true},
			} {
				t.Run(mapping.name, func(t *testing.T) {
					for _, deviceN := range []bool{false, true} {
						mode := "gray"
						if deviceN { mode = "devicen" }
						t.Run(mode, func(t *testing.T) {
							surface, err := raster.NewSurface(len(samples), 1)
							if err != nil { t.Fatal(err) }
							state, err := NewState(surface)
							if err != nil { t.Fatal(err) }
							if deviceN {
								descriptor := DeviceNColorSpace{
									Colorants: []string{"Red"},
									Alternate: DeviceNAlternateRGB,
									TintTransform: func(tints []float64) ([]float64, error) {
										return []float64{tints[0], 0, 0}, nil
									},
								}
								err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(len(samples), 1, bits, Identity(), data, mapping.decode, false, descriptor)
							} else {
								err = state.DrawImageWithDecode(len(samples), 1, bits, Identity(), data, mapping.decode)
							}
							if err != nil { t.Fatal(err) }
							for x, sample := range samples {
								decodedNumerator := maxSample + 8*sample
								if mapping.reversed { decodedNumerator = 9*maxSample - 8*sample }
								numerator := 255 * decodedNumerator
								denominator := 10 * maxSample
								want := uint8((2*numerator + denominator) / (2*denominator))
								expected := color.RGBA{R: want, G: want, B: want, A: 255}
								if deviceN { expected = color.RGBA{R: want, A: 255} }
								if got := surface.RGBA().RGBAAt(x, 0); got != expected {
									t.Errorf("sample %d/%d with %s Decode = %+v; want %+v", sample, maxSample, mapping.name, got, expected)
								}
							}
						})
					}
				})
			}
		})
	}
}

// TestDeviceNImageDecodeFractionalCMYKAlternateQuantization verifies that
// the image-local half-step correction follows the inverse CMYK-to-RGB
// mapping for every packed sample at each supported component depth.
func TestDeviceNImageDecodeFractionalCMYKAlternateQuantization(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			samples := make([]int, maxSample+1)
			data := make([]byte, (len(samples)*bits+7)/8)
			for i := range samples {
				samples[i] = i
				for bit := 0; bit < bits; bit++ {
					if i&(1<<uint(bits-1-bit)) == 0 { continue }
					offset := i*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
			}
			for _, mapping := range []struct {
				name string
				decode []float64
				reversed bool
			}{
				{name: "fractional", decode: []float64{0.1, 0.9}},
				{name: "fractional-reversed", decode: []float64{0.9, 0.1}, reversed: true},
			} {
				t.Run(mapping.name, func(t *testing.T) {
					surface, err := raster.NewSurface(len(samples), 1)
					if err != nil { t.Fatal(err) }
					state, err := NewState(surface)
					if err != nil { t.Fatal(err) }
					descriptor := DeviceNColorSpace{
						Colorants: []string{"Process"},
						Alternate: DeviceNAlternateCMYK,
						TintTransform: func(tints []float64) ([]float64, error) {
							return []float64{tints[0], tints[0], tints[0], 0}, nil
						},
					}
					if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(len(samples), 1, bits, Identity(), data, mapping.decode, false, descriptor); err != nil {
						t.Fatal(err)
					}
					for x, sample := range samples {
						decodedNumerator := maxSample + 8*sample
						if mapping.reversed { decodedNumerator = 9*maxSample - 8*sample }
						// The transform emits C=M=Y=Decode(sample), K=0,
						// so each final RGB component is 1-Decode(sample).
						numerator := 255 * (10*maxSample - decodedNumerator)
						denominator := 10 * maxSample
						want := uint8((2*numerator + denominator) / (2 * denominator))
						expected := color.RGBA{R: want, G: want, B: want, A: 255}
						if got := surface.RGBA().RGBAAt(x, 0); got != expected {
							t.Errorf("sample %d/%d with %s Decode = %+v; want %+v", sample, maxSample, mapping.name, got, expected)
						}
					}
				})
			}
		})
	}
}

// TestImageDecodeQuantizationAcrossSupportedSampleDepths verifies that
// identity and reversed Decode mappings quantize packed samples consistently
// at every supported bits-per-component depth.
func TestImageDecodeQuantizationAcrossSupportedSampleDepths(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			// Exercise every packed sample value so all output rounding
			// boundaries are covered at each supported component depth.
			samples := make([]int, maxSample+1)
			for sample := range samples {
				samples[sample] = sample
			}
			data := make([]byte, (len(samples)*bits+7)/8)
			for i, sample := range samples {
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<uint(bits-1-bit)) == 0 { continue }
					offset := i*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
			}
			for _, mapping := range []struct {
				name string
				decode []float64
				reverse bool
			}{
				{name:"identity", decode:[]float64{0, 1}},
				{name:"reversed", decode:[]float64{1, 0}, reverse:true},
			} {
				t.Run(mapping.name, func(t *testing.T) {
					for _, deviceN := range []bool{false, true} {
						mode := "gray"
						if deviceN { mode = "devicen" }
						t.Run(mode, func(t *testing.T) {
							surface, err := raster.NewSurface(len(samples), 1)
							if err != nil { t.Fatal(err) }
							state, err := NewState(surface)
							if err != nil { t.Fatal(err) }
							if deviceN {
								descriptor := DeviceNColorSpace{
									Colorants: []string{"Red"},
									Alternate: DeviceNAlternateRGB,
									TintTransform: func(tints []float64) ([]float64, error) {
										return []float64{tints[0], 0, 0}, nil
									},
								}
								err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(len(samples), 1, bits, Identity(), data, mapping.decode, false, descriptor)
							} else {
								err = state.DrawImageWithDecode(len(samples), 1, bits, Identity(), data, mapping.decode)
							}
							if err != nil { t.Fatal(err) }
							for x, sample := range samples {
								decodedSample := sample
								if mapping.reverse { decodedSample = maxSample - sample }
								want := uint8((decodedSample*255 + maxSample/2) / maxSample)
								expected := color.RGBA{R:want, G:want, B:want, A:255}
								if deviceN { expected = color.RGBA{R:want, A:255} }
								if got := surface.RGBA().RGBAAt(x, 0); got != expected {
									t.Errorf("sample %d/%d with %s Decode = %+v; want %+v", sample, maxSample, mapping.name, got, expected)
								}
							}
						})
					}
				})
			}
		})
	}
}

// TestDeviceNImageDecodeFractionalGrayAlternateQuantization verifies that
// DeviceN Gray alternates use the same exact half-step rounding as image Decode.
func TestDeviceNImageDecodeFractionalGrayAlternateQuantization(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			samples := make([]int, maxSample+1)
			data := make([]byte, (len(samples)*bits+7)/8)
			for i := range samples {
				samples[i] = i
				for bit := 0; bit < bits; bit++ {
					if i&(1<<uint(bits-1-bit)) == 0 {
						continue
					}
					offset := i*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
			}
			for _, mapping := range []struct {
				name string
				decode []float64
				reversed bool
			}{
				{name: "fractional", decode: []float64{0.1, 0.9}},
				{name: "fractional-reversed", decode: []float64{0.9, 0.1}, reversed: true},
			} {
				t.Run(mapping.name, func(t *testing.T) {
					surface, err := raster.NewSurface(len(samples), 1)
					if err != nil {
						t.Fatal(err)
					}
					state, err := NewState(surface)
					if err != nil {
						t.Fatal(err)
					}
					descriptor := DeviceNColorSpace{
						Colorants: []string{"Gray"},
						Alternate: DeviceNAlternateGray,
						TintTransform: func(tints []float64) ([]float64, error) {
							return []float64{tints[0]}, nil
						},
					}
					if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(len(samples), 1, bits, Identity(), data, mapping.decode, false, descriptor); err != nil {
						t.Fatal(err)
					}
					for x, sample := range samples {
						decodedNumerator := maxSample + 8*sample
						if mapping.reversed {
							decodedNumerator = 9*maxSample - 8*sample
						}
						numerator := 255 * decodedNumerator
						denominator := 10 * maxSample
						want := uint8((2*numerator + denominator) / (2 * denominator))
						expected := color.RGBA{R: want, G: want, B: want, A: 255}
						if got := surface.RGBA().RGBAAt(x, 0); got != expected {
							t.Errorf("sample %d/%d with %s Decode = %+v; want %+v", sample, maxSample, mapping.name, got, expected)
						}
					}
				})
			}
		})
	}
}


// TestDeviceNImageDecodeQuantizationAcrossFractionalIntervals broadens the
// exact-rational Decode matrix beyond tenths. It checks every packed sample
// depth and verifies Gray, RGB, and CMYK alternates use the same half-up
// quantization at fractional and reversed Decode endpoints.
func TestDeviceNImageDecodeQuantizationAcrossFractionalIntervals(t *testing.T) {
	mappings := []struct {
		name       string
		low, high int
	}{
		{name: "05-to-95", low: 1, high: 19},
		{name: "15-to-85", low: 3, high: 17},
		{name: "95-to-05", low: 19, high: 1},
		{name: "85-to-15", low: 17, high: 3},
	}
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			data := make([]byte, ((maxSample+1)*bits+7)/8)
			for sample := 0; sample <= maxSample; sample++ {
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<uint(bits-1-bit)) == 0 {
						continue
					}
					offset := sample*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
			}
			for _, mapping := range mappings {
				t.Run(mapping.name, func(t *testing.T) {
					for _, alternate := range []DeviceNAlternateSpace{
						DeviceNAlternateGray, DeviceNAlternateRGB, DeviceNAlternateCMYK,
					} {
						name := map[DeviceNAlternateSpace]string{
							DeviceNAlternateGray: "gray",
							DeviceNAlternateRGB:  "rgb",
							DeviceNAlternateCMYK: "cmyk",
						}[alternate]
						t.Run(name, func(t *testing.T) {
							surface, err := raster.NewSurface(maxSample+1, 1)
							if err != nil {
								t.Fatal(err)
							}
							state, err := NewState(surface)
							if err != nil {
								t.Fatal(err)
							}
							transform := func(tints []float64) ([]float64, error) {
								value := tints[0]
								switch alternate {
								case DeviceNAlternateGray:
									return []float64{value}, nil
								case DeviceNAlternateRGB:
									return []float64{value, value, value}, nil
								default:
									return []float64{value, value, value, 0}, nil
								}
							}
							descriptor := DeviceNColorSpace{
								Colorants: []string{"Process"},
								Alternate: alternate,
								TintTransform: transform,
							}
							decode := []float64{
								float64(mapping.low) / 20,
								float64(mapping.high) / 20,
							}
							if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
								maxSample+1, 1, bits, Identity(), data, decode, false, descriptor,
							); err != nil {
								t.Fatalf("draw DeviceN image: %v", err)
							}
							for sample := 0; sample <= maxSample; sample++ {
								numerator := mapping.low*(maxSample-sample) + mapping.high*sample
								denominator := 20 * maxSample
								if alternate == DeviceNAlternateCMYK {
									numerator = denominator - numerator
								}
								channel := uint8((2*255*numerator + denominator) / (2 * denominator))
								expected := color.RGBA{R: channel, G: channel, B: channel, A: 255}
								if alternate == DeviceNAlternateGray {
									expected = color.RGBA{R: channel, G: channel, B: channel, A: 255}
								}
								if got := surface.RGBA().RGBAAt(sample, 0); got != expected {
									t.Errorf("sample %d/%d (%s, %s) = %+v; want %+v",
										sample, maxSample, mapping.name, name, got, expected)
								}
							}
						})
					}
				})
			}
		})
	}
}

func TestRLineToUsesCurrentPointAndLinearTransform(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(Matrix{A: 2, B: 0, C: 0, D: 3, TX: 10, TY: 20}); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 2); err != nil {
		t.Fatal(err)
	}
	if err := state.RLineTo(4, 5); err != nil {
		t.Fatal(err)
	}
	path := state.Path()
	if len(path) != 1 || len(path[0].Points) != 2 || len(path[0].Segments) != 1 {
		t.Fatalf("relative line path = %+v; want one subpath with two points and one segment", path)
	}
	if got, want := path[0].Points[1], (Point{X: 20, Y: 41}); got != want {
		t.Fatalf("relative line endpoint = %+v; want %+v", got, want)
	}
	if got, want := path[0].Segments[0].End, (Point{X: 20, Y: 41}); got != want {
		t.Fatalf("relative line segment endpoint = %+v; want %+v", got, want)
	}
}

func TestRLineToRejectsMissingCurrentPointAndInvalidNumbers(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.RLineTo(1, 2); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("RLineTo without current point = %v; want %v", err, ErrNoCurrentPoint)
	}
	if err := state.MoveTo(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.RLineTo(math.Inf(1), 0); !errors.Is(err, ErrInvalidNumber) {
		t.Fatalf("RLineTo with infinite displacement = %v; want %v", err, ErrInvalidNumber)
	}
	if got := len(state.Path()[0].Points); got != 1 {
		t.Fatalf("failed relative line changed path point count to %d; want 1", got)
	}
}
