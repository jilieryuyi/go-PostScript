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

// TestColorImageOperatorPlanar12BitProcedureNonStringAfterPartialChunkRestoresStacks
// verifies that a planar 12-bit source rejects a non-string continuation result
// after buffering a partial component plane, without painting or leaking stacks.
func TestColorImageOperatorPlanar12BitProcedureNonStringAfterPartialChunkRestoresStacks(t *testing.T) {
	procedure := func(counter string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <ffff> } { 42 } ifelse }"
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
			if err := interpreter.Execute(program); !errors.Is(err, ErrTypeCheck) {
				t.Fatalf("execute planar 12-bit %s source returning a non-string chunk = %v; want ErrTypeCheck", tc.name, err)
			}
			if got := executionContext.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after non-string %s chunk = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after non-string %s chunk = %d; want 0", tc.name, got)
			}
			if executionContext.ExecutionStack != nil {
				t.Fatalf("context execution stack after non-string %s chunk = %p; want restored nil entry stack", tc.name, executionContext.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after non-string %s chunk = %d; want 0", tc.name, len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after non-string %s chunk = %+v; want unchanged transparent pixel", x, y, tc.name, got)
					}
				}
			}
		})
	}
}

 
// TestColorImageOperatorPlanar12BitProcedureExecutionErrorAfterPartialChunkRestoresStacks
// verifies that an execution error after a partial planar 12-bit chunk does not
// paint the incomplete image or leak temporary interpreter state.
func TestColorImageOperatorPlanar12BitProcedureExecutionErrorAfterPartialChunkRestoresStacks(t *testing.T) {
	procedure := func(counter string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <ffff> } { 42 missingImageSourceName } ifelse }"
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
			if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
				t.Fatalf("execute planar 12-bit %s source with an execution error after a partial chunk = %v; want ErrUndefinedName", tc.name, err)
			}
			if got := executionContext.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after %s execution error = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after %s execution error = %d; want 0", tc.name, got)
			}
			if executionContext.ExecutionStack != nil {
				t.Fatalf("context execution stack after %s execution error = %p; want restored nil entry stack", tc.name, executionContext.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after %s execution error = %d; want 0", tc.name, len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after %s execution error = %+v; want unchanged transparent pixel", x, y, tc.name, got)
					}
				}
			}
		})
	}
}
