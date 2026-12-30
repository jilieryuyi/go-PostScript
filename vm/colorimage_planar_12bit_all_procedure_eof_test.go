package vm

import (
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorPlanar12BitAllProcedureSourcesUnevenChunkPartialRowEOF
// verifies independently chunked procedure-backed planes retain their shared
// complete row and discard a partial trailing row when all sources reach EOF.
func TestColorImageOperatorPlanar12BitAllProcedureSourcesUnevenChunkPartialRowEOF(t *testing.T) {
	procedure := func(name, chunks string) string {
		return "/" + name + "Chunks [ " + chunks + " ] def /" + name +
			"Index 0 def { " + name + "Chunks " + name + "Index get /" +
			name + "Index " + name + "Index 1 add def }"
	}
	source := "2 2 12 [1 0 0 1 0 0] " +
		procedure("red", "<ff> <ff> <ff80> <>") + " " +
		procedure("green", "<ffff> <ff80> <>") + " " +
		procedure("blue", "<ffffff80> <>") +
		" true 3 colorimage"

	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := executionContext.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(executionContext, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute all-procedure planar 12-bit sources with uneven chunks: %v", err)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Errorf("operand stack = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Errorf("interpreter execution stack = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Errorf("context execution stack = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for x := 0; x < 2; x++ {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != white {
			t.Errorf("snapshot complete-row pixel (%d,0) = %+v; want %+v", x, got, white)
		}
		if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("snapshot partial-row pixel (%d,1) = %+v; want transparent", x, got)
		}
		if got := surface.RGBA().RGBAAt(x, 0); got != white {
			t.Errorf("surface complete-row pixel (%d,0) = %+v; want %+v", x, got, white)
		}
		if got := surface.RGBA().RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("surface partial-row pixel (%d,1) = %+v; want transparent", x, got)
		}
	}
}
