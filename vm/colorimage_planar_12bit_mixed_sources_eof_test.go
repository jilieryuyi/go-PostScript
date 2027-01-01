package vm

import (
	"errors"
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorPlanar12BitMixedSourcesRejectPartialPlaneEOF verifies
// that every mixture containing a procedure-backed plane rejects a truncated
// planar component instead of drawing misaligned component data.
func TestColorImageOperatorPlanar12BitMixedSourcesRejectPartialPlaneEOF(t *testing.T) {
	names := [3]string{"red", "green", "blue"}
	for mask := 1; mask < 8; mask++ {
		t.Run("procedure-mask-"+string(rune('0'+mask)), func(t *testing.T) {
			planes := make([]string, 3)
			for channel, name := range names {
				if mask&(1<<channel) == 0 {
					planes[channel] = "<ffffffffffff>"
					continue
				}
				planes[channel] = "/" + name + "Sent false def {" +
					name + "Sent { <> } { /" + name + "Sent true def <ffffff80> } ifelse }"
			}
			source := "2 2 12 [1 0 0 1 0 0] " +
				planes[0] + " " + planes[1] + " " + planes[2] +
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
			if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
				t.Fatalf("execute mixed planar 12-bit sources (mask %03b): %v; want ErrRangeCheck", mask, err)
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
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Errorf("image operations = %d; want 0 for a rejected partial plane", len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) = %+v; want unchanged transparent pixel", x, y, got)
					}
				}
			}
		})
	}
}
