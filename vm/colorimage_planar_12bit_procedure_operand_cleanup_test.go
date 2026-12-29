package vm

import (
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorPlanar12BitProcedureChunksDiscardTemporaryOperands
// verifies that every procedure invocation may leave temporary operands below
// its returned string without leaking them into later component-source calls.
func TestColorImageOperatorPlanar12BitProcedureChunksDiscardTemporaryOperands(t *testing.T) {
	procedure := func(counter string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def 99 <ffff> } { 100 <ffffffff> } ifelse }"
	}
	source := "2 2 12 [1 0 0 1 0 0] " +
		procedure("redCount") + " " +
		procedure("greenCount") + " " +
		procedure("blueCount") + " true 3 colorimage"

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
		t.Fatalf("execute planar 12-bit sources with temporary operands = %v", err)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after planar source completion = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after planar source completion = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after planar source completion = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 1 {
		t.Fatalf("image operations after planar source completion = %d; want 1", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
				t.Errorf("pixel (%d,%d) after planar source completion = %+v; want opaque white", x, y, got)
			}
		}
	}
}
