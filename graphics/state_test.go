package graphics

import (
	"errors"
	"image/color"
	"math"
	"testing"

	"github.com/jilieryuyi/go-PostScript/raster"
)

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
