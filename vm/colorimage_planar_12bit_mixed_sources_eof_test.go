package vm

import (
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows
// verifies every non-empty mixture of string and procedure-backed planes keeps
// only the complete common rows when procedure sources end mid-row.
func TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows(t *testing.T) {
	names := [3]string{"red", "green", "blue"}
	for mask := 1; mask < 7; mask++ {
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
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute mixed planar 12-bit sources (mask %03b): %v", mask, err)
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
			want := color.RGBA{R: 255, G: 255, B: 255, A: 255}
			for x := 0; x < 2; x++ {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
					t.Errorf("snapshot first-row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
				if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
					t.Errorf("snapshot incomplete-row pixel (%d,1) = %+v; want transparent", x, got)
				}
				if got := surface.RGBA().RGBAAt(x, 0); got != want {
					t.Errorf("surface first-row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
				if got := surface.RGBA().RGBAAt(x, 1); got != (color.RGBA{}) {
					t.Errorf("surface incomplete-row pixel (%d,1) = %+v; want transparent", x, got)
				}
			}
		})
	}

	t.Run("all-procedure-uneven-chunks-partial-row-eof", testColorImageOperatorPlanar12BitAllProcedureSourcesUnevenChunkPartialRowEOF)
}
