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

// TestColorImageOperatorPlanar12BitProcedureMultiChunkNearCompletePlaneEOF
// verifies cleanup when a planar 12-bit source yields five of its six required
// bytes across multiple procedure calls and then reaches EOF.
func TestColorImageOperatorPlanar12BitProcedureMultiChunkNearCompletePlaneEOF(t *testing.T) {
	procedure := func(counter string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <ffff> } {" +
			counter + " 1 eq { /" + counter + " 2 def <ffffff> } { () } ifelse" +
			"} ifelse }"
	}
	cases := []struct {
		name   string
		source string
	}{
		{
			name: "red component",
			source: "2 2 12 [1 0 0 1 0 0] " + procedure("redCount") +
				" <000000000000> <000000000000> true 3 colorimage",
		},
		{
			name: "green component",
			source: "2 2 12 [1 0 0 1 0 0] <000000000000> " +
				procedure("greenCount") + " <000000000000> true 3 colorimage",
		},
		{
			name: "blue component",
			source: "2 2 12 [1 0 0 1 0 0] <000000000000> <000000000000> " +
				procedure("blueCount") + " true 3 colorimage",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := parser.ParseSource([]byte(tc.source))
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
			context, err := NewExecutionContext(32, 16, 256)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
				t.Fatalf("execute near-complete 12-bit %s plane = %v; want ErrRangeCheck", tc.name, err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after near-complete 12-bit %s plane = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after near-complete 12-bit %s plane = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after near-complete 12-bit %s plane = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after near-complete 12-bit %s plane = %d; want 0", tc.name, len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after near-complete 12-bit %s plane = %+v; want unchanged transparent pixel", x, y, tc.name, got)
					}
				}
			}
		})
	}
}
