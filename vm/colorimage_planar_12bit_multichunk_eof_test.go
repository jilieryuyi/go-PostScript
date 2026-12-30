package vm

import (
	"image/color"
	"strconv"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorPlanar12BitProcedureMultiChunkNearCompletePlaneEOF
// verifies that a planar 12-bit source yielding one complete row plus a
// partial next row retains only the complete row and restores execution stacks.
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
		want   color.RGBA
	}{
		{
			name: "red component",
			want: color.RGBA{R: 255, A: 255},
			source: "2 2 12 [1 0 0 1 0 0] " + procedure("redCount") +
				" <000000000000> <000000000000> true 3 colorimage",
		},
		{
			name: "green component",
			want: color.RGBA{G: 255, A: 255},
			source: "2 2 12 [1 0 0 1 0 0] <000000000000> " +
				procedure("greenCount") + " <000000000000> true 3 colorimage",
		},
		{
			name: "blue component",
			want: color.RGBA{B: 255, A: 255},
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
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute partial 12-bit %s plane = %v; want successful partial image", tc.name, err)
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
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations after near-complete 12-bit %s plane = %d; want 1", tc.name, len(operations))
			}
			for x := 0; x < 2; x++ {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != tc.want {
					t.Errorf("image snapshot first-row pixel (%d,0) = %+v; want %+v", x, got, tc.want)
				}
				if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
					t.Errorf("image snapshot partial-row pixel (%d,1) = %+v; want transparent", x, got)
				}
			}
			painted := 0
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					got := surface.RGBA().RGBAAt(x, y)
					if got.A != 0 {
						painted++
						if got != tc.want {
							t.Errorf("pixel (%d,%d) after near-complete 12-bit %s plane = %+v; want %+v", x, y, tc.name, got, tc.want)
						}
					}
				}
			}
			if painted != 2 {
				t.Errorf("painted pixels after near-complete 12-bit %s plane = %d; want exactly one complete row (2 pixels)", tc.name, painted)
			}
		})
	}
}


// TestColorImageOperatorPlanar12BitProcedureUnequalPlaneEOFRowCounts verifies
// that planar components are truncated to the minimum number of complete rows
// available across all three independent procedure-backed sources.
func TestColorImageOperatorPlanar12BitProcedureUnequalPlaneEOFRowCounts(t *testing.T) {
	procedure := func(counter, data string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <" + data + "> } { () } ifelse }"
	}
	source := "2 3 12 [1 0 0 1 0 0] " +
		procedure("redRows", "ffffffffffff") + " " +
		procedure("greenRows", "ffffff") + " " +
		procedure("blueRows", "ffffffffffffffffff") +
		" true 3 colorimage"

	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(2, 3)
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
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute planar 12-bit image with unequal plane EOF rows: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after unequal plane EOF = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after unequal plane EOF = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after unequal plane EOF = %p; want restored nil entry stack", context.ExecutionStack)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations after unequal plane EOF = %d; want 1", len(operations))
	}
	for x := 0; x < 2; x++ {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
			t.Errorf("image snapshot common complete-row pixel (%d,0) = %+v; want opaque white", x, got)
		}
		for y := 1; y < 3; y++ {
			if got := operations[0].Pixels.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("image snapshot pixel (%d,%d) beyond common complete rows = %+v; want transparent", x, y, got)
			}
		}
	}
	painted := 0
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got.A != 0 {
				painted++
				if got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
					t.Errorf("surface pixel (%d,%d) beyond common complete rows = %+v; want opaque white", x, y, got)
				}
			}
		}
	}
	if painted != 2 {
		t.Errorf("painted pixels after unequal plane EOF = %d; want exactly one common complete row (2 pixels)", painted)
	}
}

// TestColorImageOperatorPlanar12BitProcedureUnequalPlaneEOFEachComponent
// verifies that each independently supplied color plane can be the shortest
// source and that only rows common to all three planes are painted.
func TestColorImageOperatorPlanar12BitProcedureUnequalPlaneEOFEachComponent(t *testing.T) {
	procedure := func(counter, data string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <" + data + "> } { () } ifelse }"
	}
	cases := []struct {
		name string
		source string
		want color.RGBA
	}{
		{
			name: "red plane ends first",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redRows", "000000") + " " +
				procedure("greenRows", "ffffffffffffffffff") + " " +
				procedure("blueRows", "ffffffffffffffffff") + " true 3 colorimage",
			want: color.RGBA{G: 255, B: 255, A: 255},
		},
		{
			name: "green plane ends first",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redRows", "ffffffffffffffffff") + " " +
				procedure("greenRows", "000000") + " " +
				procedure("blueRows", "ffffffffffffffffff") + " true 3 colorimage",
			want: color.RGBA{R: 255, B: 255, A: 255},
		},
		{
			name: "blue plane ends first",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redRows", "ffffffffffffffffff") + " " +
				procedure("greenRows", "ffffffffffffffffff") + " " +
				procedure("blueRows", "000000") + " true 3 colorimage",
			want: color.RGBA{R: 255, G: 255, A: 255},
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
			surface, err := raster.NewSurface(2, 3)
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
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute planar 12-bit image with %s: %v", tc.name, err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after %s = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after %s = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after %s = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations after %s = %d; want 1", tc.name, len(operations))
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 2; x++ {
					want := color.RGBA{}
					if y == 0 {
						want = tc.want
					}
					if got := operations[0].Pixels.RGBAAt(x, y); got != want {
						t.Errorf("snapshot pixel (%d,%d) after %s = %+v; want %+v", x, y, tc.name, got, want)
					}
					if got := surface.RGBA().RGBAAt(x, y); got != want {
						t.Errorf("surface pixel (%d,%d) after %s = %+v; want %+v", x, y, tc.name, got, want)
					}
				}
			}
		})
	}
}

// TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent
// verifies that each procedure-backed plane can end after a differently chunked
// complete row plus a partial next row without exposing that incomplete row.
func TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent(t *testing.T) {
	procedure := func(counter string, chunks []string) string {
		expression := "()"
		for i := len(chunks) - 1; i >= 0; i-- {
			expression = counter + " " + strconv.Itoa(i) + " eq { /" + counter + " " +
				strconv.Itoa(i+1) + " def <" + chunks[i] + "> } { " + expression + " } ifelse"
		}
		return "/" + counter + " 0 def { " + expression + " }"
	}
	cases := []struct {
		name   string
		source string
		want   color.RGBA
	}{
		{
			name: "red plane ends after partial second row",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redChunks", []string{"00", "00", "00", "00"}) + " " +
				procedure("greenChunks", []string{"ffffff", "ffffff", "ffffff"}) + " " +
				procedure("blueChunks", []string{"ffffff", "ffffff", "ffffff"}) +
				" true 3 colorimage",
			want: color.RGBA{G: 255, B: 255, A: 255},
		},
		{
			name: "green plane ends after partial second row",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redChunks", []string{"ffffff", "ffffff", "ffffff"}) + " " +
				procedure("greenChunks", []string{"00", "00", "00", "00"}) + " " +
				procedure("blueChunks", []string{"ffffff", "ffffff", "ffffff"}) +
				" true 3 colorimage",
			want: color.RGBA{R: 255, B: 255, A: 255},
		},
		{
			name: "blue plane ends after partial second row",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redChunks", []string{"ffffff", "ffffff", "ffffff"}) + " " +
				procedure("greenChunks", []string{"ffffff", "ffffff", "ffffff"}) + " " +
				procedure("blueChunks", []string{"00", "00", "00", "00"}) +
				" true 3 colorimage",
			want: color.RGBA{R: 255, G: 255, A: 255},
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
			surface, err := raster.NewSurface(2, 3)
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
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute planar 12-bit image with %s: %v", tc.name, err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after %s = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after %s = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after %s = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations after %s = %d; want 1", tc.name, len(operations))
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 2; x++ {
					want := color.RGBA{}
					if y == 0 {
						want = tc.want
					}
					if got := operations[0].Pixels.RGBAAt(x, y); got != want {
						t.Errorf("snapshot pixel (%d,%d) after %s = %+v; want %+v", x, y, tc.name, got, want)
					}
					if got := surface.RGBA().RGBAAt(x, y); got != want {
						t.Errorf("surface pixel (%d,%d) after %s = %+v; want %+v", x, y, tc.name, got, want)
					}
				}
			}
		})
	}
}

// TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent
// verifies that EOF before the first complete planar row leaves the image
// entirely transparent regardless of which procedure-backed plane ends first.
func TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent(t *testing.T) {
	procedure := func(counter, data string) string {
		return "/" + counter + " 0 def {" +
			counter + " 0 eq { /" + counter + " 1 def <" + data + "> } { () } ifelse }"
	}
	cases := []struct {
		name   string
		source string
	}{
		{
			name: "red plane",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redEOF", "00") + " " +
				procedure("greenFull", "ffffffffffffffffff") + " " +
				procedure("blueFull", "ffffffffffffffffff") + " true 3 colorimage",
		},
		{
			name: "green plane",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redFull", "ffffffffffffffffff") + " " +
				procedure("greenEOF", "00") + " " +
				procedure("blueFull", "ffffffffffffffffff") + " true 3 colorimage",
		},
		{
			name: "blue plane",
			source: "2 3 12 [1 0 0 1 0 0] " +
				procedure("redFull", "ffffffffffffffffff") + " " +
				procedure("greenFull", "ffffffffffffffffff") + " " +
				procedure("blueEOF", "00") + " true 3 colorimage",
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
			surface, err := raster.NewSurface(2, 3)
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
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute planar 12-bit image with %s EOF before a complete row: %v", tc.name, err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after %s EOF = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after %s EOF = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after %s EOF = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations after %s EOF = %d; want 1", tc.name, len(operations))
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 2; x++ {
					if got := operations[0].Pixels.RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("snapshot pixel (%d,%d) after %s EOF = %+v; want transparent", x, y, tc.name, got)
					}
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("surface pixel (%d,%d) after %s EOF = %+v; want transparent", x, y, tc.name, got)
					}
				}
			}
		})
	}
}
