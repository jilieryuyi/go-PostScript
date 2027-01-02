package vm

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestColorImageOperatorChunkedTwelveBitMultiPixelRowEOFPreservesSnapshotAndStacks
// verifies byte-at-a-time chunky RGB samples retain a complete 108-bit RGB row and discard
// a partial following row when the procedure explicitly signals EOF.
func TestColorImageOperatorChunkedTwelveBitMultiPixelRowEOFPreservesSnapshotAndStacks(t *testing.T) {
	const width, height = 3, 2
	const firstRow = "fff000000000fff000000000fff0"

	var chunks strings.Builder
	chunks.WriteString("/chunks [")
	for i := 0; i < len(firstRow); i += 2 {
		fmt.Fprintf(&chunks, " <%s>", firstRow[i:i+2])
	}
	chunks.WriteString(" <12> <34> <> ] def /chunkIndex 0 def ")

	source := fmt.Sprintf(`%s
%d %d 12 [1 0 0 -1 0 %d] {
 chunks chunkIndex get
 /chunkIndex chunkIndex 1 add def
} false 3 colorimage`, chunks.String(), width, height, height)

	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatalf("parse chunky 12-bit colorimage: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("convert chunky 12-bit colorimage: %v", err)
	}
	surface, err := raster.NewSurface(width, height)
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
		t.Fatalf("execute byte-chunked 12-bit chunky colorimage: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after chunky EOF = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after chunky EOF = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after chunky EOF = %p; want restored nil entry stack", context.ExecutionStack)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations after chunky EOF = %d; want 1", len(operations))
	}
	want := [][3]uint8{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}}
	for x, rgb := range want {
		expected := color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
		// The negative-Y image matrix maps the first source row to the
		// second raster row; the operation snapshot remains in image order.
		if got := surface.RGBA().RGBAAt(x, 1); got != expected {
			t.Errorf("surface pixel (%d,1) = %+v; want %+v", x, got, expected)
		}
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
	for y := 1; y < height; y++ {
		for x := 0; x < width; x++ {
			if got := surface.RGBA().RGBAAt(x, 0); got != (color.RGBA{}) {
				t.Errorf("surface pixel (%d,0) = %+v; want transparent", x, got)
			}
			if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
				t.Errorf("snapshot pixel (%d,1) = %+v; want transparent", x, got)
			}
		}
	}
}
