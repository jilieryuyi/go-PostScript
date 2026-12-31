package vm

import (
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// TestDeviceNImageProcedureSourcePreservesFiveColorant12BitRowsAcrossSingleByteChunks
// isolates the VM ImageType 1 continuation from the public render backends.
// Each 23-byte scanline contains 180 sample bits and four padding bits.
func TestDeviceNImageProcedureSourcePreservesFiveColorant12BitRowsAcrossSingleByteChunks(t *testing.T) {
	const width, height = 3, 2
	const chunks = "<00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <0f> <ff> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <ff> <f0> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <ff> <f0>"
	source := []byte(`[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/chunks [` + chunks + `] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [3 0 0 -2 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /ColorSpace /DeviceN put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image`)

	surface, err := raster.NewSurface(width, height)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(64, 16, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute five-colorant 12-bit chunked DeviceN image: %v", err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	if got := state.ImageOperations(); len(got) != 1 || got[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded pixel snapshot", got)
	} else {
		want := [][]color.RGBA{
			{{R: 255, A: 255}, {G: 255, A: 255}, {R: 255, A: 255}},
			{{G: 255, A: 255}, {R: 255, A: 255}, {G: 255, A: 255}},
		}
		for y, row := range want {
			for x, expected := range row {
				if actual := got[0].Pixels.RGBAAt(x, y); actual != expected {
					t.Errorf("VM DeviceN image pixel (%d,%d) = %+v; want %+v", x, y, actual, expected)
				}
			}
		}
	}
}
