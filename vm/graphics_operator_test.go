package vm

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/ascii85"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/raster"
)

func TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter(t *testing.T) {
	plain := []byte{0x80}
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if _, err := writer.Write(plain); err != nil { t.Fatal(err) }
	if err := writer.Close(); err != nil { t.Fatal(err) }
	encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
	n := ascii85.Encode(encoded, compressed.Bytes())
	payload := append(append([]byte(nil), encoded[:n]...), []byte("~>/following")...)
	current, err := object.NewFile(bytes.NewReader(payload), nil, nil, object.FileReadOnly)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil { t.Fatal(err) }
	context.CurrentFile = current
	for _, filter := range []string{"ASCII85Decode", "FlateDecode"} {
		if err := context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: context.CurrentFile}); err != nil { t.Fatal(err) }
		if err := context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: filter}); err != nil { t.Fatal(err) }
		if err := operatorFilter(context); err != nil { t.Fatalf("%s filter: %v", filter, err) }
		value, err := context.OperandStack.Pop()
		if err != nil { t.Fatal(err) }
		context.CurrentFile = value.Value.(*object.File)
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceGray put dup /DataSource currentfile put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute file-backed image: %v", err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R:128,G:128,B:128,A:255}) {
		t.Fatalf("rendered pixel = %+v; want opaque gray 128", got)
	}
	if got := len(state.ImageOperations()); got != 1 { t.Fatalf("image operations = %d; want 1", got) }
	if got := context.CurrentFile; got == nil || got.IsClosed() { t.Fatal("image source unexpectedly closed its currentfile") }
	if remaining := string(mustReadAll(t, current)); remaining != "/following" {
		t.Fatalf("currentfile remainder = %q; want /following", remaining)
	}
}

func TestImageDictionaryMultipleDataSourcesMixesFileAndProcedurePlanes(t *testing.T) {
	current, err := object.NewFile(bytes.NewReader([]byte{0x10, '/', 't', 'a', 'i', 'l'}), nil, nil, object.FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
		if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	source := []byte(`8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [fileSource { <40> } <50>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.UserDictionary.Put(psobject.Object{Kind: psobject.LiteralNameKind, Value: "fileSource"}, psobject.Object{Kind: psobject.FileKind, Value: current}); err != nil {\n\t\tt.Fatalf("bind file-backed plane: %v", err)\n\t}\n\tif err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute mixed file/procedure/string planar image: %v", err)
	}
	want := color.RGBA{R: 0x10, G: 0x40, B: 0x50, A: 255}
	if got := surface.RGBA().RGBAAt(0, 0); got != want {
		t.Fatalf("surface pixel = %+v; want %+v", got, want)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	if current.IsClosed() {
		t.Fatal("mixed planar image unexpectedly closed caller-owned file")
	}
	if remaining := string(mustReadAll(t, current)); remaining != "/tail" {
		t.Fatalf("file source remainder = %q; want /tail", remaining)
	}
}

func TestImageDictionaryMultipleDataSourcesReadsFileBackedPlanes(t *testing.T) {
	planes := [][]byte{{255, '/', 'r'}, {64, '/', 'g'}, {0, '/', 'b'}}
	files := make([]*object.File, len(planes))
	for index, payload := range planes {
		file, err := object.NewFile(bytes.NewReader(payload), nil, nil, object.FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		files[index] = file
	}
	sources, err := object.NewArray(3)
	if err != nil {
		t.Fatal(err)
	}
	for index, file := range files {
		if err := sources.Put(index, object.Object{Kind: object.FileKind, Value: file}); err != nil {
			t.Fatal(err)
		}
	}
	matrix, err := object.NewArray(6)
	if err != nil {
		t.Fatal(err)
	}
	for index, value := range []float64{1, 0, 0, 1, 0, 0} {
		if err := matrix.Put(index, object.Object{Kind: object.RealKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	dictionary, err := object.NewDictionary(8)
	if err != nil {
		t.Fatal(err)
	}
	entries := []struct {
		key   string
		value object.Object
	}{
		{"ImageType", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"Width", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"Height", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"BitsPerComponent", object.Object{Kind: object.IntegerKind, Value: int64(8)}},
		{"ImageMatrix", object.Object{Kind: object.ArrayKind, Value: matrix}},
		{"ColorSpace", object.Object{Kind: object.NameKind, Value: "DeviceRGB"}},
		{"MultipleDataSources", object.Object{Kind: object.BooleanKind, Value: true}},
		{"DataSource", object.Object{Kind: object.ArrayKind, Value: sources}},
	}
	for _, entry := range entries {
		if err := dictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: entry.key}, entry.value); err != nil {
			t.Fatal(err)
		}
	}
	context, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatal(err)
	}
	if err := operatorImageDictionary(context, dictionaryObject); err != nil {
		t.Fatalf("operatorImageDictionary() error = %v", err)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 255, G: 64, B: 0, A: 255}); got != want {
		t.Fatalf("rendered pixel = %+v; want %+v", got, want)
	}
	for index, file := range files {
		if file.IsClosed() {
			t.Fatalf("component file %d was unexpectedly closed", index)
		}
		if remaining := string(mustReadAll(t, file)); remaining != string([]byte{'/', []byte{'r', 'g', 'b'}[index]}) {
			t.Fatalf("component file %d remainder = %q; want /%c", index, remaining, []byte{'r', 'g', 'b'}[index])
		}
	}
}

func TestImageDictionaryMultipleDataSourcesDrainsFilteredFilePlanes(t *testing.T) {
	planes := [][]byte{{255}, {64}, {0}}
	files := make([]*object.File, len(planes))
	rawFiles := make([]*object.File, len(planes))
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil {
		t.Fatal(err)
	}
	for index, plain := range planes {
		var compressed bytes.Buffer
		writer := zlib.NewWriter(&compressed)
		if _, err := writer.Write(plain); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
		n := ascii85.Encode(encoded, compressed.Bytes())
		payload := append(append([]byte(nil), encoded[:n]...), []byte("~>/tail")...)
		raw, err := object.NewFile(bytes.NewReader(payload), nil, nil, object.FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		rawFiles[index] = raw
		for _, filter := range []string{"ASCII85Decode", "FlateDecode"} {
			if err := context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: raw}); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: filter}); err != nil {
				t.Fatal(err)
			}
			if err := operatorFilter(context); err != nil {
				t.Fatalf("%s filter for plane %d: %v", filter, index, err)
			}
			value, err := context.OperandStack.Pop()
			if err != nil {
				t.Fatal(err)
			}
			raw = value.Value.(*object.File)
		}
		files[index] = raw
	}
	sources, err := object.NewArray(3)
	if err != nil {
		t.Fatal(err)
	}
	for index, file := range files {
		if err := sources.Put(index, object.Object{Kind: object.FileKind, Value: file}); err != nil {
			t.Fatal(err)
		}
	}
	matrix, err := object.NewArray(6)
	if err != nil {
		t.Fatal(err)
	}
	for index, value := range []float64{1, 0, 0, 1, 0, 0} {
		if err := matrix.Put(index, object.Object{Kind: object.RealKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	dictionary, err := object.NewDictionary(8)
	if err != nil {
		t.Fatal(err)
	}
	entries := []struct {
		key   string
		value object.Object
	}{
		{"ImageType", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"Width", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"Height", object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"BitsPerComponent", object.Object{Kind: object.IntegerKind, Value: int64(8)}},
		{"ImageMatrix", object.Object{Kind: object.ArrayKind, Value: matrix}},
		{"ColorSpace", object.Object{Kind: object.NameKind, Value: "DeviceRGB"}},
		{"MultipleDataSources", object.Object{Kind: object.BooleanKind, Value: true}},
		{"DataSource", object.Object{Kind: object.ArrayKind, Value: sources}},
	}
	for _, entry := range entries {
		if err := dictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: entry.key}, entry.value); err != nil {
			t.Fatal(err)
		}
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatal(err)
	}
	if err := operatorImageDictionary(context, dictionaryObject); err != nil {
		t.Fatalf("operatorImageDictionary() error = %v", err)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 255, G: 64, B: 0, A: 255}); got != want {
		t.Fatalf("rendered pixel = %+v; want %+v", got, want)
	}
	for index, file := range files {
		if file.IsClosed() {
			t.Fatalf("filtered component file %d was unexpectedly closed", index)
		}
		if !rawFiles[index].CanRead() {
			t.Fatalf("raw component file %d was unexpectedly closed", index)
		}
		if remaining := string(mustReadAll(t, rawFiles[index])); remaining != "/tail" {
			t.Fatalf("raw component file %d remainder = %q; want /tail", index, remaining)
		}
	}
}

func TestReadImageFileSourcePreservesUnfilteredCurrentFileTail(t *testing.T) {
	payload := []byte{0x12, 0x34, '/', 'n', 'e', 'x', 't'}
	current, err := object.NewFile(bytes.NewReader(payload), nil, nil, object.FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 256)
	if err != nil {
		t.Fatal(err)
	}

	got, err := readImageFileSource(context, object.Object{Kind: object.FileKind, Value: current}, 2)
	if err != nil {
		t.Fatalf("readImageFileSource() error = %v", err)
	}
	if !bytes.Equal(got, payload[:2]) {
		t.Fatalf("image payload = %x; want %x", got, payload[:2])
	}
	if remaining := string(mustReadAll(t, current)); remaining != "/next" {
		t.Fatalf("unfiltered currentfile remainder = %q; want %q", remaining, "/next")
	}
	if current.IsClosed() {
		t.Fatal("readImageFileSource unexpectedly closed caller-owned currentfile")
	}
}

func TestReadImageFileSourceRejectsInvalidBounds(t *testing.T) {
	tests := []struct {
		name     string
		context  *ExecutionContext
		required int
	}{
		{name: "nil execution context", required: 1},
		{name: "zero payload", context: func() *ExecutionContext { ctx, _ := NewExecutionContext(8, 4, 64); return ctx }(), required: 0},
		{name: "payload exceeds byte limit", context: func() *ExecutionContext { ctx, _ := NewExecutionContext(8, 4, 64); return ctx }(), required: int(raster.DefaultMaxPixels) + 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := readImageFileSource(test.context, object.Object{}, test.required)
			if !errors.Is(err, ErrLimitCheck) {
				t.Fatalf("readImageFileSource() error = %v; want %v", err, ErrLimitCheck)
			}
		})
	}
}

func mustReadAll(t *testing.T, reader io.Reader) []byte {
	t.Helper()
	data, err := io.ReadAll(reader)
	if err != nil { t.Fatal(err) }
	return data
}

func TestGraphicsOperatorsRenderFilledRectangle(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("newpath 2 2 moveto 9 2 lineto 9 9 lineto 2 9 lineto closepath 1 0 0 setrgbcolor fill"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("operand stack has %d values", context.OperandStack.Len()) }
	if got := surface.RGBA().RGBAAt(5, 5); got != (color.RGBA{R:255,A:255}) {
		t.Fatalf("filled pixel = %+v; want opaque red", got)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("outside pixel = %+v; want transparent", got)
	}
}

func TestGraphicsOperatorsStrokeAndValidateOperands(t *testing.T) {
	surface, err := raster.NewSurface(10, 10)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	registry := NewStandardOperatorRegistry()
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	} { if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) } }
	if err := registry.Execute("moveto", context); err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.IntegerKind, Value: int64(2)},
	} { if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) } }
	if err := registry.Execute("lineto", context); err != nil { t.Fatal(err) }
	if err := registry.Execute("stroke", context); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(4, 2); got.A != 255 { t.Fatalf("stroke pixel = %+v; want opaque", got) }

	bad, _ := NewExecutionContext(8, 4, 50)
	_ = bad.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("x"))})
	_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("moveto", bad); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("moveto type error = %v; want typecheck", err)
	}
	if bad.OperandStack.Len() != 2 { t.Fatalf("failed moveto consumed operands: %d", bad.OperandStack.Len()) }
	if err := registry.Execute("newpath", bad); err == nil { t.Fatal("newpath succeeded without graphics state") }
}

func TestGraphicsOperatorNamesAreRegistered(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"gsave","grestore","newpath","moveto","rmoveto","lineto","rlineto","curveto","rcurveto","arc","arcn","arcto","flattenpath","closepath","stroke","fill","setrgbcolor","setgray","rectfill","rectclip","setlinewidth","findfont","scalefont","setfont","selectfont","currentfont","stringwidth","show","glyphshow","charpath"} {
		if !registry.Has(name) { t.Errorf("standard registry missing %q", name) }
	}
}


func TestGraphicsArcOperatorsAppendNativeCurves(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		wantX, wantY float64
	}{
		{name: "counterclockwise", source: "newpath 10 0 5 0 90 arc currentpoint", wantX: 10, wantY: 5},
		{name: "clockwise", source: "newpath 10 0 5 0 -90 arcn currentpoint", wantX: 10, wantY: -5},
		{name: "wrapped counterclockwise", source: "newpath 0 0 2 350 10 arc currentpoint", wantX: 2*math.Cos(10*math.Pi/180), wantY: 2*math.Sin(10*math.Pi/180)},
		{name: "full counterclockwise revolution", source: "newpath 0 0 2 0 360 arc currentpoint", wantX: 2, wantY: 0},
		{name: "full clockwise revolution", source: "newpath 0 0 2 0 -360 arcn currentpoint", wantX: 2, wantY: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(32, 32)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 2 { t.Fatalf("operand stack depth = %d; want currentpoint pair", context.OperandStack.Len()) }
			xObject, _ := context.OperandStack.Peek(1)
			yObject, _ := context.OperandStack.Peek(0)
			x, xOK := numeric(xObject)
			y, yOK := numeric(yObject)
			if !xOK || !yOK || math.Abs(x-tc.wantX) > 1e-9 || math.Abs(y-tc.wantY) > 1e-9 {
				t.Fatalf("currentpoint = (%v,%v); want (%v,%v)", xObject.Value, yObject.Value, tc.wantX, tc.wantY)
			}
			path := state.Path()
			if len(path) != 1 || len(path[0].Segments) == 0 || path[0].Segments[len(path[0].Segments)-1].Command != graphics.PathSegmentCubic {
				t.Fatalf("arc path does not retain native cubic segments: %+v", path)
			}
			if (tc.name == "full counterclockwise revolution" || tc.name == "full clockwise revolution") && len(path[0].Segments) != 4 {
				t.Fatalf("full circle emitted %d cubic segments; want 4", len(path[0].Segments))
			}
		})
	}
}

func TestGraphicsArcOperatorConnectsToExistingPathAndHonorsCTM(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := "2 3 moveto 2 0 translate 10 0 5 0 90 arc"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	path := state.Path()
	if len(path) != 1 || len(path[0].Segments) < 2 || path[0].Segments[0].Command != graphics.PathSegmentLine {
		t.Fatalf("arc did not connect to existing current point: %+v", path)
	}
	if context.OperandStack.Len() != 0 { t.Fatalf("arc left %d operands", context.OperandStack.Len()) }
}

func TestGraphicsArcOperatorRejectsInvalidOperandsAtomically(t *testing.T) {
	for _, tc := range []struct{name, source string; want error}{
		{name:"negative radius", source:"0 0 -1 0 90 arc", want:ErrRangeCheck},
		{name:"wrong type", source:"0 0 1 (zero) 90 arc", want:ErrTypeCheck},
		{name:"stack underflow", source:"0 0 1 0 arc", want:ErrStackUnderflow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, tc.want) {
				t.Fatalf("arc error = %v; want %v", err, tc.want)
			}
			wantDepth := 5
			if tc.want == ErrStackUnderflow { wantDepth = 4 }
			if got := context.OperandStack.Len(); got != wantDepth {
				t.Fatalf("failed arc operand depth = %d; want %d", got, wantDepth)
			}
		})
	}
}

func TestGraphicsArcToOperatorBuildsTangentArcAndReturnsPoints(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want [4]float64
		wantCurveCount int
	}{
		{name:"right angle",source:"newpath 0 0 moveto 10 0 10 10 2 arcto",want:[4]float64{8,0,10,2},wantCurveCount:1},
		{name:"mirrored turn",source:"newpath 0 0 moveto 10 0 10 -10 2 arcto",want:[4]float64{8,0,10,-2},wantCurveCount:1},
		{name:"acute corner",source:"newpath 0 0 moveto 10 0 0 10 2 arcto",want:[4]float64{5.17157287525381,0,6.585786437626905,3.414213562373095},wantCurveCount:2},
		{name:"obtuse corner",source:"newpath 0 0 moveto 10 0 20 10 2 arcto",want:[4]float64{9.17157287525381,0,10.585786437626905,0.585786437626905},wantCurveCount:1},
		{name:"zero radius",source:"newpath 0 0 moveto 10 0 10 10 0 arcto",want:[4]float64{10,0,10,0}},
		{name:"collinear",source:"newpath 0 0 moveto 10 0 20 0 2 arcto",want:[4]float64{10,0,10,0}},
	} {
		t.Run(tc.name,func(t *testing.T){
			surface,err:=raster.NewSurface(32,32);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(32,16,1000);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),64);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(tc.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
			if context.OperandStack.Len()!=4{t.Fatalf("operand depth=%d; want four tangent coordinates",context.OperandStack.Len())}
			for i,want:=range tc.want{
				gotObject,_:=context.OperandStack.Peek(3-i)
				got,ok:=numeric(gotObject)
				if !ok||math.Abs(got-want)>1e-8{t.Errorf("tangent coordinate %d=%v; want %v",i,gotObject.Value,want)}
			}
			path:=state.Path()
			if len(path)!=1||len(path[0].Segments)==0||path[0].Segments[0].Command!=graphics.PathSegmentLine{
				t.Fatalf("arcto did not append tangent line: %+v",path)
			}
			curveCount:=0
			for _,segment:=range path[0].Segments{if segment.Command==graphics.PathSegmentCubic{curveCount++}}
			if curveCount!=tc.wantCurveCount{t.Fatalf("arcto emitted %d cubic segments; want %d; path=%+v",curveCount,tc.wantCurveCount,path)}
		})
	}
}

func TestGraphicsArcToOperatorUsesUserSpaceAndRejectsInvalidInputs(t *testing.T) {
	surface,err:=raster.NewSurface(32,32);if err!=nil{t.Fatal(err)}
	state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
	context,err:=NewExecutionContext(32,16,1000);if err!=nil{t.Fatal(err)}
	if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
	interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),64);if err!=nil{t.Fatal(err)}
	parsed,err:=parser.ParseSource([]byte("2 0 moveto 2 0 translate 10 0 10 10 2 arcto"));if err!=nil{t.Fatal(err)}
	program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
	if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
	if context.OperandStack.Len()!=4{t.Fatalf("operand depth=%d; want four",context.OperandStack.Len())}
	xObject,_:=context.OperandStack.Peek(3);x,ok:=numeric(xObject)
	if !ok||math.Abs(x-8)>1e-8{t.Fatalf("first tangent x=%v; want 8",xObject.Value)}

	for _,tc:=range []struct{name,source string;want error}{
		{name:"negative radius",source:"newpath 0 0 moveto 10 0 10 10 -1 arcto",want:ErrRangeCheck},
		{name:"wrong type",source:"newpath 0 0 moveto 10 0 10 10 (bad) arcto",want:ErrTypeCheck},
		{name:"stack underflow",source:"newpath 0 0 moveto 10 0 10 10 arcto",want:ErrStackUnderflow},
		{name:"missing current point",source:"10 0 10 10 2 arcto",want:ErrNoCurrentPoint},
		{name:"zero first segment",source:"newpath 10 0 moveto 10 0 20 0 2 arcto",want:ErrUndefinedResult},
	}{
		t.Run(tc.name,func(t *testing.T){
			c,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			surf,err:=raster.NewSurface(16,16);if err!=nil{t.Fatal(err)}
			st,err:=graphics.NewState(surf);if err!=nil{t.Fatal(err)}
			if err:=c.AttachGraphicsState(st);err!=nil{t.Fatal(err)}
			vm,err:=NewInterpreter(c,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(tc.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=vm.Execute(program);!errors.Is(err,tc.want){t.Fatalf("arcto error=%v; want %v",err,tc.want)}
		})
	}
}

func TestGraphicsArcToOperatorPreservesUserSpaceGeometryUnderRotatedNonUniformCTM(t *testing.T) {
	surface, err := raster.NewSurface(64, 64)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 16, 1000)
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
	source := "2 0 moveto 2 0 translate 2 1 scale 30 rotate 10 0 10 10 2 arcto"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}

	// arcto computes its tangent geometry in user space, while the stored
	// path segments must reflect the active rotated, non-uniform CTM.
	if context.OperandStack.Len() != 4 {
		t.Fatalf("operand depth=%d; want four tangent coordinates", context.OperandStack.Len())
	}
	wantUser := [4]float64{8, 0, 10, 2}
	for i, want := range wantUser {
		value, peekErr := context.OperandStack.Peek(3-i)
		if peekErr != nil {
			t.Fatalf("missing tangent coordinate %d: %v", i, peekErr)
		}
		got, isNumeric := numeric(value)
		if !isNumeric || math.Abs(got-want) > 1e-8 {
			t.Errorf("user-space tangent coordinate %d=%v; want %v", i, value.Value, want)
		}
	}

	path := state.Path()
	if len(path) != 1 || len(path[0].Segments) < 2 {
		t.Fatalf("arcto path has insufficient segments: %+v", path)
	}
	ctm := state.CTM()
	wantDevice := ctm.Transform(graphics.Point{X: 8, Y: 0})
	gotDevice := path[0].Segments[0].End
	if math.Abs(gotDevice.X-wantDevice.X) > 1e-8 || math.Abs(gotDevice.Y-wantDevice.Y) > 1e-8 {
		t.Fatalf("first tangent device point=(%v,%v); want (%v,%v)", gotDevice.X, gotDevice.Y, wantDevice.X, wantDevice.Y)
	}
	last := path[0].Segments[len(path[0].Segments)-1].End
	wantLast := ctm.Transform(graphics.Point{X: 10, Y: 2})
	if math.Abs(last.X-wantLast.X) > 1e-8 || math.Abs(last.Y-wantLast.Y) > 1e-8 {
		t.Fatalf("arc endpoint device point=(%v,%v); want (%v,%v)", last.X, last.Y, wantLast.X, wantLast.Y)
	}
}

func TestGraphicsFlattenPathOperatorConvertsCurvesToLines(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		wantClosed bool
		wantSubpaths int
	}{
		{name:"open cubic",source:"newpath 0 0 moveto 0 10 10 10 10 0 curveto flattenpath",wantSubpaths:1},
		{name:"closed cubic and second subpath",source:"newpath 0 0 moveto 0 10 10 10 10 0 curveto closepath 20 20 moveto 30 30 lineto flattenpath",wantClosed:true,wantSubpaths:2},
	} {
		t.Run(tc.name,func(t *testing.T){
			surface,err:=raster.NewSurface(64,64);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(32,16,1000);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),64);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(tc.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
			path:=state.Path()
			if len(path)!=tc.wantSubpaths{t.Fatalf("subpath count=%d; want %d",len(path),tc.wantSubpaths)}
			for i,subpath:=range path{
				if subpath.Closed && !tc.wantClosed{t.Errorf("subpath %d unexpectedly closed",i)}
				if i==0 && subpath.Closed!=tc.wantClosed{t.Errorf("first subpath closed=%v; want %v",subpath.Closed,tc.wantClosed)}
				if len(subpath.Points)>1 && len(subpath.Segments)!=len(subpath.Points)-1{t.Errorf("subpath %d has %d points and %d segments",i,len(subpath.Points),len(subpath.Segments))}
				for j,segment:=range subpath.Segments{
					if segment.Command!=graphics.PathSegmentLine{t.Errorf("subpath %d segment %d command=%q; want line",i,j,segment.Command)}
					if segment.End!=subpath.Points[j+1]{t.Errorf("subpath %d segment %d endpoint=%+v; want %+v",i,j,segment.End,subpath.Points[j+1])}
				}
			}
			if context.OperandStack.Len()!=0{t.Fatalf("flattenpath changed operand stack depth to %d",context.OperandStack.Len())}
		})
	}
}

func TestGraphicsFlattenPathRequiresGraphicsState(t *testing.T) {
	context,err:=NewExecutionContext(8,8,64);if err!=nil{t.Fatal(err)}
	interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),16);if err!=nil{t.Fatal(err)}
	parsed,err:=parser.ParseSource([]byte("flattenpath"));if err!=nil{t.Fatal(err)}
	program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
	if err:=interpreter.Execute(program);err==nil{t.Fatal("flattenpath succeeded without an attached graphics state")}
}

func TestRectClipOperatorClearsCurrentPathAndClipsPaint(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := []byte("newpath 0 0 moveto 10 0 lineto 10 10 lineto 0 10 lineto closepath 2 2 4 4 rectclip")
	parsed, err := parser.ParseSource(source)
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("operand stack has %d values", context.OperandStack.Len()) }
	if got := len(state.Path()); got != 0 { t.Fatalf("rectclip left %d current subpaths; want 0", got) }
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(3, 3).A; got != 255 { t.Fatalf("pixel inside rectclip = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(8, 8).A; got != 0 { t.Fatalf("pixel outside rectclip = %d; want 0", got) }
}


func TestInitClipOperatorRestoresDeviceRegion(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("2 2 4 4 rectclip initclip"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("initclip left %d operands", context.OperandStack.Len()) }
	if err := state.RectFill(0, 0, 12, 12); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(8, 8).A; got != 255 {
		t.Fatalf("pixel outside prior clip alpha = %d; want 255 after initclip", got)
	}
}

func TestRectClipOperatorArrayUnionsRectangles(t *testing.T) {
	surface, err := raster.NewSurface(16, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := []byte("newpath 0 0 moveto 15 0 lineto 15 11 lineto 0 11 lineto closepath [1 1 4 4 8 1 4 4] rectclip")
	parsed, err := parser.ParseSource(source)
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if got := len(state.Path()); got != 0 { t.Fatalf("array rectclip left %d current subpaths; want 0", got) }
	if err := state.RectFill(0, 0, 15, 11); err != nil { t.Fatal(err) }
	for _, point := range []struct{x,y int; want uint8}{
		{2,2,255}, {9,2,255}, {6,2,0}, {13,8,0},
	} {
		if got := surface.RGBA().RGBAAt(point.x, point.y).A; got != point.want {
			t.Errorf("alpha at (%d,%d) = %d; want %d", point.x, point.y, got, point.want)
		}
	}
	if context.OperandStack.Len() != 0 { t.Fatalf("operand stack has %d values", context.OperandStack.Len()) }
}

func TestRectClipOperatorEmptyArrayAndInvalidArray(t *testing.T) {
	for _, test := range []struct{
		name string
		source string
		wantErr error
	}{
		{name:"empty array", source:"[] rectclip", wantErr:nil},
		{name:"bad length", source:"[0 0 2] rectclip", wantErr:ErrRangeCheck},
		{name:"bad element", source:"[0 0 (2) 2] rectclip", wantErr:ErrTypeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(8, 8)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) { t.Fatalf("error = %v; want %v", err, test.wantErr) }
				if context.OperandStack.Len() != 1 { t.Fatalf("failed rectclip consumed array: depth %d", context.OperandStack.Len()) }
				return
			}
			if err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack has %d values", context.OperandStack.Len()) }
			if err := state.RectFill(0, 0, 8, 8); err != nil { t.Fatal(err) }
			if got := surface.RGBA().RGBAAt(4, 4).A; got != 0 { t.Fatalf("empty rectclip alpha = %d; want 0", got) }
		})
	}
}

func TestRectClipOperatorRejectsInvalidOperandsWithoutConsumingThem(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.StringKind, Value: object.NewString([]byte("width"))},
		{Kind: object.IntegerKind, Value: int64(2)},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	if err := registry.Execute("rectclip", context); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("rectclip error = %v; want typecheck", err)
	}
	if got := context.OperandStack.Len(); got != 4 { t.Fatalf("rectclip consumed operands on failure: depth %d", got) }
}


func TestGraphicsSetGrayAndRectFillFromSource(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("0.5 setgray 2 3 6 5 rectfill"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("operand stack has %d values", context.OperandStack.Len()) }
	got := surface.RGBA().RGBAAt(4, 5)
	if got != (color.RGBA{R:128, G:128, B:128, A:255}) {
		t.Fatalf("rectfill pixel = %+v; want opaque gray", got)
	}
}


func TestGraphicsSaveRestoreOperatorsFromSource(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := []byte("1 0 0 setrgbcolor 3 setlinewidth gsave 0 0 1 setrgbcolor 7 setlinewidth grestore 2 2 moveto 10 2 lineto stroke")
	parsed, err := parser.ParseSource(source)
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(6, 2); got != (color.RGBA{R: 255, A: 255}) { t.Fatalf("grestore color = %+v; want opaque red", got) }
	if got := state.GraphicsStateDepth(); got != 0 { t.Fatalf("graphics state depth = %d; want 0", got) }
	badParsed, err := parser.ParseSource([]byte("grestore"))
	if err != nil { t.Fatal(err) }
	badProgram, err := object.Convert(badParsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(badProgram); !errors.Is(err, ErrStackUnderflow) { t.Fatalf("unmatched grestore = %v; want stackunderflow", err) }
}

func TestGraphicsSaveRestoreOperatorsAreRegistered(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"gsave", "grestore", "newpath", "fill", "clip", "eoclip"} {
		if !registry.Has(name) { t.Errorf("standard registry missing %q", name) }
	}
}


func TestShowPageTracksDeliveredPagesWithoutChangingOperandStack(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	if got := context.PagesDelivered(); got != 0 {
		t.Fatalf("initial delivered pages = %d; want 0", got)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(42)}); err != nil {
		t.Fatal(err)
	}
	for want := uint64(1); want <= 2; want++ {
		if err := registry.Execute("showpage", context); err != nil {
			t.Fatalf("showpage %d: %v", want, err)
		}
		if got := context.PagesDelivered(); got != want {
			t.Fatalf("delivered pages after showpage = %d; want %d", got, want)
		}
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("showpage operand stack depth = %d; want 1", got)
	}
	if !registry.Has("showpage") {
		t.Fatal("standard registry missing showpage")
	}
}

func TestDeliverPageInvokesHandlerBeforeIncrement(t *testing.T) {
	context, err := NewExecutionContext(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	if err := context.SetPageDeliveryHandler(func(state *graphics.State) error {
		calls++
		if state != nil {
			t.Fatal("unexpected graphics state")
		}
		if got := context.PagesDelivered(); got != 0 {
			t.Fatalf("page count inside callback = %d; want 0", got)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := context.DeliverPage(); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || context.PagesDelivered() != 1 {
		t.Fatalf("callback calls/pages = %d/%d; want 1/1", calls, context.PagesDelivered())
	}
}

func TestDeliverPageDoesNotIncrementWhenHandlerFails(t *testing.T) {
	context, err := NewExecutionContext(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	handlerErr := fmt.Errorf("snapshot failed")
	if err := context.SetPageDeliveryHandler(func(*graphics.State) error { return handlerErr }); err != nil {
		t.Fatal(err)
	}
	if err := context.DeliverPage(); !errors.Is(err, handlerErr) {
		t.Fatalf("DeliverPage error = %v; want %v", err, handlerErr)
	}
	if got := context.PagesDelivered(); got != 0 {
		t.Fatalf("delivered pages after handler failure = %d; want 0", got)
	}
}

func TestDeliverPageRejectsNilContext(t *testing.T) {
	var context *ExecutionContext
	if err := context.DeliverPage(); err == nil {
		t.Fatal("nil context delivered a page without error")
	}
	if got := context.PagesDelivered(); got != 0 {
		t.Fatalf("nil context delivered pages = %d; want 0", got)
	}
}

func TestDeliverPageRejectsCounterOverflow(t *testing.T) {
	context, err := NewExecutionContext(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	context.pagesDelivered = ^uint64(0)
	if err := context.DeliverPage(); err == nil {
		t.Fatal("page counter overflow was not reported")
	}
	if got := context.PagesDelivered(); got != ^uint64(0) {
		t.Fatalf("delivered pages after overflow = %d; want maximum uint64", got)
	}
}

func TestEOClipOperatorFromSourceUsesEvenOddRule(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 32, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := []byte("newpath 1 1 moveto 11 1 lineto 11 11 lineto 1 11 lineto closepath 3 3 moveto 9 3 lineto 9 9 lineto 3 9 lineto closepath eoclip newpath 0 0 moveto 12 0 lineto 12 12 lineto 0 12 lineto closepath fill")
	parsed, err := parser.ParseSource(source)
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(2, 2).A; got != 255 { t.Fatalf("inside even-odd clip alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(5, 5).A; got != 0 { t.Fatalf("hole inside even-odd clip alpha = %d; want 0", got) }
}

func TestClipOperatorFromSourceRestrictsSubsequentPaint(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 32, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	source := []byte("newpath 2 2 moveto 8 2 lineto 8 8 lineto 2 8 lineto closepath clip newpath 0 0 moveto 11 0 lineto 11 11 lineto 0 11 lineto closepath 1 0 0 setrgbcolor fill")
	parsed, err := parser.ParseSource(source)
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if got := context.OperandStack.Len(); got != 0 { t.Fatalf("clip program left %d operands", got) }
	if got := surface.RGBA().RGBAAt(4, 4); got != (color.RGBA{R:255, A:255}) { t.Fatalf("inside clip pixel = %+v", got) }
	if got := surface.RGBA().RGBAAt(1, 1).A; got != 0 { t.Fatalf("outside clip alpha = %d; want 0", got) }
}

func TestGraphicsCurveToOperatorFromSource(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("2 20 moveto 2 2 20 2 20 20 curveto stroke"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("curveto left %d operands", context.OperandStack.Len()) }
	if !NewStandardOperatorRegistry().Has("curveto") { t.Fatal("curveto not registered") }
	if got := len(state.Operations()); got != 1 { t.Fatalf("paint operations = %d; want 1", got) }
	if got := len(state.Operations()[0].Path[0].Points); got < 3 || got > 4097 { t.Fatalf("recorded curve points = %d; want adaptive points (3..4097)", got) }
}

func TestGraphicsCurveToOperatorRequiresCurrentPointAtomically(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("1 2 3 4 5 6 curveto"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrNoCurrentPoint) { t.Fatalf("curveto without current point = %v; want nocurrentpoint", err) }
	if got := context.OperandStack.Len(); got != 6 { t.Fatalf("failed curveto consumed %d operands; want 6 retained", 6-got) }
}

func TestGraphicsSetLineCapOperator(t *testing.T) {
	for _,test:=range []struct{name,source string; want int; wantError error}{
		{name:"butt",source:"0 setlinecap",want:0},{name:"round",source:"1 setlinecap",want:1},{name:"square",source:"2 setlinecap",want:2},
		{name:"fraction",source:"1.5 setlinecap",wantError:ErrTypeCheck},{name:"real integer",source:"1.0 setlinecap",wantError:ErrTypeCheck},{name:"out of range",source:"3 setlinecap",wantError:ErrRangeCheck},{name:"wrong type",source:"(round) setlinecap",wantError:ErrTypeCheck},
	} {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(4,4); if err!=nil { t.Fatal(err) }
			state,err:=graphics.NewState(surface); if err!=nil { t.Fatal(err) }
			context,err:=NewExecutionContext(16,8,100); if err!=nil { t.Fatal(err) }
			if err:=context.AttachGraphicsState(state); err!=nil { t.Fatal(err) }
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32); if err!=nil { t.Fatal(err) }
			parsed,err:=parser.ParseSource([]byte(test.source)); if err!=nil { t.Fatal(err) }
			program,err:=object.Convert(parsed); if err!=nil { t.Fatal(err) }
			err=interpreter.Execute(program)
			if test.wantError!=nil {
				if !errors.Is(err,test.wantError) { t.Fatalf("Execute error = %v; want %v",err,test.wantError) }
				if context.OperandStack.Len()!=1 { t.Fatalf("failed setlinecap consumed operand: %d",context.OperandStack.Len()) }
				return
			}
			if err!=nil { t.Fatal(err) }
			if state.LineCap()!=test.want { t.Fatalf("line cap = %d; want %d",state.LineCap(),test.want) }
			if context.OperandStack.Len()!=0 { t.Fatalf("operand stack depth = %d; want 0",context.OperandStack.Len()) }
		})
	}
}


func TestGraphicsSetLineJoinOperator(t *testing.T) {
	for _,test:=range []struct{name,source string;want int;wantError error}{
		{name:"miter",source:"0 setlinejoin",want:0},
		{name:"round",source:"1 setlinejoin",want:1},
		{name:"bevel",source:"2 setlinejoin",want:2},
		{name:"real integer",source:"1.0 setlinejoin",wantError:ErrTypeCheck},
		{name:"out of range",source:"3 setlinejoin",wantError:ErrRangeCheck},
		{name:"wrong type",source:"(round) setlinejoin",wantError:ErrTypeCheck},
	} {
		t.Run(test.name,func(t *testing.T){
			surface,err:=raster.NewSurface(4,4);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			err=interpreter.Execute(program)
			if test.wantError!=nil{
				if !errors.Is(err,test.wantError){t.Fatalf("Execute error = %v; want %v",err,test.wantError)}
				if context.OperandStack.Len()!=1{t.Fatalf("failed setlinejoin consumed operand: %d",context.OperandStack.Len())}
				return
			}
			if err!=nil{t.Fatal(err)}
			if state.LineJoin()!=test.want{t.Fatalf("line join = %d; want %d",state.LineJoin(),test.want)}
			if context.OperandStack.Len()!=0{t.Fatalf("operand stack depth = %d; want 0",context.OperandStack.Len())}
		})
	}
}

func TestGraphicsSetDashOperator(t *testing.T) {
	for _,test:=range []struct{name,source string;want []float64;phase float64;wantError error}{
		{name:"dash array and phase",source:"[3 2] 1 setdash",want:[]float64{3,2},phase:1},
		{name:"empty solid pattern",source:"[] -2 setdash",want:nil,phase:-2},
		{name:"real dash values",source:"[1.5 2] 0.5 setdash",want:[]float64{1.5,2},phase:0.5},
		{name:"wrong array type",source:"1 0 setdash",wantError:ErrTypeCheck},
		{name:"wrong phase type",source:"[1 2] (x) setdash",wantError:ErrTypeCheck},
		{name:"wrong dash element",source:"[1 (x)] 0 setdash",wantError:ErrTypeCheck},
		{name:"negative dash length",source:"[1 -1] 0 setdash",wantError:ErrRangeCheck},
		{name:"zero total",source:"[0 0] 0 setdash",wantError:ErrRangeCheck},
	} {
		t.Run(test.name,func(t *testing.T){
			surface,err:=raster.NewSurface(8,8);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			err=interpreter.Execute(program)
			if test.wantError!=nil {
				if !errors.Is(err,test.wantError){t.Fatalf("Execute error = %v; want %v",err,test.wantError)}
				if context.OperandStack.Len()!=2{t.Fatalf("failed setdash consumed operands; stack depth=%d",context.OperandStack.Len())}
				return
			}
			if err!=nil{t.Fatal(err)}
			got,phase:=state.Dash()
			if !reflect.DeepEqual(got,test.want)||phase!=test.phase{t.Fatalf("dash state = %v, %v; want %v, %v",got,phase,test.want,test.phase)}
			if context.OperandStack.Len()!=0{t.Fatalf("operand stack depth=%d; want 0",context.OperandStack.Len())}
		})
	}
}


func TestGraphicsScaleOperatorConcatenatesCTM(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	registry := NewStandardOperatorRegistry()
	if !registry.Has("scale") { t.Fatal("standard registry missing scale") }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(3)},
	} { if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) } }
	if err := registry.Execute("scale", context); err != nil { t.Fatal(err) }
	if got := state.CTM(); got != (graphics.Matrix{A: 2, D: 3}) {
		t.Fatalf("CTM after scale = %+v; want diagonal scale 2x3", got)
	}
	if got := context.OperandStack.Len(); got != 0 { t.Fatalf("scale left %d operands; want 0", got) }

	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("bad"))})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("scale", context); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("scale type error = %v; want typecheck", err)
	}
	if got := context.OperandStack.Len(); got != 2 { t.Fatalf("failed scale consumed operands: %d; want 2", got) }
}


func TestGraphicsTranslateAndRotateOperators(t *testing.T) {
	for _, test := range []struct {
		name string
		source string
		want graphics.Matrix
	}{
		{name: "translate", source: "10 20 translate", want: graphics.Matrix{A: 1, D: 1, TX: 10, TY: 20}},
		{name: "rotate", source: "90 rotate", want: graphics.Matrix{B: 1, C: -1}},
		{name: "translate then rotate", source: "10 20 translate 90 rotate", want: graphics.Matrix{B: 1, C: -1, TX: 10, TY: 20}},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(16, 16)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			got := state.CTM()
			values := []struct{name string; got, want float64}{
				{"A", got.A, test.want.A}, {"B", got.B, test.want.B},
				{"C", got.C, test.want.C}, {"D", got.D, test.want.D},
				{"TX", got.TX, test.want.TX}, {"TY", got.TY, test.want.TY},
			}
			for _, value := range values {
				if math.Abs(value.got-value.want) > 1e-12 {
					t.Errorf("CTM.%s = %.15g; want %.15g (matrix %+v)", value.name, value.got, value.want, got)
				}
			}
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}

func TestGraphicsTranslateAndRotateRejectInvalidOperandsAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct{name, operator string; values []object.Object; want error}{
		{name: "translate underflow", operator: "translate", want: ErrStackUnderflow},
		{name: "translate type", operator: "translate", values: []object.Object{{Kind: object.StringKind, Value: object.NewString([]byte("x"))}, {Kind: object.IntegerKind, Value: int64(1)}}, want: ErrTypeCheck},
		{name: "rotate underflow", operator: "rotate", want: ErrStackUnderflow},
		{name: "rotate type", operator: "rotate", values: []object.Object{{Kind: object.StringKind, Value: object.NewString([]byte("x"))}}, want: ErrTypeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			for _, value := range test.values { if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) } }
			if err := registry.Execute(test.operator, context); !errors.Is(err, test.want) {
				t.Fatalf("%s error = %v; want %v", test.operator, err, test.want)
			}
			if got := context.OperandStack.Len(); got != len(test.values) {
				t.Fatalf("%s consumed operands on failure: depth %d; want %d", test.operator, got, len(test.values))
			}
		})
	}
}

func TestGraphicsMatrixArrayOperators(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want graphics.Matrix
	}{
		{name: "concat", source: "[2 0 0 3 10 20] concat", want: graphics.Matrix{A: 2, D: 3, TX: 10, TY: 20}},
		{name: "setmatrix", source: "[2 1 3 4 5 6] setmatrix", want: graphics.Matrix{A: 2, B: 1, C: 3, D: 4, TX: 5, TY: 6}},
		{name: "currentmatrix round trip", source: "2 3 scale [0 0 0 0 0 0] currentmatrix setmatrix", want: graphics.Matrix{A: 2, D: 3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(16, 16); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 100); if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := state.CTM(); got != test.want { t.Fatalf("CTM = %+v; want %+v", got, test.want) }
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}

func TestGraphicsMatrixArrayOperatorsRejectInvalidInputsAtomically(t *testing.T) {
	for _, test := range []struct{name, source string; want error}{
		{name:"concat wrong type", source:"(bad) concat", want:ErrTypeCheck},
		{name:"concat short array", source:"[1 0 0] concat", want:ErrRangeCheck},
		{name:"concat nonnumeric", source:"[1 0 (x) 1 0 0] concat", want:ErrTypeCheck},
		{name:"setmatrix wrong type", source:"1 setmatrix", want:ErrTypeCheck},
		{name:"setmatrix short array", source:"[1 0 0] setmatrix", want:ErrRangeCheck},
		{name:"currentmatrix wrong type", source:"1 currentmatrix", want:ErrTypeCheck},
		{name:"currentmatrix short array", source:"[0 0] currentmatrix", want:ErrRangeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(8, 8); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			before := state.CTM()
			context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.want) { t.Fatalf("Execute error = %v; want %v", err, test.want) }
			if state.CTM() != before { t.Fatalf("failed operator changed CTM: %+v", state.CTM()) }
			if context.OperandStack.Len() == 0 { t.Fatal("failed operator consumed its operand") }
		})
	}
}

func TestGraphicsCurrentMatrixRequiresWritableArray(t *testing.T) {
	surface, err := raster.NewSurface(8, 8); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	array := object.ArrayFrom([]object.Object{{Kind:object.IntegerKind,Value:int64(0)},{Kind:object.IntegerKind,Value:int64(0)},{Kind:object.IntegerKind,Value:int64(0)},{Kind:object.IntegerKind,Value:int64(0)},{Kind:object.IntegerKind,Value:int64(0)},{Kind:object.IntegerKind,Value:int64(0)}})
	if err := array.SetAccess(object.ReadOnly); err != nil { t.Fatal(err) }
	if err := context.OperandStack.Push(object.Object{Kind:object.ArrayKind,Value:array}); err != nil { t.Fatal(err) }
	if err := NewStandardOperatorRegistry().Execute("currentmatrix", context); !errors.Is(err, ErrInvalidAccess) { t.Fatalf("currentmatrix error = %v; want invalidaccess", err) }
	if context.OperandStack.Len() != 1 { t.Fatalf("currentmatrix consumed array on failure; depth=%d", context.OperandStack.Len()) }
}

func TestGraphicsCoordinateTransformOperators(t *testing.T) {
	for _, test := range []struct{name, source string; wantX, wantY float64}{
		{name:"transform", source:"3 4 [2 0 0 3 10 20] transform", wantX:16, wantY:32},
		{name:"itransform", source:"16 32 [2 0 0 3 10 20] itransform", wantX:3, wantY:4},
		{name:"dtransform", source:"2 3 scale 3 4 dtransform", wantX:6, wantY:12},
		{name:"idtransform", source:"2 3 scale 6 12 idtransform", wantX:3, wantY:4},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(8, 8); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 2 { t.Fatalf("stack depth = %d; want 2", context.OperandStack.Len()) }
			xObject, _ := context.OperandStack.Peek(1); yObject, _ := context.OperandStack.Peek(0)
			x, xOK := numeric(xObject); y, yOK := numeric(yObject)
			if !xOK || !yOK || math.Abs(x-test.wantX)>1e-12 || math.Abs(y-test.wantY)>1e-12 {
				t.Fatalf("transformed coordinates = (%v, %v); want (%v, %v)", xObject.Value, yObject.Value, test.wantX, test.wantY)
			}
		})
	}
}

func TestGraphicsInverseTransformRejectsSingularMatrixAtomically(t *testing.T) {
	surface, err := raster.NewSurface(8, 8); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32); if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("1 2 [1 2 2 4 0 0] itransform")); if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedResult) { t.Fatalf("Execute error = %v; want undefinedresult", err) }
	if context.OperandStack.Len() != 3 { t.Fatalf("failed itransform consumed operands; stack depth=%d", context.OperandStack.Len()) }
}

func TestGraphicsMatrixConstructionAndInitializationOperators(t *testing.T) {
	for _, test := range []struct{name, source string; want graphics.Matrix}{
		{name:"matrix", source:"matrix setmatrix", want:graphics.Identity()},
		{name:"identmatrix", source:"[9 8 7 6 5 4] identmatrix setmatrix", want:graphics.Identity()},
		{name:"defaultmatrix", source:"[9 8 7 6 5 4] defaultmatrix setmatrix", want:graphics.Identity()},
		{name:"initmatrix", source:"2 3 scale initmatrix", want:graphics.Identity()},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(8, 8); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := state.CTM(); got != test.want { t.Fatalf("CTM = %+v; want %+v", got, test.want) }
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}

func TestGraphicsIdentMatrixRejectsReadOnlyArrayAtomically(t *testing.T) {
	array := object.ArrayFrom([]object.Object{
		{Kind:object.IntegerKind,Value:int64(9)}, {Kind:object.IntegerKind,Value:int64(8)},
		{Kind:object.IntegerKind,Value:int64(7)}, {Kind:object.IntegerKind,Value:int64(6)},
		{Kind:object.IntegerKind,Value:int64(5)}, {Kind:object.IntegerKind,Value:int64(4)},
	})
	if err := array.SetAccess(object.ReadOnly); err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(8, 4, 20); if err != nil { t.Fatal(err) }
	if err := context.OperandStack.Push(object.Object{Kind:object.ArrayKind,Value:array}); err != nil { t.Fatal(err) }
	if err := NewStandardOperatorRegistry().Execute("identmatrix", context); !errors.Is(err, ErrInvalidAccess) {
		t.Fatalf("identmatrix error = %v; want invalidaccess", err)
	}
	if context.OperandStack.Len()!=1 { t.Fatalf("identmatrix consumed operand; stack depth=%d",context.OperandStack.Len()) }
	got, err := array.Values(); if err != nil { t.Fatal(err) }
	if value,ok:=numeric(got[0]); !ok || value!=9 { t.Fatalf("identmatrix modified read-only array: %+v",got) }
}

func TestGraphicsCurrentPointUsesCurrentUserSpace(t *testing.T) {
	for _, test := range []struct{name, source string; wantX, wantY float64}{
		{name:"identity CTM", source:"10 20 moveto currentpoint", wantX:10, wantY:20},
		{name:"changed CTM", source:"10 20 moveto 2 4 scale currentpoint", wantX:5, wantY:5},
		{name:"translated CTM", source:"10 20 moveto 3 4 translate currentpoint", wantX:7, wantY:16},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(32, 32); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100); if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if context.OperandStack.Len()!=2 { t.Fatalf("stack depth=%d; want 2",context.OperandStack.Len()) }
			xObject,_:=context.OperandStack.Peek(1); yObject,_:=context.OperandStack.Peek(0)
			x,xOK:=numeric(xObject); y,yOK:=numeric(yObject)
			if !xOK||!yOK||math.Abs(x-test.wantX)>1e-12||math.Abs(y-test.wantY)>1e-12 {
				t.Fatalf("currentpoint=(%v,%v); want (%v,%v)",xObject.Value,yObject.Value,test.wantX,test.wantY)
			}
		})
	}
}

func TestGraphicsCurrentPointWithoutPathReturnsNoCurrentPoint(t *testing.T) {
	surface, err := raster.NewSurface(8,8); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(8,4,20); if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	if err := NewStandardOperatorRegistry().Execute("currentpoint",context); !errors.Is(err,ErrNoCurrentPoint) {
		t.Fatalf("currentpoint error=%v; want ErrNoCurrentPoint",err)
	}
	if context.OperandStack.Len()!=0 { t.Fatalf("currentpoint changed empty operand stack: %d",context.OperandStack.Len()) }
}

func TestGraphicsPathBBoxReturnsTightUserSpaceBounds(t *testing.T) {
	for _, test := range []struct{name,source string; want [4]float64}{
		{name:"line",source:"2 3 moveto 12 18 lineto pathbbox",want:[4]float64{2,3,12,18}},
		{name:"changed CTM maps device path into current user space",source:"2 3 moveto 12 18 lineto 2 4 scale pathbbox",want:[4]float64{1,0.75,6,4.5}},
		{name:"cubic extrema",source:"0 0 moveto 0 10 10 10 10 0 curveto pathbbox",want:[4]float64{0,0,10,7.5}},
	} {
		t.Run(test.name,func(t *testing.T){
			surface,err:=raster.NewSurface(64,64);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
			if context.OperandStack.Len()!=4{t.Fatalf("stack depth=%d; want 4",context.OperandStack.Len())}
			for i,want:=range test.want{
				value,_:=context.OperandStack.Peek(3-i);got,ok:=numeric(value)
				if !ok||math.Abs(got-want)>1e-9{t.Fatalf("bound[%d]=%v; want %v",i,value.Value,want)}
			}
		})
	}
}

func TestGraphicsPathBBoxRejectsEmptyPathAndSingularCTM(t *testing.T) {
	for _,source:=range []string{"pathbbox","0 1 scale 1 2 moveto pathbbox"}{
		t.Run(source,func(t *testing.T){
			surface,err:=raster.NewSurface(8,8);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=interpreter.Execute(program);!errors.Is(err,ErrUndefinedResult){t.Fatalf("Execute error=%v; want undefinedresult",err)}
			if context.OperandStack.Len()!=0{t.Fatalf("failed pathbbox changed stack: %d",context.OperandStack.Len())}
		})
	}
}

func TestGraphicsReversePathReversesLinesAndCubicCommands(t *testing.T) {
	for _, test := range []struct{name,source string; wantX,wantY float64; wantSegments int}{
		{name:"line",source:"1 2 moveto 5 7 lineto reversepath currentpoint",wantX:1,wantY:2,wantSegments:1},
		{name:"cubic",source:"0 0 moveto 0 10 10 10 10 0 curveto reversepath currentpoint",wantX:0,wantY:0,wantSegments:1},
	} {
		t.Run(test.name,func(t *testing.T){
			surface,err:=raster.NewSurface(32,32);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
			if context.OperandStack.Len()!=2{t.Fatalf("stack depth=%d; want 2",context.OperandStack.Len())}
			xObject,_:=context.OperandStack.Peek(1);yObject,_:=context.OperandStack.Peek(0)
			x,xok:=numeric(xObject);y,yok:=numeric(yObject)
			if !xok||!yok||math.Abs(x-test.wantX)>1e-12||math.Abs(y-test.wantY)>1e-12{t.Fatalf("currentpoint=(%v,%v); want (%v,%v)",xObject.Value,yObject.Value,test.wantX,test.wantY)}
			path:=state.Path()
			if len(path)!=1||len(path[0].Segments)!=test.wantSegments{t.Fatalf("reversed path=%+v",path)}
			if test.name=="cubic"{
				segment:=path[0].Segments[0]
				if segment.Command!=graphics.PathSegmentCubic||segment.Control1!=(graphics.Point{X:10,Y:10})||segment.Control2!=(graphics.Point{X:0,Y:10}){t.Fatalf("reversed cubic controls=%+v",segment)}
			}
		})
	}
}

func TestGraphicsReversePathPreservesClosedSubpathsAndBounds(t *testing.T) {
	surface,err:=raster.NewSurface(32,32);if err!=nil{t.Fatal(err)}
	state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
	if err:=state.MoveTo(1,2);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(8,2);err!=nil{t.Fatal(err)}
	if err:=state.LineTo(8,9);err!=nil{t.Fatal(err)}
	if err:=state.ClosePath();err!=nil{t.Fatal(err)}
	before:=state.Path()
	if err:=state.ReversePath();err!=nil{t.Fatal(err)}
	after:=state.Path()
	if len(after)!=1||!after[0].Closed{t.Fatalf("closed state lost: %+v",after)}
	if after[0].Points[0]!=before[0].Points[len(before[0].Points)-1]{t.Fatalf("start point not reversed: %+v",after[0].Points)}
	if after[0].Points[len(after[0].Points)-1]!=before[0].Points[0]{t.Fatalf("end point not reversed: %+v",after[0].Points)}
}

func TestGraphicsCurrentPointRollsBackWhenOperandStackOverflows(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(2, 3); err != nil {
		t.Fatal(err)
	}
	// currentpoint must push two coordinates. A one-slot stack lets the
	// first push succeed and forces the second push down the rollback path.
	context, err := NewExecutionContext(1, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	err = NewStandardOperatorRegistry().Execute("currentpoint", context)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("currentpoint error = %v; want ErrStackOverflow", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("currentpoint left %d operands after failed second push; want 0", got)
	}
}


func TestFontSelectionOperatorsFindScaleAndSetFont(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 24 scalefont setfont"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("font operators left %d operands", context.OperandStack.Len()) }
	font, ok := state.CurrentFont()
	if !ok { t.Fatal("setfont did not select a font") }
	if font.Name != "Helvetica" { t.Fatalf("selected font = %q; want Helvetica", font.Name) }
	if math.Abs(font.Matrix.A-0.024) > 1e-15 || math.Abs(font.Matrix.D-0.024) > 1e-15 {
		t.Fatalf("selected FontMatrix = %+v; want 0.024 diagonal", font.Matrix)
	}
}

func TestFindFontRejectsUnknownAndNonNameOperands(t *testing.T) {
	for _, source := range []string{" /NotAStandardFont findfont", "42 findfont"} {
		context, err := NewExecutionContext(8, 8, 100)
		if err != nil { t.Fatal(err) }
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
		if err != nil { t.Fatal(err) }
		parsed, err := parser.ParseSource([]byte(source))
		if err != nil { t.Fatal(err) }
		program, err := object.Convert(parsed)
		if err != nil { t.Fatal(err) }
		if err := interpreter.Execute(program); err == nil {
			t.Fatalf("source %q unexpectedly succeeded", source)
		}
	}
}


func TestScaleFontResultRemainsExtensible(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	source := "/Helvetica findfont 24 scalefont dup /CustomAfterScale 91 put /CustomAfterScale get"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("scaled-font extension program left %d operands; want 1", context.OperandStack.Len())
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if value.Kind != object.IntegerKind || value.Value != int64(91) {
		t.Fatalf("custom scaled-font entry = %#v; want integer 91", value)
	}
}

func TestScaleFontPreservesCustomDictionaryEntries(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	source := "/Helvetica findfont dup /UniqueTag 73 put 24 scalefont /UniqueTag get"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("scalefont custom-entry program left %d operands; want 1", context.OperandStack.Len())
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if value.Kind != object.IntegerKind || value.Value != int64(73) {
		t.Fatalf("custom font entry = %#v; want integer 73", value)
	}
}


func TestSetColorSpaceAndSetColorFromSource(t *testing.T) {
	cases:=[]struct{name,source string; want color.RGBA}{
		{"gray","[/DeviceGray] setcolorspace 0.5 setcolor",color.RGBA{R:128,G:128,B:128,A:255}},
		{"rgb","[/DeviceRGB] setcolorspace 1 0.5 0 setcolor",color.RGBA{R:255,G:128,A:255}},
		{"cmyk","[/DeviceCMYK] setcolorspace 1 0 0 0 setcolor",color.RGBA{G:255,B:255,A:255}},
		{"gsave","[/DeviceRGB] setcolorspace gsave [/DeviceGray] setcolorspace grestore 0.2 0.4 0.6 setcolor",color.RGBA{R:51,G:102,B:153,A:255}},
	}
	for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){
		surface,err:=raster.NewSurface(2,2); if err!=nil {t.Fatal(err)}
		state,err:=graphics.NewState(surface); if err!=nil {t.Fatal(err)}
		ctx,err:=NewExecutionContext(32,8,256); if err!=nil {t.Fatal(err)}
		if err:=ctx.AttachGraphicsState(state); err!=nil {t.Fatal(err)}
		interpreter,err:=NewInterpreter(ctx,NewStandardOperatorRegistry(),128); if err!=nil {t.Fatal(err)}
		parsed,err:=parser.ParseSource([]byte(tc.source+" 0 0 moveto 2 0 lineto 2 2 lineto 0 2 lineto closepath fill")); if err!=nil {t.Fatal(err)}
		program,err:=object.Convert(parsed); if err!=nil {t.Fatal(err)}
		if err:=interpreter.Execute(program); err!=nil {t.Fatal(err)}
		if got:=surface.RGBA().RGBAAt(0,0); got!=tc.want {t.Fatalf("pixel=%+v want=%+v",got,tc.want)}
		if ctx.OperandStack.Len()!=0 {t.Fatalf("stack depth=%d",ctx.OperandStack.Len())}
	})}
}
func TestSetColorSpaceRejectsUnsupportedAndMalformedArrays(t *testing.T) {
	for _,source:=range []string{"[/DeviceN] setcolorspace","[/DeviceRGB /DeviceGray] setcolorspace","[1] setcolorspace","[/DeviceN [/Cyan /Cyan] /DeviceRGB { pop 0 0 0 }] setcolorspace","[/DeviceN [/All] /DeviceRGB { pop 0 0 0 }] setcolorspace"} {
		surface,err:=raster.NewSurface(1,1); if err!=nil {t.Fatal(err)}
		state,err:=graphics.NewState(surface); if err!=nil {t.Fatal(err)}
		ctx,err:=NewExecutionContext(16,8,128); if err!=nil {t.Fatal(err)}
		if err:=ctx.AttachGraphicsState(state); err!=nil {t.Fatal(err)}
		parsed,err:=parser.ParseSource([]byte(source)); if err!=nil {t.Fatal(err)}
		program,err:=object.Convert(parsed); if err!=nil {t.Fatal(err)}
		interpreter,err:=NewInterpreter(ctx,NewStandardOperatorRegistry(),64); if err!=nil {t.Fatal(err)}
		if err:=interpreter.Execute(program); err==nil {t.Fatalf("%q succeeded",source)}
		if ctx.OperandStack.Len()!=1 {t.Fatalf("%q consumed failed operand",source)}
		if state.CurrentDeviceColorSpace()!=graphics.DeviceGrayColorSpace {t.Fatalf("%q changed color space",source)}
	}
}

func TestSetCMYKColorOperatorFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
	}{
		{name: "cyan", source: "1 0 0 0 setcmykcolor", want: color.RGBA{G: 255, B: 255, A: 255}},
		{name: "mixed", source: "0.25 0.5 0.75 0.2 setcmykcolor", want: color.RGBA{R: 153, G: 102, B: 51, A: 255}},
		{name: "black", source: "0 0 0 1 setcmykcolor", want: color.RGBA{A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source + " 0 0 moveto 1 0 lineto stroke"))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("rendered color = %+v, want %+v", got, test.want)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d, want 0", got)
			}
		})
	}
}

func TestSetCMYKColorRangeCheckPrecedesGraphicsStateLookup(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []object.Object{
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 1.5},
	} {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	err = NewStandardOperatorRegistry().Execute("setcmykcolor", context)
	if !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("setcmykcolor error = %v, want %v", err, ErrRangeCheck)
	}
	if got := context.OperandStack.Len(); got != 4 {
		t.Fatalf("rangecheck consumed operands: depth = %d, want 4", got)
	}
}

func TestSetCMYKColorValidOperandsRequireGraphicsState(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []object.Object{
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 1.0},
	} {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	err = NewStandardOperatorRegistry().Execute("setcmykcolor", context)
	if err == nil || errors.Is(err, ErrRangeCheck) || errors.Is(err, ErrTypeCheck) {
		t.Fatalf("setcmykcolor error = %v, want missing graphics state error", err)
	}
	if got := context.OperandStack.Len(); got != 4 {
		t.Fatalf("graphics-state error consumed operands: depth = %d, want 4", got)
	}
}

func TestSetCMYKColorOperatorPreservesOperandsOnFailure(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name string
		values []object.Object
		want error
	}{
		{name: "typecheck", values: []object.Object{
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.StringKind, Value: object.NewString([]byte("bad"))},
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.IntegerKind, Value: int64(0)},
		}, want: ErrTypeCheck},
		{name: "rangecheck", values: []object.Object{
			{Kind: object.RealKind, Value: 0.0},
			{Kind: object.RealKind, Value: 0.0},
			{Kind: object.RealKind, Value: 0.0},
			{Kind: object.RealKind, Value: 1.5},
		}, want: ErrRangeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 100)
			if err != nil { t.Fatal(err) }
			// This table verifies operand errors with a valid graphics state.
			// The separate RangeCheckPrecedesGraphicsStateLookup test covers
			// error precedence when no graphics state is attached.
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			for _, value := range test.values {
				if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
			}
			if err := registry.Execute("setcmykcolor", context); !errors.Is(err, test.want) {
				t.Fatalf("setcmykcolor error = %v, want %v", err, test.want)
			}
			if got := context.OperandStack.Len(); got != 4 {
				t.Fatalf("failed operator consumed operands: depth = %d, want 4", got)
			}
		})
	}
	if !registry.Has("setcmykcolor") {
		t.Fatal("standard registry does not contain setcmykcolor")
	}
}


func TestStringWidthStandardFontFacesFromSource(t *testing.T) {
	tests := []struct {
		font string
		want float64
	}{
		{"Helvetica", 0.667},
		{"Helvetica-Bold", 0.722},
		{"Helvetica-Oblique", 0.667},
		{"Helvetica-BoldOblique", 0.722},
		{"Times-Roman", 0.722},
		{"Times-Bold", 0.722},
		{"Times-Italic", 0.611},
		{"Times-BoldItalic", 0.667},
	}
	for _, test := range tests {
		t.Run(test.font, func(t *testing.T) {
			surface, err := raster.NewSurface(8, 8)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			source := "/" + test.font + " findfont 1 scalefont setfont (A) stringwidth"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 2 {
				t.Fatalf("stringwidth left %d operands; want x and y", context.OperandStack.Len())
			}
			x, _ := context.OperandStack.Peek(1)
			y, _ := context.OperandStack.Peek(0)
			if x.Kind != object.RealKind || math.Abs(x.Value.(float64)-test.want) > 1e-12 {
				t.Fatalf("stringwidth x = %#v, want %v", x, test.want)
			}
			if y.Kind != object.RealKind || math.Abs(y.Value.(float64)) > 1e-12 {
				t.Fatalf("stringwidth y = %#v, want 0", y)
			}
		})
	}
}

func TestStringWidthCourierFromSource(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	source := "/Courier findfont 24 scalefont setfont (ABCD) stringwidth"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("stringwidth left %d operands; want x and y", context.OperandStack.Len())
	}
	x, _ := context.OperandStack.Peek(1)
	y, _ := context.OperandStack.Peek(0)
	if x.Kind != object.RealKind || math.Abs(x.Value.(float64)-57.6) > 1e-12 {
		t.Fatalf("stringwidth x = %#v, want 57.6", x)
	}
	if y.Kind != object.RealKind || math.Abs(y.Value.(float64)) > 1e-12 {
		t.Fatalf("stringwidth y = %#v, want 0", y)
	}
}

func TestStringWidthErrorsPreserveOperands(t *testing.T) {
	tests := []struct {
		name string
		setup func(*testing.T, *ExecutionContext, *graphics.State)
		want error
	}{
		{
			name: "wrong operand type",
			setup: func(t *testing.T, context *ExecutionContext, _ *graphics.State) {
				if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil { t.Fatal(err) }
			},
			want: ErrTypeCheck,
		},
		{
			name: "no selected font",
			setup: func(t *testing.T, context *ExecutionContext, _ *graphics.State) {
				if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.StringFromText("x")}); err != nil { t.Fatal(err) }
			},
			want: ErrInvalidFont,
		},
		{
			name: "font metrics unavailable",
			setup: func(t *testing.T, context *ExecutionContext, state *graphics.State) {
				font, err := graphics.NewFont("UnregisteredTestFont", graphics.Matrix{A: 0.001, D: 0.001})
				if err != nil { t.Fatal(err) }
				if err := state.SetFont(font); err != nil { t.Fatal(err) }
				if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.StringFromText("x")}); err != nil { t.Fatal(err) }
			},
			want: ErrInvalidFont,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(4, 4)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(8, 4, 50)
			if err != nil { t.Fatal(err) }
			test.setup(t, context, state)
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			before := context.OperandStack.Len()
			err = NewStandardOperatorRegistry().Execute("stringwidth", context)
			if !errors.Is(err, test.want) {
				t.Fatalf("stringwidth error = %v, want %v", err, test.want)
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("stringwidth failure changed operand stack length from %d to %d", before, context.OperandStack.Len())
			}
		})
	}
}


func TestStringWidthStackOverflowPreservesOperand(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := graphics.NewFont("Courier", graphics.Matrix{A: 0.001, D: 0.001})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(1, 4, 50)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	value := object.Object{Kind: object.StringKind, Value: object.StringFromText("A")}
	if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	if err := NewStandardOperatorRegistry().Execute("stringwidth", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("stringwidth error = %v, want ErrStackOverflow", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("stack length after overflow = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.StringKind {
		t.Fatalf("operand after overflow = %#v, %v; want original string", got, err)
	}
}


func TestGraphicsShowOperatorRecordsTextAndAdvancesPosition(t *testing.T) {
    surface, err := raster.NewSurface(64, 32)
    if err != nil { t.Fatal(err) }
    state, err := graphics.NewState(surface)
    if err != nil { t.Fatal(err) }
    context, err := NewExecutionContext(32, 16, 1000)
    if err != nil { t.Fatal(err) }
    if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
    interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
    if err != nil { t.Fatal(err) }
    parsed, err := parser.ParseSource([]byte("/Helvetica findfont 24 scalefont setfont 10 20 moveto (Hi) show"))
    if err != nil { t.Fatal(err) }
    program, err := object.Convert(parsed)
    if err != nil { t.Fatal(err) }
    if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
    if context.OperandStack.Len() != 0 { t.Fatalf("show left %d operands; want 0", context.OperandStack.Len()) }
    operations := state.TextOperations()
    if len(operations) != 1 || operations[0].Text != "Hi" || operations[0].FontName != "Helvetica" {
        t.Fatalf("text operations = %+v; want one Helvetica Hi run", operations)
    }
    position, err := state.TextPosition()
    if err != nil { t.Fatal(err) }
    if math.Abs(position.X-32.656) > 1e-9 || math.Abs(position.Y-20) > 1e-9 {
        t.Fatalf("text position = %+v; want (32.656,20)", position)
    }
}

func TestGraphicsShowOperatorErrorsAreAtomic(t *testing.T) {
    surface, err := raster.NewSurface(16, 16)
    if err != nil { t.Fatal(err) }
    state, err := graphics.NewState(surface)
    if err != nil { t.Fatal(err) }
    context, err := NewExecutionContext(8, 4, 100)
    if err != nil { t.Fatal(err) }
    if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
    if err := context.OperandStack.Push(object.Object{Kind:object.StringKind, Value:object.NewString([]byte("A"))}); err != nil { t.Fatal(err) }
    if err := NewStandardOperatorRegistry().Execute("show", context); !errors.Is(err, ErrNoCurrentPoint) {
        t.Fatalf("show without text position error = %v; want ErrNoCurrentPoint", err)
    }
    if context.OperandStack.Len() != 1 || len(state.TextOperations()) != 0 {
        t.Fatalf("failed show mutated state: stack=%d text=%d", context.OperandStack.Len(), len(state.TextOperations()))
    }
}


func TestImageOperatorRendersGrayscaleAndPreservesStackOnError(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parser.ParseSource([]byte("2 2 8 [1 0 0 1 0 0] <00ff80ff> image"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("stack depth = %d", context.OperandStack.Len())
	}
	if got := surface.RGBA().RGBAAt(0, 0); got.R != 0 || got.A != 255 {
		t.Fatalf("pixel = %+v", got)
	}

	bad, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := bad.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	badInterpreter, err := NewInterpreter(bad, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	badProgram, err := parser.ParseSource([]byte("2 2 8 [1 0 0 1 0 0] <00> image"))
	if err != nil {
		t.Fatal(err)
	}
	converted, err := object.Convert(badProgram)
	if err != nil {
		t.Fatal(err)
	}
	if err := badInterpreter.Execute(converted); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("error = %v; want ErrRangeCheck", err)
	}
	if bad.OperandStack.Len() != 5 {
		t.Fatalf("failed image consumed operands; depth = %d", bad.OperandStack.Len())
	}
}

func TestImageOperatorSupportsProcedureDataSources(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		execLimit  int
		wantErr    error
		wantStack  int
	}{
		{name: "repeated chunks", source: "2 2 8 [1 0 0 1 0 0] { <00ff> } image", execLimit: 64, wantStack: 0},
		{name: "nested procedure", source: "2 2 8 [1 0 0 1 0 0] { { <00ff> } exec } image", execLimit: 64, wantStack: 0},
		{name: "non-string result", source: "2 2 8 [1 0 0 1 0 0] { 42 } image", execLimit: 64, wantErr: ErrTypeCheck, wantStack: 0},
		{name: "missing result", source: "2 2 8 [1 0 0 1 0 0] { } image", execLimit: 64, wantErr: ErrStackUnderflow, wantStack: 0},
		{name: "execution budget", source: "2 2 8 [1 0 0 1 0 0] { <> } image", execLimit: 12, wantErr: ErrExecutionLimit, wantStack: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), test.execLimit)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			err = interpreter.Execute(program)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("Execute() error = %v; want %v", err, test.wantErr)
				}
			} else if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got := context.OperandStack.Len(); got != test.wantStack {
				t.Fatalf("operand stack depth = %d; want %d", got, test.wantStack)
			}
			if test.wantErr == nil {
				if got := surface.RGBA().RGBAAt(0, 0); got.R != 0 || got.A != 255 {
					t.Fatalf("first pixel = %+v; want opaque black", got)
				}
				if got := surface.RGBA().RGBAAt(1, 0); got.R != 255 || got.A != 255 {
					t.Fatalf("second pixel = %+v; want opaque white", got)
				}
			}
		})
	}
}

func TestColorImageOperatorSupportsPackedRGBBitDepths(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		bits   int
		data   string
		want   []color.RGBA
	}{
		{
			name: "one-bit",
			width: 2, height: 1, bits: 1, data: "88",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
		{
			name: "two-bit",
			width: 2, height: 1, bits: 2, data: "c0c0",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
		{
			name: "four-bit",
			width: 2, height: 1, bits: 4, data: "f000f0",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
		{
			name: "two-bit-intermediate-samples",
			width: 2, height: 1, bits: 2, data: "8040",
			want: []color.RGBA{{R: 170, A: 255}, {G: 85, A: 255}},
		},
		{
			name: "four-bit-intermediate-samples",
			width: 2, height: 1, bits: 4, data: "800040",
			want: []color.RGBA{{R: 136, A: 255}, {G: 68, A: 255}},
		},
		{
			name: "twelve-bit-samples-straddle-byte-boundaries",
			width: 1, height: 1, bits: 12, data: "123abcfff0",
			want: []color.RGBA{{R: 18, G: 171, B: 255, A: 255}},
		},
		{
			name: "one-bit-scanline-padding",
			width: 1, height: 2, bits: 1, data: "8040",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
		{
			name: "two-bit-scanline-padding",
			width: 1, height: 2, bits: 2, data: "c030",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
		{
			name: "four-bit-scanline-padding",
			width: 1, height: 2, bits: 4, data: "f0000f00",
			want: []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, test.height)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			source := fmt.Sprintf("%d %d %d [1 0 0 1 0 0] <%s> false 3 colorimage",
				test.width, test.height, test.bits, test.data)
			program, err := parser.ParseSource([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			converted, err := object.Convert(program)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(converted); err != nil {
				t.Fatal(err)
			}
			for index, expected := range test.want {
				x, y := index%test.width, index/test.width
				if got := surface.RGBA().RGBAAt(x, y); got != expected {
					t.Fatalf("pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
				}
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestImageMaskOperatorSupportsProcedureDataSource(t *testing.T) {
	tests := []struct {
		name   string
		source string
		width  int
		want   map[int]color.RGBA
	}{
		{
			name: "single chunk preserves invocation fill color",
			source: "1 0 0 setrgbcolor 1 1 true [1 0 0 1 0 0] { 0 0 1 setrgbcolor <80> } imagemask",
			width: 1,
			want: map[int]color.RGBA{0: {R: 255, A: 255}},
		},
		{
			name: "nested procedure and repeated short chunks",
			source: "0 0 1 setrgbcolor 9 1 true [1 0 0 1 0 0] { { <80> } exec } imagemask",
			width: 9,
			want: map[int]color.RGBA{0: {B: 255, A: 255}, 8: {B: 255, A: 255}},
		},
		{
			name: "inverse polarity",
			source: "0 1 0 setrgbcolor 1 1 false [1 0 0 1 0 0] { <00> } imagemask",
			width: 1,
			want: map[int]color.RGBA{0: {G: 255, A: 255}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			for x := 0; x < test.width; x++ {
				want := test.want[x]
				if got := surface.RGBA().RGBAAt(x, 0); got != want {
					t.Fatalf("pixel (%d,0) = %+v; want %+v", x, got, want)
				}
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
			}
			if test.name == "single chunk preserves invocation fill color" && state.FillColor() != (color.RGBA{B: 255, A: 255}) {
				t.Fatalf("procedure fill color = %+v; want blue", state.FillColor())
			}
		})
	}
}

func TestImageMaskProcedureDataSourceEmptyFirstChunkRecordsTransparentOperation(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("1 1 true [1 0 0 1 0 0] { () } imagemask"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	if got := operations[0].Pixels.RGBAAt(0, 0).A; got != 0 { t.Fatalf("empty mask snapshot alpha = %d; want transparent", got) }
	if got := surface.RGBA().RGBAAt(0, 0).A; got != 0 { t.Fatalf("empty mask surface alpha = %d; want transparent", got) }
	if got := ctx.OperandStack.Len(); got != 0 { t.Fatalf("operand stack depth = %d; want 0", got) }
}

func TestImageMaskProcedureDataSourcePrematureEndKeepsCompleteRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/imageMaskChunkCount 0 def 1 2 true [1 0 0 1 0 0] { imageMaskChunkCount 0 eq { /imageMaskChunkCount 1 def <80> } { () } ifelse } imagemask"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	pixels := operations[0].Pixels
	if got := pixels.RGBAAt(0, 0).A; got != 255 { t.Fatalf("complete mask row alpha = %d; want 255", got) }
	if got := pixels.RGBAAt(0, 1).A; got != 0 { t.Fatalf("missing mask row alpha = %d; want transparent", got) }
	if got := surface.RGBA().RGBAAt(0, 0).A; got != 255 { t.Fatalf("painted mask row alpha = %d; want 255", got) }
	if got := surface.RGBA().RGBAAt(0, 1).A; got != 0 { t.Fatalf("unavailable mask row alpha = %d; want 0", got) }
}

func TestColorImageOperatorSupportsProcedureDataSource(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   color.RGBA
	}{
		{
			name:   "single chunk",
			source: "{ <804020> }",
			want:   color.RGBA{R: 128, G: 64, B: 32, A: 255},
		},
		{
			name:   "repeated short chunks",
			source: "{ <80> }",
			want:   color.RGBA{R: 127, G: 127, B: 127, A: 255},
		},
		{
			name:   "nested procedure",
			source: "{ { <804020> } exec }",
			want:   color.RGBA{R: 128, G: 64, B: 32, A: 255},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			source := "1 1 8 [1 0 0 1 0 0] " + test.source + " false 3 colorimage"
			program, err := parser.ParseSource([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			converted, err := object.Convert(program)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(converted); err != nil {
				t.Fatal(err)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("pixel = %+v; want %+v", got, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestColorImageOperatorSupportsPlanarMultiSources(t *testing.T) {
	tests := []struct {
		name string
		source string
		width, height int
		want []color.RGBA
	}{
		{
			name: "all string sources with packed one-bit samples",
			source: "3 1 1 [1 0 0 1 0 0] <a0> <40> <60> true 3 colorimage",
			width: 3, height: 1,
			want: []color.RGBA{{R:255,A:255},{G:255,B:255,A:255},{R:255,B:255,A:255}},
		},
		{
			name: "three procedure sources",
			source: "2 1 8 [1 0 0 1 0 0] { <ff00> } { <00ff> } { <0000> } true 3 colorimage",
			width: 2, height: 1,
			want: []color.RGBA{{R:255,A:255},{G:255,A:255}},
		},
		{
			name: "nested repeated short procedure chunks",
			source: "2 1 8 [1 0 0 1 0 0] { { <ff> } exec } { <00> } { <00> } true 3 colorimage",
			width: 2, height: 1,
			want: []color.RGBA{{R:255,A:255},{R:255,A:255}},
		},
		{
			name: "mixed strings and procedures",
			source: "2 1 8 [1 0 0 1 0 0] <ff00> { <ff00> } <0000> true 3 colorimage",
			width: 2, height: 1,
			want: []color.RGBA{{R:255,G:255,A:255},{A:255}},
		},
		{
			name: "packed four-bit components with row alignment",
			source: "2 2 4 [1 0 0 1 0 0] { <f0 0f> } { <0f f0> } { <00 ff> } true 3 colorimage",
			width: 2, height: 2,
			want: []color.RGBA{{R:255,A:255},{G:255,A:255},{G:255,B:255,A:255},{R:255,B:255,A:255}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, test.height)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(64, 16, 512)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			for i, want := range test.want {
				x, y := i%test.width, i/test.width
				if got := surface.RGBA().RGBAAt(x,y); got != want {
					t.Fatalf("pixel (%d,%d) = %+v; want %+v",x,y,got,want)
				}
			}
			if context.OperandStack.Len()!=0 { t.Fatalf("operand stack depth = %d; want 0",context.OperandStack.Len()) }
		})
	}
	// A short planar string must fail without consuming any of the nine operands.
	bad, err := NewExecutionContext(64, 16, 512)
	if err != nil { t.Fatal(err) }
	surface, err := raster.NewSurface(9, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := bad.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("9 1 8 [1 0 0 1 0 0] <ff> <0000000000> <0000000000> true 3 colorimage"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(bad, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err == nil { t.Fatal("expected short planar source error") }
	if bad.OperandStack.Len() != 9 { t.Fatalf("failed planar colorimage consumed operands: %d", bad.OperandStack.Len()) }
}

func TestColorImageOperatorPlanar12BitProcedureSourcesPreserveRowAlignment(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// Each 12-bit component row occupies three bytes. Every procedure yields
	// one byte per invocation, deliberately splitting packed samples and row
	// boundaries independently for all three planes.
	source := "/rChunks [ <ff> <f0> <00> <00> <0f> <ff> ] def /rIndex 0 def " +
		"/gChunks [ <00> <0f> <ff> <ff> <f0> <00> ] def /gIndex 0 def " +
		"/bChunks [ <ff> <ff> <ff> <00> <00> <00> ] def /bIndex 0 def " +
		"2 2 12 [1 0 0 1 0 0] " +
		"{ rChunks rIndex get /rIndex rIndex 1 add def } " +
		"{ gChunks gIndex get /gIndex gIndex 1 add def } " +
		"{ bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute chunked 12-bit planar colorimage: %v", err)
	}

	want := []color.RGBA{
		{R: 255, B: 255, A: 255}, {G: 255, B: 255, A: 255},
		{G: 255, A: 255}, {R: 255, A: 255},
	}
	for i, expected := range want {
		x, y := i%2, i/2
		if got := surface.RGBA().RGBAAt(x, y); got != expected {
			t.Errorf("pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack depth = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack = %p; want restored nil entry stack", context.ExecutionStack)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for i, expected := range want {
		x, y := i%2, i/2
		if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
			t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
		}
	}
}

func TestColorImageOperatorPlanarProcedureSourcesAccumulateAcrossRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// Each component procedure returns chunks smaller than its complete
	// byte-aligned plane. Different chunk sizes exercise continuation across
	// both row boundaries and transitions between the three component sources.
	source := "2 2 8 [1 0 0 1 0 0] { <ff00> } { <00> } { <00ff> } true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute planar colorimage with chunked sources: %v", err)
	}

	want := []color.RGBA{
		{R: 255, A: 255}, {B: 255, A: 255},
		{R: 255, A: 255}, {B: 255, A: 255},
	}
	for i, expected := range want {
		x, y := i%2, i/2
		if got := surface.RGBA().RGBAAt(x, y); got != expected {
			t.Errorf("pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
}

func TestColorImageOperatorPlanarProcedureSourcesPreservePackedRowAlignment(t *testing.T) {
	surface, err := raster.NewSurface(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// Three 4-bit samples occupy two bytes per component row. Each source
	// returns one byte per invocation, so the second byte must be accumulated
	// without carrying the row's unused low nibble into the next row.
	source := "3 2 4 [1 0 0 1 0 0] { <f0> } { <0f> } { <a0> } true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute packed planar colorimage: %v", err)
	}

	want := color.RGBA{R: 255, B: 170, A: 255}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			expected := want
			if x == 1 {
				expected = color.RGBA{G: 255, A: 255}
			}
			if got := surface.RGBA().RGBAAt(x, y); got != expected {
				t.Errorf("pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
	}
	if operations := state.ImageOperations(); len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
}

func TestColorImageOperatorPlanarProcedureSourcesMixWithStringPlanes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []color.RGBA
	}{
		{
			name:   "procedure red plane before string planes",
			source: "2 2 8 [1 0 0 1 0 0] { <ff00> } <00ff00ff> <20406080> true 3 colorimage",
			want: []color.RGBA{
				{R: 255, B: 32, A: 255}, {G: 255, B: 64, A: 255},
				{R: 255, B: 96, A: 255}, {G: 255, B: 128, A: 255},
			},
		},
		{
			name:   "procedure green plane between string planes",
			source: "2 2 8 [1 0 0 1 0 0] <ff00ff00> { <00ff> } <20406080> true 3 colorimage",
			want: []color.RGBA{
				{R: 255, B: 32, A: 255}, {G: 255, B: 64, A: 255},
				{R: 255, B: 96, A: 255}, {G: 255, B: 128, A: 255},
			},
		},
		{
			name:   "procedure blue plane after string planes",
			source: "2 2 8 [1 0 0 1 0 0] <ff00ff00> <00ff00ff> { <2040> } true 3 colorimage",
			want: []color.RGBA{
				{R: 255, B: 32, A: 255}, {G: 255, B: 64, A: 255},
				{R: 255, B: 32, A: 255}, {G: 255, B: 64, A: 255},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(64, 16, 512)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute mixed planar colorimage sources: %v", err)
			}

			for index, want := range test.want {
				x, y := index%2, index/2
				if got := surface.RGBA().RGBAAt(x, y); got != want {
					t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, want)
				}
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			for index, want := range test.want {
				x, y := index%2, index/2
				if got := operations[0].Pixels.RGBAAt(x, y); got != want {
					t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, want)
				}
			}
		})
	}
}

func TestColorImageOperatorRendersRGBAndRejectsUnsupportedModesAtomically(t *testing.T) {
	surface, err := raster.NewSurface(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	program, err := parser.ParseSource([]byte("3 1 8 [1 0 0 1 0 0] <ff000000ff000000ff> false 3 colorimage"))
	if err != nil {
		t.Fatal(err)
	}
	converted, err := object.Convert(program)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(converted); err != nil {
		t.Fatal(err)
	}
	want := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Fatalf("pixel %d = %+v; want %+v", x, got, expected)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("stack depth = %d", context.OperandStack.Len())
	}

	for _, source := range []string{
		"1 1 8 [1 0 0 1 0 0] <000000> true 3 colorimage",
		"1 1 8 [1 0 0 1 0 0] <000000> false 4 colorimage",
		"1 1 8 [1 0 0 1 0 0] <00> false 3 colorimage",
	} {
		bad, err := NewExecutionContext(16, 8, 100)
		if err != nil {
			t.Fatal(err)
		}
		if err := bad.AttachGraphicsState(state); err != nil {
			t.Fatal(err)
		}
		parsed, err := parser.ParseSource([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		p, err := object.Convert(parsed)
		if err != nil {
			t.Fatal(err)
		}
		badInterpreter, err := NewInterpreter(bad, NewStandardOperatorRegistry(), 32)
		if err != nil {
			t.Fatal(err)
		}
		if err := badInterpreter.Execute(p); err == nil {
			t.Fatalf("expected error for %q", source)
		}
		if bad.OperandStack.Len() != 7 {
			t.Fatalf("failed colorimage consumed operands for %q: %d", source, bad.OperandStack.Len())
		}
	}
}


func TestGraphicsArrayShowOperatorsApplyPerGlyphDisplacements(t *testing.T) {
	tests := []struct {
		name, operator, source string
		wantSecond graphics.Point
		wantFinal graphics.Point
	}{
		{name: "xshow", operator: "xshow", source: "(AB) [2 3] xshow", wantSecond: graphics.Point{X: 18.67, Y: 20}, wantFinal: graphics.Point{X: 28.34, Y: 20}},
		{name: "yshow", operator: "yshow", source: "(AB) [2 3] yshow", wantSecond: graphics.Point{X: 16.67, Y: 22}, wantFinal: graphics.Point{X: 23.34, Y: 25}},
		{name: "xyshow", operator: "xyshow", source: "(AB) [2 1 3 2] xyshow", wantSecond: graphics.Point{X: 18.67, Y: 21}, wantFinal: graphics.Point{X: 28.34, Y: 23}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			source := "/Helvetica findfont 10 scalefont setfont 10 20 moveto " + test.source
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 0 { t.Fatalf("%s left %d operands; want 0", test.operator, context.OperandStack.Len()) }
			operations := state.TextOperations()
			if len(operations) != 2 || operations[0].Text != "A" || operations[1].Text != "B" {
				t.Fatalf("%s operations = %+v; want separate A and B glyphs", test.operator, operations)
			}
			if math.Abs(operations[1].Origin.X-test.wantSecond.X) > 1e-9 || math.Abs(operations[1].Origin.Y-test.wantSecond.Y) > 1e-9 {
				t.Fatalf("%s second glyph origin = %+v; want %+v", test.operator, operations[1].Origin, test.wantSecond)
			}
			position, err := state.TextPosition()
			if err != nil { t.Fatal(err) }
			if math.Abs(position.X-test.wantFinal.X) > 1e-9 || math.Abs(position.Y-test.wantFinal.Y) > 1e-9 {
				t.Fatalf("%s final text position = %+v; want %+v", test.operator, position, test.wantFinal)
			}
		})
	}
}

func TestGraphicsArrayShowOperatorsRejectMismatchedDisplacementArrayWithoutConsumingOperands(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.StringKind, Value: object.StringFromText("AB")},
		{Kind: object.ArrayKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	if err := NewStandardOperatorRegistry().Execute("xshow", context); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("xshow mismatch error = %v; want ErrRangeCheck", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("xshow mismatch consumed operands: depth = %d; want 2", got)
	}
}

func TestGraphicsAShowOperatorUsesCharacterSpacing(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 10 scalefont setfont 10 20 moveto 2 2 (AB) ashow"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("ashow left %d operands; want 0", context.OperandStack.Len()) }
	operations := state.TextOperations()
	if len(operations) != 2 || operations[0].Text != "A" || operations[1].Text != "B" {
		t.Fatalf("ashow operations = %+v; want A then B", operations)
	}
	if math.Abs(operations[1].Origin.X-18.67) > 1e-9 || math.Abs(operations[1].Origin.Y-22) > 1e-9 {
		t.Fatalf("second glyph origin = %+v; want (18.67,22)", operations[1].Origin)
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-27.34) > 1e-9 || math.Abs(position.Y-24) > 1e-9 {
		t.Fatalf("final text position = %+v; want (27.34,24)", position)
	}
}

func TestGraphicsAShowOperatorPreservesOperandsOnTypeError(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.StringKind, Value: object.StringFromText("bad-y")},
		{Kind: object.StringKind, Value: object.StringFromText("A")},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	err = NewStandardOperatorRegistry().Execute("ashow", context)
	if !errors.Is(err, ErrTypeCheck) { t.Fatalf("ashow type error = %v; want ErrTypeCheck", err) }
	if context.OperandStack.Len() != 3 { t.Fatalf("ashow type error left %d operands; want 3", context.OperandStack.Len()) }
}


func TestGraphicsWidthShowOperatorUsesSelectedCharacterSpacing(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 10 scalefont setfont 10 20 moveto 2 1 65 (ABA) widthshow"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("widthshow left %d operands; want 0", context.OperandStack.Len()) }
	operations := state.TextOperations()
	if len(operations) != 3 || operations[0].Text != "A" || operations[1].Text != "B" || operations[2].Text != "A" {
		t.Fatalf("widthshow operations = %+v; want A, B, A", operations)
	}
	if math.Abs(operations[1].Origin.X-18.67) > 1e-9 || math.Abs(operations[1].Origin.Y-21) > 1e-9 {
		t.Fatalf("second glyph origin = %+v; want (18.67,21)", operations[1].Origin)
	}
	if math.Abs(operations[2].Origin.X-25.34) > 1e-9 || math.Abs(operations[2].Origin.Y-21) > 1e-9 {
		t.Fatalf("third glyph origin = %+v; want (25.34,21)", operations[2].Origin)
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-34.01) > 1e-9 || math.Abs(position.Y-22) > 1e-9 {
		t.Fatalf("final text position = %+v; want (34.01,22)", position)
	}
}

func TestGraphicsWidthShowOperatorPreservesOperandsOnInvalidCharacterCode(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(256)},
		{Kind: object.StringKind, Value: object.StringFromText("A")},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	if top.Kind != object.StringKind {
		t.Fatalf("widthshow fixture top kind = %s; want string (stack must be pushed wx, wy, char, string)", top.Kind)
	}
	character, err := context.OperandStack.Peek(1)
	if err != nil { t.Fatal(err) }
	if character.Kind != object.IntegerKind || character.Value != int64(256) {
		t.Fatalf("widthshow fixture character = %+v; want integer 256", character)
	}
	err = NewStandardOperatorRegistry().Execute("widthshow", context)
	if !errors.Is(err, ErrRangeCheck) { t.Fatalf("widthshow range error = %v; want ErrRangeCheck", err) }
	if context.OperandStack.Len() != 4 { t.Fatalf("widthshow range error left %d operands; want 4", context.OperandStack.Len()) }
}

func TestGraphicsWidthShowOperatorPreservesOperandsOnTypeError(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.StringKind, Value: object.StringFromText("not-an-integer")},
		{Kind: object.StringKind, Value: object.StringFromText("A")},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	err = NewStandardOperatorRegistry().Execute("widthshow", context)
	if !errors.Is(err, ErrTypeCheck) { t.Fatalf("widthshow type error = %v; want ErrTypeCheck", err) }
	if context.OperandStack.Len() != 4 { t.Fatalf("widthshow type error left %d operands; want 4", context.OperandStack.Len()) }
}

// Malformed payloads must be rejected even when the PostScript object kind is
// nominally correct; failed validation must leave the complete operand tuple.
func TestGraphicsWidthShowOperatorPreservesOperandsOnMalformedIntegerPayload(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: "not-an-int64"},
		{Kind: object.StringKind, Value: object.StringFromText("A")},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	err = NewStandardOperatorRegistry().Execute("widthshow", context)
	if !errors.Is(err, ErrTypeCheck) { t.Fatalf("widthshow malformed integer error = %v; want ErrTypeCheck", err) }
	if context.OperandStack.Len() != 4 { t.Fatalf("widthshow malformed integer left %d operands; want 4", context.OperandStack.Len()) }
}

func TestGraphicsCharPathOperatorBuildsPathAndConsumesOperands(t *testing.T) {
	surface, err := raster.NewSurface(64, 48)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 16, 1000)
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
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 10 scalefont setfont 8 24 moveto (A) false charpath"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("charpath left %d operands; want 0", context.OperandStack.Len())
	}
	if len(state.Path()) == 0 {
		t.Fatal("charpath did not append glyph contours")
	}
}

func TestGraphicsCharPathOperatorPreservesOperandsOnTypeError(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []object.Object{
		{Kind: object.StringKind, Value: object.StringFromText("A")},
		{Kind: object.IntegerKind, Value: int64(1)},
	} {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	err = NewStandardOperatorRegistry().Execute("charpath", context)
	if !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("charpath type error = %v; want ErrTypeCheck", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("charpath type error left %d operands; want 2", context.OperandStack.Len())
	}
}

func TestGraphicsGlyphShowOperatorUsesGlyphName(t *testing.T) {
	surface, err := raster.NewSurface(48, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 10 scalefont setfont 8 20 moveto /A glyphshow"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("glyphshow left %d operands; want 0", context.OperandStack.Len()) }
	operations := state.TextOperations()
	if len(operations) != 1 || operations[0].Encoding[0] != "A" {
		t.Fatalf("glyphshow text operations = %+v; want glyph A mapped at code 0", operations)
	}
}

func TestGraphicsGlyphShowOperatorPreservesOperandOnTypeError(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.StringFromText("A")}); err != nil { t.Fatal(err) }
	err = NewStandardOperatorRegistry().Execute("glyphshow", context)
	if !errors.Is(err, ErrTypeCheck) { t.Fatalf("glyphshow type error = %v; want ErrTypeCheck", err) }
	if context.OperandStack.Len() != 1 { t.Fatalf("glyphshow type error left %d operands; want 1", context.OperandStack.Len()) }
}

func TestGraphicsAWidthShowOperatorCombinesCharacterSpacing(t *testing.T) {
	surface, err := raster.NewSurface(80, 48)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica findfont 10 scalefont setfont 10 20 moveto 2 1 65 3 4 (ABA) awidthshow"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("awidthshow left %d operands; want 0", context.OperandStack.Len()) }
	operations := state.TextOperations()
	want := []graphics.Point{{X: 10, Y: 20}, {X: 21.67, Y: 25}, {X: 31.34, Y: 29}}
	if len(operations) != len(want) { t.Fatalf("awidthshow operations = %+v; want %d glyphs", operations, len(want)) }
	for i := range want {
		if math.Abs(operations[i].Origin.X-want[i].X) > 1e-9 || math.Abs(operations[i].Origin.Y-want[i].Y) > 1e-9 {
			t.Errorf("glyph %d origin = %+v; want %+v", i, operations[i].Origin, want[i])
		}
	}
	position, err := state.TextPosition()
	if err != nil { t.Fatal(err) }
	if math.Abs(position.X-43.01) > 1e-9 || math.Abs(position.Y-34) > 1e-9 {
		t.Fatalf("awidthshow final position = %+v; want (43.01,34)", position)
	}
}

func TestGraphicsAWidthShowOperatorPreservesOperandsOnTypeError(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(65)},
		{Kind: object.StringKind, Value: object.StringFromText("bad-ax")},
		{Kind: object.IntegerKind, Value: int64(4)},
		{Kind: object.StringKind, Value: object.StringFromText("A")},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	err = NewStandardOperatorRegistry().Execute("awidthshow", context)
	if !errors.Is(err, ErrTypeCheck) { t.Fatalf("awidthshow type error = %v; want ErrTypeCheck", err) }
	if context.OperandStack.Len() != 6 { t.Fatalf("awidthshow type error left %d operands; want 6", context.OperandStack.Len()) }
}

func TestGraphicsSelectFontOperatorFromSource(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica 24 selectfont 10 20 moveto (Hi) show"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 {
		t.Fatalf("selectfont/show left %d operands; want 0", context.OperandStack.Len())
	}
	operations := state.TextOperations()
	if len(operations) != 1 || operations[0].FontName != "Helvetica" {
		t.Fatalf("text operations = %+v; want one Helvetica run", operations)
	}
	if math.Abs(operations[0].Matrix.A-0.024) > 1e-12 || math.Abs(operations[0].Matrix.D-0.024) > 1e-12 {
		t.Fatalf("selected font matrix = %+v; want 24-point scale", operations[0].Matrix)
	}
}

func TestGraphicsSelectFontPreservesOperandsOnInvalidSize(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.NameKind, Value: "Helvetica"},
		{Kind: object.IntegerKind, Value: int64(0)},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	if err := NewStandardOperatorRegistry().Execute("selectfont", context); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("selectfont zero-size error = %v; want ErrRangeCheck", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("failed selectfont consumed operands: %d; want 2", context.OperandStack.Len())
	}
}

func TestGraphicsCurrentFontOperatorReturnsSelectedFontDictionary(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/Helvetica 18 selectfont currentfont"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 1 {
		t.Fatalf("currentfont stack length = %d; want 1", context.OperandStack.Len())
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	font, err := fontFromDictionary(value)
	if err != nil { t.Fatalf("currentfont result is not a valid font dictionary: %v", err) }
	if font.Name != "Helvetica" || math.Abs(font.Matrix.A-0.018) > 1e-12 || math.Abs(font.Matrix.D-0.018) > 1e-12 {
		t.Fatalf("currentfont = %+v; want Helvetica at 18 points", font)
	}
}

func TestGraphicsCurrentFontRequiresSelectedFont(t *testing.T) {
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(8, 4, 50)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	if err := NewStandardOperatorRegistry().Execute("currentfont", context); !errors.Is(err, ErrInvalidFont) {
		t.Fatalf("currentfont without selected font = %v; want ErrInvalidFont", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("failed currentfont changed operand stack: %d", context.OperandStack.Len())
	}
}


func TestGraphicsSelectFontSupportsCommonFontAliases(t *testing.T) {
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/ArialMT 12 selectfont 5 20 moveto (AV) show"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	operations := state.TextOperations()
	if len(operations) != 1 || operations[0].FontName != "ArialMT" {
		t.Fatalf("text operations = %+v; want one ArialMT run", operations)
	}
	font, selected := state.CurrentFont()
	if !selected || font.Name != "ArialMT" {
		t.Fatalf("selected font = %+v, %v; want ArialMT", font, selected)
	}
}


func TestGraphicsSelectFontSupportsLiberationBase14CompatibleFonts(t *testing.T) {
	for _, name := range []string{
		"LiberationSans", "LiberationSans-Regular", "LiberationSans-Bold",
		"LiberationSans-Italic", "LiberationSans-BoldItalic",
		"LiberationSerif", "LiberationSerif-Regular", "LiberationSerif-Bold",
		"LiberationSerif-Italic", "LiberationSerif-BoldItalic",
		"LiberationMono", "LiberationMono-Regular", "LiberationMono-Bold",
		"LiberationMono-Italic", "LiberationMono-BoldItalic",
	} {
		t.Run(name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			source := []byte("/" + name + " 12 selectfont 5 20 moveto (AV) show")
			parsed, err := parser.ParseSource(source)
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute findfont/selectfont/show for %q: %v", name, err)
			}
			font, ok := state.CurrentFont()
			if !ok || font.Name != name {
				t.Fatalf("selected font = %+v, %v; want original alias %q", font, ok, name)
			}
			operations := state.TextOperations()
			if len(operations) != 1 || operations[0].FontName != name || operations[0].Text != "AV" {
				t.Fatalf("text operations = %+v; want one %q run", operations, name)
			}
		})
	}
}


func TestGraphicsSelectFontSupportsURWBase14CompatibleFonts(t *testing.T) {
	for _, name := range []string{"NimbusSans-Regular", "NimbusRoman-Bold", "NimbusMonoPS-Italic"} {
		t.Run(name, func(t *testing.T) {
			surface, err := raster.NewSurface(64, 32)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			source := []byte("/" + name + " 12 selectfont 5 20 moveto (AV) show")
			parsed, err := parser.ParseSource(source)
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			font, ok := state.CurrentFont()
			if !ok || font.Name != name { t.Fatalf("selected font = %+v, %v", font, ok) }
		})
	}
}


func TestGraphicsFontEncodingSurvivesDictionaryRoundTripAndScale(t *testing.T) {
	font, err := graphics.NewFont("Helvetica", graphics.Matrix{A: 0.001, D: 0.001})
	if err != nil { t.Fatal(err) }
	encoding := font.Encoding
	encoding['A'] = "B"
	font = font.WithEncoding(encoding)
	dictionary, err := fontDictionary(font)
	if err != nil { t.Fatal(err) }
	value := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	restored, err := fontFromDictionary(value)
	if err != nil { t.Fatal(err) }
	if name, ok := restored.GlyphName('A'); !ok || name != "B" {
		t.Fatalf("restored Encoding[A] = %q, %v; want B", name, ok)
	}
	surface, err := raster.NewSurface(64, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(12)}); err != nil { t.Fatal(err) }
	if err := operatorScaleFont(context); err != nil { t.Fatal(err) }
	if err := operatorSetFont(context); err != nil { t.Fatal(err) }
	selected, ok := state.CurrentFont()
	if !ok {
		t.Fatal("setfont did not select the scaled font")
	}
	if name, ok := selected.GlyphName('A'); !ok || name != "B" {
		t.Fatalf("scaled selected Encoding[A] = %q, %v; want B", name, ok)
	}

	expected, err := graphics.NewFont("Helvetica", graphics.Matrix{A: 0.012, D: 0.012})
	if err != nil {
		t.Fatal(err)
	}
	wantWidth, err := expected.StringWidth([]byte("B"))
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("A"))}); err != nil {
		t.Fatal(err)
	}
	if err := operatorStringWidth(context); err != nil {
		t.Fatal(err)
	}
	yValue, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	xValue, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	gotX, xOK := numeric(xValue)
	gotY, yOK := numeric(yValue)
	if !xOK || !yOK || math.Abs(gotX-wantWidth.X) > 1e-9 || math.Abs(gotY-wantWidth.Y) > 1e-9 {
		t.Fatalf("encoded stringwidth = (%v,%v); want (%v,%v)", gotX, gotY, wantWidth.X, wantWidth.Y)
	}
	if err := state.MoveTo(4, 28); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("A"))}); err != nil {
		t.Fatal(err)
	}
	if err := operatorShow(context); err != nil {
		t.Fatal(err)
	}
	operations := state.TextOperations()
	if len(operations) != 1 || operations[0].Text != "A" {
		t.Fatalf("encoded show operations = %+v; want original code byte retained", operations)
	}
}


func TestGraphicsFontDictionaryRejectsMalformedEncoding(t *testing.T) {
	font, err := graphics.NewFont("Helvetica", graphics.Matrix{A: 0.001, D: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := fontDictionary(font)
	if err != nil {
		t.Fatal(err)
	}
	short := object.ArrayFrom([]object.Object{{Kind: object.LiteralNameKind, Value: "A"}})
	if err := dictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: "Encoding"}, object.Object{Kind: object.ArrayKind, Value: short}); err != nil {
		t.Fatal(err)
	}
	if _, err := fontFromDictionary(object.Object{Kind: object.DictionaryKind, Value: dictionary}); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("short Encoding error = %v; want rangecheck", err)
	}

	dictionary, err = fontDictionary(font)
	if err != nil {
		t.Fatal(err)
	}
	invalid := make([]object.Object, 256)
	for i, name := range font.Encoding {
		if name == "" {
			invalid[i] = object.Object{Kind: object.NullKind}
		} else {
			invalid[i] = object.Object{Kind: object.LiteralNameKind, Value: name}
		}
	}
	invalid[65] = object.Object{Kind: object.IntegerKind, Value: int64(65)}
	if err := dictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: "Encoding"}, object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(invalid)}); err != nil {
		t.Fatal(err)
	}
	if _, err := fontFromDictionary(object.Object{Kind: object.DictionaryKind, Value: dictionary}); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("invalid Encoding entry error = %v; want typecheck", err)
	}
}


func TestStandardEncodingIsAvailableAndIsolatedFromFontEncodingMutation(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 1000)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	source := "/Helvetica findfont /Encoding get dup 65 /B put pop StandardEncoding length 65 StandardEncoding exch get"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute StandardEncoding lookup after custom font mutation: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack depth = %d; want array length and glyph name", context.OperandStack.Len())
	}
	glyph, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	if glyph.Kind != object.LiteralNameKind || glyph.Value != "A" {
		t.Fatalf("StandardEncoding[65] = %#v; want literal name A", glyph)
	}
	length, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	if length.Kind != object.IntegerKind || length.Value != int64(256) {
		t.Fatalf("StandardEncoding length = %#v; want 256", length)
	}
}

func TestGraphicsSetMiterLimitOperator(t *testing.T) {
	for _, test := range []struct{name,source string; want float64; wantError error}{
		{name:"integer",source:"2 setmiterlimit",want:2},
		{name:"real",source:"1.5 setmiterlimit",want:1.5},
		{name:"zero",source:"0 setmiterlimit",wantError:ErrRangeCheck},
		{name:"negative",source:"-1 setmiterlimit",wantError:ErrRangeCheck},
		{name:"wrong type",source:"(wide) setmiterlimit",wantError:ErrTypeCheck},
	} {
		t.Run(test.name,func(t *testing.T){
			surface,err:=raster.NewSurface(4,4);if err!=nil{t.Fatal(err)}
			state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100);if err!=nil{t.Fatal(err)}
			if err:=context.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32);if err!=nil{t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
			program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
			err=interpreter.Execute(program)
			if test.wantError!=nil { if !errors.Is(err,test.wantError){t.Fatalf("Execute error = %v; want %v",err,test.wantError)}; if context.OperandStack.Len()!=1{t.Fatalf("failed setmiterlimit consumed operand: %d",context.OperandStack.Len())}; return }
			if err!=nil{t.Fatal(err)}
			if state.MiterLimit()!=test.want{t.Fatalf("miter limit = %v; want %v",state.MiterLimit(),test.want)}
			if context.OperandStack.Len()!=0{t.Fatalf("operand stack depth = %d; want 0",context.OperandStack.Len())}
		})
	}
}


// TestStandardRegistryPublishesMiterLimitInSystemDictionary guards the full
// registry-to-systemdict path used by render.RenderPages.
func TestStandardRegistryPublishesMiterLimitInSystemDictionary(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if !registry.Has("setmiterlimit") {
		t.Fatal("standard operator registry does not contain setmiterlimit")
	}
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 32)
	if err != nil {
		t.Fatal(err)
	}
	resolved, found, err := context.DictionaryStack.Lookup(object.Object{Kind: object.LiteralNameKind, Value: "setmiterlimit"})
	if err != nil {
		t.Fatal(err)
	}
	if !found || resolved.Kind != object.OperatorKind || resolved.Value != "setmiterlimit" {
		t.Fatalf("systemdict setmiterlimit = (%#v, found=%v); want executable operator", resolved, found)
	}
	parsed, err := parser.ParseSource([]byte("2 setmiterlimit"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute systemdict setmiterlimit: %v", err)
	}
	if got := state.MiterLimit(); got != 2 {
		t.Fatalf("miter limit after systemdict dispatch = %v; want 2", got)
	}
}


// TestGraphicsRectStrokeMatrixErrorsPreserveOperandsAndCTM verifies that
// malformed optional matrices and unrepresentable concatenations fail before
// rectstroke consumes operands or mutates the current transformation matrix.
func TestGraphicsRectStrokeMatrixErrorsPreserveOperandsAndCTM(t *testing.T) {
	for _, test := range []struct {
		name   string
		setup  string
		source string
		want   error
	}{
		{name: "short matrix", source: "1 2 3 4 [1 2] rectstroke", want: ErrRangeCheck},
		{name: "nonnumeric matrix component", source: "1 2 3 4 [1 0 0 1 0 (bad)] rectstroke", want: ErrTypeCheck},
		{name: "matrix multiplication overflow", setup: "1e308 1 scale", source: "1 2 3 4 [2 0 0 1 0 0] rectstroke", want: ErrRangeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(16, 16)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			if test.setup != "" {
				parsedSetup, err := parser.ParseSource([]byte(test.setup))
				if err != nil { t.Fatal(err) }
				setupProgram, err := object.Convert(parsedSetup)
				if err != nil { t.Fatal(err) }
				if err := interpreter.Execute(setupProgram); err != nil { t.Fatalf("setup execution: %v", err) }
			}
			// Compare against the CTM immediately before rectstroke. A preceding
			// scale is valid setup and must not be mistaken for mutation by the
			// failing optional-matrix operation.
			originalCTM := state.CTM()
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.want) {
				t.Fatalf("Execute error = %v; want %v", err, test.want)
			}
			if got := context.OperandStack.Len(); got != 5 {
				t.Fatalf("failed rectstroke operand depth = %d; want 5", got)
			}
			if got := state.CTM(); got != originalCTM {
				t.Fatalf("failed rectstroke changed CTM: got %+v, want %+v", got, originalCTM)
			}
		})
	}
}


func TestGraphicsRectStrokeFromSource(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("1 0 0 setrgbcolor 2 2 10 10 rectstroke"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack has %d values after rectstroke; want 0", context.OperandStack.Len())
	}
	if got := surface.RGBA().RGBAAt(2, 6); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("rectstroke edge pixel = %+v; want opaque red", got)
	}
	if got := surface.RGBA().RGBAAt(6, 6); got.A != 0 {
		t.Fatalf("rectstroke interior pixel = %+v; want transparent", got)
	}
}

func TestGraphicsRectStrokeOperandErrorsPreserveStack(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.StringKind, Value: object.NewString([]byte("bad"))},
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.IntegerKind, Value: int64(4)},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	if err := registry.Execute("rectstroke", context); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("rectstroke type error = %v; want typecheck", err)
	}
	if context.OperandStack.Len() != 4 {
		t.Fatalf("rectstroke consumed operands on type error: %d", context.OperandStack.Len())
	}
	if err := registry.Execute("rectstroke", nil); err == nil {
		t.Fatal("rectstroke succeeded without execution context")
	}
}


func TestImageDictionaryUsesActiveDeviceNColorSpace(t *testing.T) {
	tests := []struct { name, source string; want color.RGBA; selfContained bool }{
		{name:"two component DeviceN with Decode",source:"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource <40c0> put dup /Decode [0 1 0 1] put image",want:color.RGBA{G:192,A:255}},
		{name:"self-contained explicit DeviceN color space without setcolorspace",source:"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put dup /DataSource <40c0> put image",want:color.RGBA{G:192,A:255},selfContained:true},
		{name:"self-contained DeviceN with DeviceGray alternate",source:"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace [/DeviceN [/GrayInk] /DeviceGray { pop 0 }] put dup /DataSource <80> put image",want:color.RGBA{A:255},selfContained:true},
		{name:"self-contained DeviceN with DeviceCMYK alternate",source:"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace [/DeviceN [/Cyan /Magenta /Yellow /Black] /DeviceCMYK { pop pop pop pop 0 0 0 0 }] put dup /DataSource <20406080> put image",want:color.RGBA{R:255,G:255,B:255,A:255},selfContained:true},
		{name:"explicit DeviceN color space with string source",source:"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /DataSource <40c0> put image",want:color.RGBA{G:192,A:255}},
		{name:"explicit DeviceN color space with string source and Decode",source:"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /Decode [0 1 0 1] put dup /DataSource <40c0> put image",want:color.RGBA{G:192,A:255}},
		{name:"explicit DeviceN color space with 12-bit string source",source:"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /DataSource <400c00> put image",want:color.RGBA{G:191,A:255}},
		{name:"packed four-bit DeviceN samples",source:"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 4 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource <0f> put image",want:color.RGBA{G:255,A:255}},
		{name:"four component CMYK alternate and deferred source changes color space",source:"[/DeviceN [/Cyan /Magenta /Yellow /Black] /DeviceCMYK { pop pop pop pop 0 0 0 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /DataSource { [/DeviceGray] setcolorspace <20406080> } put image",want:color.RGBA{R:255,G:255,B:255,A:255}},
	}
	for _, test := range tests { t.Run(test.name,func(t *testing.T){
		surface,err:=raster.NewSurface(1,1);if err!=nil{t.Fatal(err)}
		state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
		ctx,err:=NewExecutionContext(64,16,2048);if err!=nil{t.Fatal(err)}
		if err:=ctx.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
		parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
		program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
		interpreter,err:=NewInterpreter(ctx,NewStandardOperatorRegistry(),256);if err!=nil{t.Fatal(err)}
		if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
		if got:=surface.RGBA().RGBAAt(0,0);got!=test.want{t.Fatalf("DeviceN image pixel=%+v; want %+v",got,test.want)}
		operations:=state.ImageOperations()
		if len(operations)!=1{t.Fatalf("image operation count=%d; want 1",len(operations))}
		if operations[0].ColorSpace!=graphics.ImageColorSpaceRGB{t.Fatalf("DeviceN image snapshot color space=%v; want converted RGB",operations[0].ColorSpace)}
		if test.selfContained {
			if _, selected := state.CurrentDeviceNColorSpace(); selected {
				t.Fatal("image-local DeviceN descriptor changed the active graphics-state color space")
			}
		}
	})}
}

func TestImageDictionaryDeviceNNoneColorants(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		data string
		want color.RGBA
		wantOperations int
	}{
		{
			name: "all None suppresses image without selected graphics-state DeviceN",
			colorSpace: "[/DeviceN [/None /None] /DeviceRGB { pop pop 0 1 0 }]",
			data: "<40c0>",
			want: color.RGBA{R: 255, A: 255},
			wantOperations: 0,
		},
		{
			name: "mixed None preserves tint component position",
			colorSpace: "[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }]",
			data: "<40c0>",
			want: color.RGBA{G: 192, A: 255},
			wantOperations: 1,
		},
		{
			name: "repeated None colorants remain non-output when all are None",
			colorSpace: "[/DeviceN [/None /None /None] /DeviceGray { pop pop pop 0.5 }]",
			data: "<4080c0>",
			want: color.RGBA{R: 255, A: 255},
			wantOperations: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }
			if err := state.RectFill(0, 0, 1, 1); err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
				"dup /ColorSpace " + test.colorSpace + " put dup /DataSource " + test.data + " put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("DeviceN image pixel = %+v; want %+v", got, test.want)
			}
			if got := len(state.ImageOperations()); got != test.wantOperations {
				t.Fatalf("DeviceN image operation count = %d; want %d", got, test.wantOperations)
			}
			if _, selected := state.CurrentDeviceNColorSpace(); selected {
				t.Fatal("image-local DeviceN descriptor changed active graphics-state color space")
			}
		})
	}
}

func TestImageDictionaryRejectsInvalidExplicitDeviceNColorSpace(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		want error
	}{
		{
			name: "duplicate colorant names",
			colorSpace: "[/DeviceN [/Orange /Orange] /DeviceRGB { exch pop 0 exch 0 }]",
			want: ErrRangeCheck,
		},
		{
			name: "unsupported alternate color space",
			colorSpace: "[/DeviceN [/Orange /Blue] /DeviceLab { exch pop 0 exch 0 }]",
			want: ErrRangeCheck,
		},
		{
			name: "unsupported TintTransform operator",
			colorSpace: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop sin exch 0 }]",
			want: ErrRangeCheck,
		},
		{
			name: "non-procedure TintTransform",
			colorSpace: "[/DeviceN [/Orange /Blue] /DeviceRGB 1]",
			want: ErrTypeCheck,
		},
		{
			name: "empty colorant array",
			colorSpace: "[/DeviceN [] /DeviceRGB { 0 0 0 }]",
			want: ErrRangeCheck,
		},
		{
			name: "too many colorants",
			colorSpace: "[/DeviceN [/C1 /C2 /C3 /C4 /C5 /C6 /C7 /C8 /C9 /C10 /C11 /C12 /C13 /C14 /C15 /C16 /C17] /DeviceRGB { pop pop pop 0 0 0 }]",
			want: ErrRangeCheck,
		},
		{
			name: "non-name colorant",
			colorSpace: "[/DeviceN [/Orange 2] /DeviceRGB { exch pop 0 exch 0 }]",
			want: ErrTypeCheck,
		},
		{
			name: "All colorant is reserved",
			colorSpace: "[/DeviceN [/Orange /All] /DeviceRGB { exch pop 0 exch 0 }]",
			want: ErrRangeCheck,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
				"dup /ColorSpace " + test.colorSpace + " put dup /DataSource <40c0> put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.want) {
				t.Fatalf("Execute() error = %v; want %v", err, test.want)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want 0 for invalid explicit DeviceN descriptor", got)
			}
		})
	}
}

func TestImageOperatorSupportsTwelveBitSamples(t *testing.T) {
	tests := []struct {
		name, source string
		width, height int
		want []color.RGBA
	}{
		{
			name: "string source decodes byte-aligned grayscale rows",
			source: "1 2 12 [1 0 0 1 0 0] <abc01230> image",
			width: 1, height: 2,
			want: []color.RGBA{{R:171,G:171,B:171,A:255},{R:18,G:18,B:18,A:255}},
		},
		{
			name: "procedure source decodes byte-aligned grayscale rows",
			source: "1 2 12 [1 0 0 1 0 0] { <abc01230> } image",
			width: 1, height: 2,
			want: []color.RGBA{{R:171,G:171,B:171,A:255},{R:18,G:18,B:18,A:255}},
		},
		{
			name: "procedure source assembles 12-bit samples across single-byte chunks",
			source: "/n 0 def 1 2 12 [1 0 0 1 0 0] { n 0 eq { /n 1 def <ab> } { n 1 eq { /n 2 def <c0> } { n 2 eq { /n 3 def <12> } { n 3 eq { /n 4 def <30> } { <> } ifelse } ifelse } ifelse } ifelse } image",
			width: 1, height: 2,
			want: []color.RGBA{{R:171,G:171,B:171,A:255},{R:18,G:18,B:18,A:255}},
		},
		{
			name: "string source resets 12-bit sample packing at each byte-aligned row",
			source: "3 2 12 [3 0 0 2 0 0] <123abcdef00804567890> image",
			width: 3, height: 2,
			want: []color.RGBA{
				{R:18,G:18,B:18,A:255}, {R:171,G:171,B:171,A:255}, {R:222,G:222,B:222,A:255},
				{R:8,G:8,B:8,A:255}, {R:69,G:69,B:69,A:255}, {R:120,G:120,B:120,A:255},
			},
		},
		{
			name: "procedure source resets 12-bit sample packing at each byte-aligned row across single-byte chunks",
			source: "/chunks [<12> <3a> <bc> <de> <f0> <08> <04> <56> <78> <90>] def /n 0 def 3 2 12 [3 0 0 2 0 0] { n 10 lt { chunks n get /n n 1 add def } { <> } ifelse } image",
			width: 3, height: 2,
			want: []color.RGBA{
				{R:18,G:18,B:18,A:255}, {R:171,G:171,B:171,A:255}, {R:222,G:222,B:222,A:255},
				{R:8,G:8,B:8,A:255}, {R:69,G:69,B:69,A:255}, {R:120,G:120,B:120,A:255},
			},
		},
		{
			name: "procedure source drops an incomplete trailing 12-bit row",
			source: "/n 0 def 1 2 12 [1 0 0 1 0 0] { n 0 eq { /n 1 def <abc0> } { n 1 eq { /n 2 def <12> } { <> } ifelse } ifelse } image",
			width: 1, height: 2,
			want: []color.RGBA{{R:171,G:171,B:171,A:255},{A:0}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, test.height)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := ctx.OperandStack.Len(); got != 0 { t.Fatalf("operand stack depth = %d; want 0", got) }
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operation count = %d; want 1", len(operations)) }
			for i, want := range test.want {
				x, y := i%test.width, i/test.width
				if got := operations[0].Pixels.RGBAAt(x,y); got != want {
					t.Errorf("pixel (%d,%d) = %+v; want %+v", x, y, got, want)
				}
			}
		})
	}
}

func TestImageDictionarySupportsTwelveBitSamples(t *testing.T) {
	tests := []struct {
		name string
		source string
		width, height int
		want []color.RGBA
	}{
		{
			name: "DeviceGray rows are independently byte aligned",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <abc01230> put image",
			width: 1, height: 2, want: []color.RGBA{{R:171,G:171,B:171,A:255},{R:18,G:18,B:18,A:255}},
		},
		{
			name: "DeviceRGB samples straddle byte boundaries",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource <123abcfff0> put image",
			width: 1, height: 1, want: []color.RGBA{{R:18,G:171,B:255,A:255}},
		},
		{
			name: "DeviceGray Decode maps the full 12-bit range",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <fff0> put dup /Decode [0 0.5] put image",
			width: 1, height: 1, want: []color.RGBA{{R:128,G:128,B:128,A:255}},
		},
		{
			name: "DeviceN Decode is applied before 12-bit TintTransform",
			source: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource <800fff> put dup /Decode [0 1 0 0.5] put image",
			width: 1, height: 1, want: []color.RGBA{{G:128,A:255}},
		},
		{
			name: "DeviceN 12-bit samples use byte-aligned rows and per-component Decode",
			source: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put dup /DataSource <800fff000000> put dup /Decode [0 1 0 0.5] put image",
			width: 1, height: 2, want: []color.RGBA{{G:128,A:255},{A:255}},
		},
		{
			name: "DeviceN 12-bit procedure source resumes once per row",
			source: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put dup /DataSource { <800fff> } put dup /Decode [0 1 0 0.5] put image",
			width: 1, height: 2, want: []color.RGBA{{G:128,A:255},{G:128,A:255}},
		},
		{
			name: "DeviceN procedure source keeps complete rows and drops an incomplete image tail",
			source: "/n 0 def [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put dup /DataSource { n 0 eq { /n 1 def <800fff> } { <> } ifelse } put dup /Decode [0 1 0 0.5] put image",
			width: 1, height: 2, want: []color.RGBA{{G:128,A:255},{A:0}},
		},
		{
			name: "DeviceN procedure source drops a partial final 12-bit row",
			source: "/n 0 def [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put dup /DataSource { n 0 eq { /n 1 def <800fff> } { n 1 eq { /n 2 def <80> } { <> } ifelse } ifelse } put dup /Decode [0 1 0 0.5] put image",
			width: 1, height: 2, want: []color.RGBA{{G:128,A:255},{A:0}},
		},
		{
			name: "DeviceGray procedure source supplies 12-bit rows",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { <abc01230> } put image",
			width: 1, height: 2, want: []color.RGBA{{R:171,G:171,B:171,A:255},{R:18,G:18,B:18,A:255}},
		},
		{
			name: "DeviceGray procedure source aligns 12-bit rows across single-byte chunks",
			source: "/chunks [<12> <3a> <bc> <de> <f0> <08> <04> <56> <78> <90>] def /n 0 def 8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [3 0 0 2 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { n 10 lt { chunks n get /n n 1 add def } { <> } ifelse } put image",
			width: 3, height: 2, want: []color.RGBA{
				{R:18,G:18,B:18,A:255}, {R:171,G:171,B:171,A:255}, {R:222,G:222,B:222,A:255},
				{R:8,G:8,B:8,A:255}, {R:69,G:69,B:69,A:255}, {R:120,G:120,B:120,A:255},
			},
		},
		{
			name: "DeviceRGB procedure source aligns 12-bit component rows across single-byte chunks",
			source: "/chunks [<12> <3a> <bc> <de> <f0> <08> <04> <56> <78> <90>] def /n 0 def 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource { n 10 lt { chunks n get /n n 1 add def } { <> } ifelse } put image",
			width: 1, height: 2, want: []color.RGBA{
				{R:18,G:171,B:222,A:255},
				{R:8,G:69,B:120,A:255},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, test.height)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operation count = %d; want 1", len(operations)) }
			pixels := operations[0].Pixels
			for index, want := range test.want {
				x, y := index%test.width, index/test.width
				if got := pixels.RGBAAt(x,y); got != want { t.Errorf("pixel (%d,%d) = %+v; want %+v",x,y,got,want) }
			}
		})
	}
}

func TestSetColorSpaceAcceptsDirectDeviceNamesAtomically(t *testing.T) {
	tests := []struct {
		name string
		source string
		want graphics.DeviceColorSpace
	}{
		{name: "DeviceGray", source: "/DeviceGray setcolorspace", want: graphics.DeviceGrayColorSpace},
		{name: "DeviceRGB", source: "/DeviceRGB setcolorspace", want: graphics.DeviceRGBColorSpace},
		{name: "DeviceCMYK", source: "/DeviceCMYK setcolorspace", want: graphics.DeviceCMYKColorSpace},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetDeviceColorSpace(graphics.DeviceRGBColorSpace); err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(8, 4, 64)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := state.CurrentDeviceColorSpace(); got != test.want {
				t.Fatalf("current device color space = %v; want %v", got, test.want)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
		})
	}

	for _, test := range []struct {
		name string
		source string
		want error
	}{
		{name: "unsupported name", source: "/DeviceN setcolorspace", want: ErrRangeCheck},
		{name: "wrong operand type", source: "42 setcolorspace", want: ErrTypeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetDeviceColorSpace(graphics.DeviceRGBColorSpace); err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(8, 4, 64)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.want) {
				t.Fatalf("setcolorspace error = %v; want %v", err, test.want)
			}
			if got := state.CurrentDeviceColorSpace(); got != graphics.DeviceRGBColorSpace {
				t.Fatalf("failed setcolorspace changed device color space to %v", got)
			}
			if got := context.OperandStack.Len(); got != 1 {
				t.Fatalf("failed setcolorspace operand stack depth = %d; want 1", got)
			}
		})
	}
}

func TestSetColorSpaceDeviceNValidationPrecedesGraphicsStateLookup(t *testing.T) {
	tests := []struct {
		name string
		source string
		want error
	}{
		{
			name: "invalid colorant type precedes missing graphics state",
			source: "[/DeviceN [42] /DeviceRGB { 0 }] setcolorspace",
			want: ErrTypeCheck,
		},
		{
			name: "unsupported alternate precedes invalid tint transform",
			source: "[/DeviceN [/Ink] /DevicePattern { bogus }] setcolorspace",
			want: ErrRangeCheck,
		},
		{
			name: "unsupported tint operator precedes missing graphics state",
			source: "[/DeviceN [/Ink] /DeviceRGB { bogus }] setcolorspace",
			want: ErrUndefinedName,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 128)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, test.want) {
				t.Fatalf("setcolorspace error = %v; want %v", err, test.want)
			}
			if got := context.OperandStack.Len(); got != 1 {
				t.Fatalf("operand stack depth = %d; want original DeviceN array retained", got)
			}
		})
	}
}

func TestImageDictionarySupportsDeviceCMYK(t *testing.T) {
	tests := []struct { name, source string; want color.RGBA }{
		{name:"explicit CMYK 8-bit string samples",source:"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceCMYK put dup /DataSource <00ff0080> put image",want:color.RGBA{R:127,G:0,B:127,A:255}},
		{name:"current CMYK 12-bit samples with Decode",source:"/DeviceCMYK setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource <000fff800000> put dup /Decode [0 1 0 1 0 1 0 1] put image",want:color.RGBA{R:255,G:0,B:127,A:255}},
		{name:"procedure source CMYK 12-bit samples",source:"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceCMYK put dup /DataSource { <000fff800000> } put image",want:color.RGBA{R:255,G:0,B:127,A:255}},
	}
	for _, test := range tests { t.Run(test.name,func(t *testing.T){
		surface,err:=raster.NewSurface(1,1);if err!=nil{t.Fatal(err)}
		state,err:=graphics.NewState(surface);if err!=nil{t.Fatal(err)}
		ctx,err:=NewExecutionContext(64,16,4096);if err!=nil{t.Fatal(err)}
		if err:=ctx.AttachGraphicsState(state);err!=nil{t.Fatal(err)}
		parsed,err:=parser.ParseSource([]byte(test.source));if err!=nil{t.Fatal(err)}
		program,err:=object.Convert(parsed);if err!=nil{t.Fatal(err)}
		interpreter,err:=NewInterpreter(ctx,NewStandardOperatorRegistry(),256);if err!=nil{t.Fatal(err)}
		if err:=interpreter.Execute(program);err!=nil{t.Fatal(err)}
		operations:=state.ImageOperations()
		if len(operations)!=1{t.Fatalf("image operation count=%d; want 1",len(operations))}
		if operations[0].ColorSpace!=graphics.ImageColorSpaceRGB{t.Fatalf("CMYK image snapshot color space=%v; want converted RGB",operations[0].ColorSpace)}
		if got:=operations[0].Pixels.RGBAAt(0,0);got!=test.want{t.Fatalf("pixel=%+v; want %+v",got,test.want)}
	}) }
}

func TestImageOperatorSupportsLevelTwoDecodeDictionaries(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
		wantErr error
	}{
		{
			name: "inverted DeviceGray",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <00> put dup /Decode [1 0] put image",
			want: color.RGBA{R:255,G:255,B:255,A:255},
		},
		{
			name: "component-specific DeviceRGB",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource <00ff80> put dup /Decode [1 0 0 1 0.25 0.75] put image",
			want: color.RGBA{R:255,G:255,B:128,A:255},
		},
		{
			name: "procedure DataSource applies Decode",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { <00> } put dup /Decode [1 0] put image",
			want: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		},
		{
			name: "nested procedure DataSource",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource { { <804020> } exec } put image",
			want: color.RGBA{R: 128, G: 64, B: 32, A: 255},
		},
		{
			name: "clamp independently decoded RGB components",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource <00ff80> put dup /Decode [-1 2 2 -1 0.25 0.75] put image",
			want: color.RGBA{R: 0, G: 0, B: 128, A: 255},
		},
		{
			name: "reject Decode array with wrong component count",
			source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource <000000> put dup /Decode [0 1] put image",
			wantErr: ErrRangeCheck,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) { t.Fatalf("error = %v; want %v", err, test.wantErr) }
				if context.OperandStack.Len() != 1 { t.Fatalf("failed image consumed dictionary operand; stack depth = %d", context.OperandStack.Len()) }
				if len(state.ImageOperations()) != 0 { t.Fatal("failed image recorded an image operation") }
				return
			}
			if err != nil { t.Fatal(err) }
			if context.OperandStack.Len() != 0 { t.Fatalf("stack depth = %d; want 0", context.OperandStack.Len()) }
			if got := color.RGBAModel.Convert(surface.RGBA().RGBAAt(0, 0)).(color.RGBA); got != test.want {
				t.Fatalf("decoded pixel = %+v; want %+v", got, test.want)
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourceHonorsExecutionBudget(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 8, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { <> } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v; want %v", err, ErrExecutionLimit)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0 after continuation execution", got)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for incomplete data source", got)
	}
}



func TestImageDictionaryProcedureDataSourceBudgetPreservesCallerOperands(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 8, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	callerValue := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	if err := context.OperandStack.Push(callerValue); err != nil {
		t.Fatal(err)
	}
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { <> } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v; want %v", err, ErrExecutionLimit)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d; want caller's one value preserved", got)
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, callerValue) {
		t.Fatalf("caller operand = %#v; want %#v", got, callerValue)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for incomplete data source", got)
	}
}


func TestImageDictionaryProcedureDataSourceReadsExactByteCount(t *testing.T) {
	tests := []struct {
		name string
		dataSource string
		want [2]uint8
	}{
		{name: "repeated short chunks", dataSource: "{ <40> }", want: [2]uint8{64, 64}},
		{name: "truncate oversized final chunk", dataSource: "{ <4080ff> }", want: [2]uint8{64, 128}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := "8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource " + test.dataSource + " put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := context.OperandStack.Len(); got != 0 { t.Fatalf("operand stack depth = %d; want 0", got) }
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operation count = %d; want 1", len(operations)) }
			pixels := operations[0].Pixels
			if pixels == nil {
				t.Fatal("decoded image pixels are nil")
			}
			if pixels.Bounds().Dx() != 2 || pixels.Bounds().Dy() != 1 {
				t.Fatalf("decoded image bounds = %v; want 2x1", pixels.Bounds())
			}
			for x, want := range test.want {
				got := color.RGBAModel.Convert(pixels.At(x, 0)).(color.RGBA)
				if got != (color.RGBA{R: want, G: want, B: want, A: 255}) {
					t.Errorf("decoded pixel %d = %+v; want gray %d", x, got, want)
				}
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourcePrematureEndLeavesRemainderUnpainted(t *testing.T) {
	for _, test := range []struct {
		name, dataSource string
		wantRows int
	}{
		{name: "empty source", dataSource: "{ () }", wantRows: 0},
		{name: "one complete row", dataSource: "{ imageSourceChunkCount 0 eq { /imageSourceChunkCount 1 def <4080> } { () } ifelse }", wantRows: 1},
		{name: "discard incomplete final row", dataSource: "{ imageSourceChunkCount 0 eq { /imageSourceChunkCount 1 def <4080c0> } { () } ifelse }", wantRows: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := "/imageSourceChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 2 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource " + test.dataSource + " put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := ctx.OperandStack.Len(); got != 0 { t.Fatalf("operand stack depth = %d; want 0", got) }
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			pixels := operations[0].Pixels
			if pixels.Bounds().Dx() != 2 || pixels.Bounds().Dy() != 2 { t.Fatalf("snapshot bounds = %v; want full 2x2 geometry", pixels.Bounds()) }
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					got := pixels.RGBAAt(x, y)
					if y < test.wantRows {
						if got.A != 255 { t.Errorf("complete-row pixel (%d,%d) alpha = %d; want 255", x, y, got.A) }
					} else if got.A != 0 {
						t.Errorf("unavailable pixel (%d,%d) alpha = %d; want transparent", x, y, got.A)
					}
				}
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourcePrematureEndAlignsTwelveBitRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	source := "/gray12ChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { gray12ChunkCount 0 eq { /gray12ChunkCount 1 def <abc012> } { () } ifelse } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	pixels := operations[0].Pixels
	if got := pixels.RGBAAt(0, 0); got != (color.RGBA{R: 171, G: 171, B: 171, A: 255}) {
		t.Fatalf("complete 12-bit row pixel = %+v; want gray 171", got)
	}
	if got := pixels.RGBAAt(0, 1).A; got != 0 {
		t.Fatalf("incomplete 12-bit row alpha = %d; want transparent", got)
	}
}

func TestImageDictionaryProcedureDataSourcePrematureEndAlignsTwelveBitMulticomponentRows(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
	}{
		{
			name: "RGB row with partial following row",
			source: "/rgb12ChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource { rgb12ChunkCount 0 eq { /rgb12ChunkCount 1 def <123abcfff045> } { () } ifelse } put image",
			want: color.RGBA{R: 18, G: 171, B: 255, A: 255},
		},
		{
			name: "CMYK row with partial following row",
			source: "/cmyk12ChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceCMYK put dup /DataSource { cmyk12ChunkCount 0 eq { /cmyk12ChunkCount 1 def <000fff80000012> } { () } ifelse } put image",
			want: color.RGBA{R: 255, G: 0, B: 127, A: 255},
		},
		{
			name: "DeviceN row with partial following row",
			source: "/devN12ChunkCount 0 def [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource { devN12ChunkCount 0 eq { /devN12ChunkCount 1 def <800fff12> } { () } ifelse } put image",
			want: color.RGBA{G: 255, A: 255},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }

			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			if got := operations[0].Pixels.RGBAAt(0, 0); got != test.want {
				t.Fatalf("complete 12-bit row pixel = %+v; want %+v", got, test.want)
			}
			if got := operations[0].Pixels.RGBAAt(0, 1).A; got != 0 {
				t.Fatalf("incomplete 12-bit row alpha = %d; want transparent", got)
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourcePrematureEndAlignsTwelveBitMultiPixelRowsWithDecode(t *testing.T) {
	tests := []struct {
		name string
		source string
		width int
		want []color.RGBA
	}{
		{
			name: "RGB two-pixel row with reversed red Decode",
			source: "/rgb12DecodeChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceRGB put dup /DataSource { rgb12DecodeChunkCount 0 eq { /rgb12DecodeChunkCount 1 def <000fff800fff0004001234> } { () } ifelse } put dup /Decode [1 0 0 1 0 1] put image",
			width: 2,
			want: []color.RGBA{
				{R: 255, G: 255, B: 128, A: 255},
				{R: 0, G: 0, B: 64, A: 255},
			},
		},
		{
			name: "DeviceGray three-pixel row with inverted Decode",
			source: "/gray12DecodeChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { gray12DecodeChunkCount 0 eq { /gray12DecodeChunkCount 1 def <000800fff01234> } { () } ifelse } put dup /Decode [1 0] put image",
			width: 3,
			want: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 255},
				{R: 127, G: 127, B: 127, A: 255},
				{R: 0, G: 0, B: 0, A: 255},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }

			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			for x, want := range test.want {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
					t.Errorf("complete row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
			}
			for x := 0; x < test.width; x++ {
				if got := operations[0].Pixels.RGBAAt(x, 1).A; got != 0 {
					t.Errorf("incomplete row pixel (%d,1) alpha = %d; want transparent", x, got)
				}
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourcePrematureEndAlignsTwelveBitCMYKAndDeviceNMultiPixelRows(t *testing.T) {
	tests := []struct {
		name string
		source string
		want []color.RGBA
	}{
		{
			name: "CMYK two-pixel row with component Decode",
			source: "/cmyk12DecodeChunkCount 0 def 8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceCMYK put dup /DataSource { cmyk12DecodeChunkCount 0 eq { /cmyk12DecodeChunkCount 1 def <000fff800000fff00000080012ab> } { () } ifelse } put dup /Decode [0 1 0 1 0 1 0 1] put image",
			want: []color.RGBA{
				{R: 255, G: 0, B: 127, A: 255},
				{R: 0, G: 127, B: 127, A: 255},
			},
		},
		{
			name: "DeviceN two-pixel row with per-colorant Decode",
			source: "/devN12DecodeChunkCount 0 def [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put dup /DataSource { devN12DecodeChunkCount 0 eq { /devN12DecodeChunkCount 1 def <800fff00040012> } { () } ifelse } put dup /Decode [0 1 0 1] put image",
			want: []color.RGBA{
				{G: 255, A: 255},
				{G: 64, A: 255},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }

			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			for x, want := range test.want {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
					t.Errorf("complete row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
			}
			for x := 0; x < 2; x++ {
				if got := operations[0].Pixels.RGBAAt(x, 1).A; got != 0 {
					t.Errorf("incomplete row pixel (%d,1) alpha = %d; want transparent", x, got)
				}
			}
		})
	}
}

func TestImageDictionaryProcedureDataSourceRejectsNonStringChunks(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	callerValue := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	if err := context.OperandStack.Push(callerValue); err != nil {
		t.Fatal(err)
	}
	// Leave a temporary value below the invalid chunk. The continuation must
	// discard it while preserving the caller's pre-existing operand.
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { 99 42 } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("Execute() error = %v; want %v", err, ErrTypeCheck)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d; want only caller operand", got)
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, callerValue) {
		t.Fatalf("caller operand = %#v; want %#v", got, callerValue)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for invalid data source chunk", got)
	}
}


// A failed image data-source procedure must not leak its temporary operands
// into the caller's operand stack.
func TestImageDictionaryProcedureDataSourceErrorRestoresCallerOperands(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	callerValue := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	if err := context.OperandStack.Push(callerValue); err != nil {
		t.Fatal(err)
	}
	// The procedure leaves a temporary value, then fails while executing div.
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { 99 1 0 div } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err == nil {
		t.Fatal("Execute() succeeded; want data-source procedure failure")
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d; want only caller operand", got)
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, callerValue) {
		t.Fatalf("caller operand = %#v; want %#v", got, callerValue)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for failed data source", got)
	}
}


// TestRectFillOperatorArrayFillsAllRectangles verifies the array form paints
// every rectangle while keeping the operation atomic on malformed arrays.
func TestRectFillOperatorArrayFillsAllRectangles(t *testing.T) {
	surface, err := raster.NewSurface(16, 12)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }

	parsed, err := parser.ParseSource([]byte("[1 1 4 4 8 1 4 4] rectfill"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
	for _, point := range []struct{x, y int; want uint8}{
		{2, 2, 255}, {9, 2, 255}, {6, 2, 0}, {13, 8, 0},
	} {
		if got := surface.RGBA().RGBAAt(point.x, point.y).A; got != point.want {
			t.Errorf("alpha at (%d,%d) = %d; want %d", point.x, point.y, got, point.want)
		}
	}

	badParsed, err := parser.ParseSource([]byte("[0 0 2] rectfill"))
	if err != nil { t.Fatal(err) }
	badProgram, err := object.Convert(badParsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(badProgram); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("malformed rectfill array error = %v; want rangecheck", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("malformed rectfill consumed operands: depth = %d; want 1", got)
	}
}


// TestRectStrokeOperatorArraySupportsOptionalMatrix verifies array-form
// rectstroke paints every rectangle, applies the optional top-of-stack matrix, and
// preserves operands on malformed arrays.
func TestRectStrokeOperatorArraySupportsOptionalMatrix(t *testing.T) {
	for _, test := range []struct {
		name string
		source string
		wantErr error
		expectedStackDepth int
		remainingStackDepth int
		check func(*testing.T, *raster.Surface)
	}{
		{
			name: "multiple rectangles",
			source: "[1 1 4 4 8 1 4 4] rectstroke",
			check: func(t *testing.T, surface *raster.Surface) {
				for _, point := range [][2]int{{1, 3}, {3, 1}, {5, 3}, {8, 3}, {10, 1}, {12, 3}} {
					if got := surface.RGBA().RGBAAt(point[0], point[1]).A; got != 255 { t.Errorf("stroke alpha at %v = %d; want 255", point, got) }
				}
				for _, point := range [][2]int{{3, 3}, {10, 3}} {
					if got := surface.RGBA().RGBAAt(point[0], point[1]).A; got != 0 { t.Errorf("interior alpha at %v = %d; want 0", point, got) }
				}
			},
		},
		{
			name: "optional matrix affects stroke but not rectangle geometry",
			source: "[1 1 4 4 8 1 4 4] [1 0 0 1 2 0] rectstroke",
			check: func(t *testing.T, surface *raster.Surface) {
				if got := surface.RGBA().RGBAAt(1, 3).A; got != 255 { t.Errorf("original rectangle stroke alpha = %d; want 255", got) }
				if got := surface.RGBA().RGBAAt(3, 3).A; got != 0 { t.Errorf("optional matrix incorrectly translated rectangle: alpha = %d", got) }
			},
		},
		{
			name: "array with unrelated array below it",
			source: "[] [1 1 4 4 8 1 4 4] rectstroke",
			remainingStackDepth: 1,
			check: func(t *testing.T, surface *raster.Surface) {
				if got := surface.RGBA().RGBAAt(1, 3).A; got != 255 { t.Errorf("stroke alpha = %d; want 255", got) }
			},
		},
		{
			name: "empty array",
			source: "[] rectstroke",
			check: func(t *testing.T, surface *raster.Surface) {
				if got := surface.RGBA().RGBAAt(3, 3).A; got != 0 { t.Errorf("empty-array stroke alpha = %d; want 0", got) }
			},
		},
		{name: "bad length", source: "[0 0 2] rectstroke", wantErr: ErrRangeCheck},
		{name: "bad element", source: "[0 0 (bad) 2] rectstroke", wantErr: ErrTypeCheck},
		{name: "bad array length with matrix", source: "[0 0 2] [1 0 0 1 0 0] rectstroke", wantErr: ErrRangeCheck, expectedStackDepth: 2},
		{name: "bad array element with matrix", source: "[0 0 (bad) 2] [1 0 0 1 0 0] rectstroke", wantErr: ErrTypeCheck, expectedStackDepth: 2},
		{name: "bad matrix element", source: "[0 0 2 2] [1 0 (bad) 1 0 0] rectstroke", wantErr: ErrTypeCheck, expectedStackDepth: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(20, 12)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			originalCTM := state.CTM()
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) { t.Fatalf("Execute error = %v; want %v", err, test.wantErr) }
				wantDepth := test.expectedStackDepth
				if wantDepth == 0 { wantDepth = 1 }
				if got := context.OperandStack.Len(); got != wantDepth { t.Fatalf("failed array rectstroke operand depth = %d; want %d", got, wantDepth) }
				if got := state.CTM(); got != originalCTM { t.Fatalf("failed array rectstroke changed CTM: got %+v, want %+v", got, originalCTM) }
				return
			}
			if err != nil { t.Fatal(err) }
			if got := state.CTM(); got != originalCTM {
				t.Fatalf("successful array rectstroke changed CTM: got %+v, want %+v", got, originalCTM)
			}
			if got := context.OperandStack.Len(); got != test.remainingStackDepth { t.Fatalf("operand stack depth = %d; want %d", got, test.remainingStackDepth) }
			test.check(t, surface)
		})
	}
}


// TestRectStrokeOptionalMatrixDoesNotAffectFollowingStroke verifies the
// temporary matrix accepted by rectstroke does not leak into subsequent drawing.
func TestRectStrokeOptionalMatrixDoesNotAffectFollowingStroke(t *testing.T) {
	surface, err := raster.NewSurface(20, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	originalCTM := state.CTM()
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	// rectstroke must preserve the caller's current path. Its optional matrix
	// affects stroke parameters, not the rectangle's device-space geometry.
	if err := state.MoveTo(2, 9); err != nil { t.Fatal(err) }
	if err := state.LineTo(6, 9); err != nil { t.Fatal(err) }
	beforePath := state.Path()
	source := "[1 1 4 4] [1 0 0 1 2 0] rectstroke [10 1 4 4] rectstroke"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute consecutive rectstroke operations: %v", err)
	}
	if got := state.CTM(); got != originalCTM {
		t.Fatalf("CTM after consecutive rectstroke operations = %+v; want %+v", got, originalCTM)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	if got := state.Path(); !reflect.DeepEqual(got, beforePath) {
		t.Fatalf("rectstroke changed the caller's current path: got %#v, want %#v", got, beforePath)
	}
	for _, point := range [][2]int{{1, 3}, {10, 3}} {
		if got := surface.RGBA().RGBAAt(point[0], point[1]).A; got != 255 {
			t.Errorf("stroke alpha at %v = %d; want 255", point, got)
		}
	}
	if got := surface.RGBA().RGBAAt(3, 3).A; got != 0 {
		t.Errorf("optional matrix incorrectly changed first rectangle geometry: alpha = %d", got)
	}
}

// TestRectStrokeMatrixOverflowIsAtomic verifies a finite optional matrix
// whose concatenated CTM overflows leaves the caller's path, CTM, operations,
// and operands untouched.
func TestRectStrokeMatrixOverflowIsAtomic(t *testing.T) {
	surface, err := raster.NewSurface(12, 12)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(2, 3); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(5, 3); err != nil {
		t.Fatal(err)
	}
	beforePath := state.Path()
	beforeOperations := state.Operations()
	if err := state.SetCTM(graphics.Matrix{A: 1e308, D: 1}); err != nil {
		t.Fatal(err)
	}
	originalCTM := state.CTM()

	context, err := NewExecutionContext(32, 16, 1000)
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
	source := "[0.1 1 0.1 1] [2 0 0 1 0 0] rectstroke"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("rectstroke combined-matrix overflow error = %v; want rangecheck", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("failed rectstroke operand depth = %d; want 2", got)
	}
	if got := state.CTM(); got != originalCTM {
		t.Fatalf("failed rectstroke changed CTM: got %+v, want %+v", got, originalCTM)
	}
	if got := state.Path(); !reflect.DeepEqual(got, beforePath) {
		t.Fatalf("failed rectstroke changed current path: got %#v, want %#v", got, beforePath)
	}
	if got := state.Operations(); !reflect.DeepEqual(got, beforeOperations) {
		t.Fatalf("failed rectstroke appended paint operations: got %d, want %d", len(got), len(beforeOperations))
	}
}

// TestRectFillOperatorArrayFailureIsAtomic verifies malformed array values and
// CTM-induced device-coordinate overflow preserve the operand stack and path.
func TestRectFillOperatorArrayFailureIsAtomic(t *testing.T) {
	for _, test := range []struct {
		name string
		source string
		setup func(*graphics.State) error
		wantErr error
	}{
		{
			name: "nonnumeric element",
			source: "[0 0 (bad) 2] rectfill",
			wantErr: ErrTypeCheck,
		},
		{
			name: "transformed coordinate overflow",
			source: "[0 1 0.5 1 2 1 1 1] rectfill",
			setup: func(state *graphics.State) error {
				return state.SetCTM(graphics.Matrix{A: 1e308, D: 1})
			},
			wantErr: ErrRangeCheck,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(12, 12)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.MoveTo(2, 3); err != nil { t.Fatal(err) }
			if err := state.LineTo(5, 3); err != nil { t.Fatal(err) }
			beforePath := state.Path()
			if test.setup != nil {
				if err := test.setup(state); err != nil { t.Fatal(err) }
			}
			beforeOperations := state.Operations()

			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.wantErr) {
				t.Fatalf("rectfill error = %v; want %v", err, test.wantErr)
			}
			if got := context.OperandStack.Len(); got != 1 {
				t.Fatalf("failed rectfill operand depth = %d; want 1", got)
			}
			if got := state.Path(); !reflect.DeepEqual(got, beforePath) {
				t.Fatalf("failed rectfill changed current path: got %#v, want %#v", got, beforePath)
			}
			if got := state.Operations(); !reflect.DeepEqual(got, beforeOperations) {
				t.Fatalf("failed rectfill appended paint operations: got %d, want %d", len(got), len(beforeOperations))
			}
		})
	}
}


func TestShowPreservesUnsupportedFontMetricsCause(t *testing.T) {
	surface, err := raster.NewSurface(32, 16)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	font, err := graphics.NewFont("UnbundledPostScriptFont", graphics.Matrix{A: 0.01, D: 0.01})
	if err != nil { t.Fatal(err) }
	if err := state.SetFont(font); err != nil { t.Fatal(err) }
	if err := state.MoveTo(1, 8); err != nil { t.Fatal(err) }

	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("(A) show"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }

	err = interpreter.Execute(program)
	if !errors.Is(err, ErrInvalidFont) {
		t.Errorf("show error = %v; want PostScript invalidfont classification", err)
	}
	if !errors.Is(err, graphics.ErrUnsupportedFontMetrics) {
		t.Errorf("show error = %v; want original graphics.ErrUnsupportedFontMetrics cause", err)
	}
	if context.OperandStack.Len() != 1 || len(state.TextOperations()) != 0 {
		t.Errorf("failed show was not atomic: stack=%d text operations=%d", context.OperandStack.Len(), len(state.TextOperations()))
	}
}


func TestZapfDingbatsFindfontScalefontSetfontPreservesAFMMetrics(t *testing.T) {
	surface, err := raster.NewSurface(80, 30)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("/ZapfDingbats findfont 12 scalefont setfont 5 15 moveto (!) show"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("ZapfDingbats show failed: %v", err)
	}
	font, ok := state.CurrentFont()
	if !ok { t.Fatal("ZapfDingbats font was not selected") }
	if name, ok := font.GlyphName('!'); !ok || name != "a1" {
		t.Fatalf("ZapfDingbats Encoding[!] = %q, %v; want a1", name, ok)
	}
	width, err := font.StringWidth([]byte("!"))
	if err != nil { t.Fatalf("ZapfDingbats AFM width: %v", err) }
	if math.Abs(width.X-11.688) > 1e-9 || width.Y != 0 {
		t.Fatalf("ZapfDingbats scaled width = %+v; want (11.688,0)", width)
	}
}


func TestImageDictionaryPreservesInterpolateForStringAndProcedureSources(t *testing.T) {
	tests := []struct {
		name string
		source string
		want bool
		wantErr error
	}{
		{name: "true string source", source: "9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <80> put dup /Interpolate true put image", want: true},
		{name: "true procedure source", source: "9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource { <80> } put dup /Interpolate true put image", want: true},
		{name: "false source", source: "9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <80> put dup /Interpolate false put image", want: false},
		{name: "omitted defaults to false", source: "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <80> put image", want: false},
		{name: "reject non-boolean", source: "9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceGray put dup /DataSource <80> put dup /Interpolate 1 put image", wantErr: ErrTypeCheck},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) { t.Fatalf("Execute error = %v; want %v", err, test.wantErr) }
				if len(state.ImageOperations()) != 0 { t.Fatal("invalid Interpolate value recorded an image") }
				return
			}
			if err != nil { t.Fatalf("Execute: %v", err) }
			operations := state.ImageOperations()
			if len(operations) != 1 || operations[0].Interpolate != test.want {
				t.Fatalf("image operations = %#v; want one operation with Interpolate=%t", operations, test.want)
			}
		})
	}
}

func TestSetHSBColorOperatorFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
	}{
		{name: "red", source: "0 1 1 sethsbcolor", want: color.RGBA{R: 255, A: 255}},
		{name: "green", source: "0.3333333333333333 1 1 sethsbcolor", want: color.RGBA{G: 255, A: 255}},
		{name: "blue", source: "0.6666666666666666 1 1 sethsbcolor", want: color.RGBA{B: 255, A: 255}},
		{name: "gray", source: "0.8 0 0.5 sethsbcolor", want: color.RGBA{R: 128, G: 128, B: 128, A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source + " 0 0 moveto 1 0 lineto stroke"))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("rendered color = %+v, want %+v", got, test.want)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d, want 0", got)
			}
		})
	}
}

func TestSetHSBColorRangeCheckPrecedesGraphicsStateLookup(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 0.0},
		{Kind: object.RealKind, Value: 1.5},
	} {
		if err := context.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("sethsbcolor", context); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("sethsbcolor error = %v, want ErrRangeCheck", err)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack depth = %d, want unchanged 3", context.OperandStack.Len())
	}
}


func TestCurrentHSBColorOperatorFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want [3]float64
	}{
		{name:"red",source:"1 0 0 setrgbcolor currenthsbcolor",want:[3]float64{0,1,1}},
		{name:"green",source:"0 1 0 setrgbcolor currenthsbcolor",want:[3]float64{1.0/3,1,1}},
		{name:"blue",source:"0 0 1 setrgbcolor currenthsbcolor",want:[3]float64{2.0/3,1,1}},
		{name:"gray",source:"0.5 setgray currenthsbcolor",want:[3]float64{0,0,128.0/255}},
	}
	for _, test := range tests {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(1,1); if err!=nil {t.Fatal(err)}
			state,err:=graphics.NewState(surface); if err!=nil {t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100); if err!=nil {t.Fatal(err)}
			if err:=context.AttachGraphicsState(state); err!=nil {t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32); if err!=nil {t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source)); if err!=nil {t.Fatal(err)}
			program,err:=object.Convert(parsed); if err!=nil {t.Fatal(err)}
			if err:=interpreter.Execute(program); err!=nil {t.Fatal(err)}
			if got:=context.OperandStack.Len(); got!=3 {t.Fatalf("operand stack depth = %d, want 3",got)}
			for i,want:=range test.want {
				value,_:=context.OperandStack.Peek(2-i)
				got,ok:=numeric(value)
				if !ok || math.Abs(got-want)>1e-9 {t.Fatalf("component %d = %v, want %g",i,value,want)}
			}
		})
	}
}


func TestCurrentRGBColorAndGrayOperatorsFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want []float64
	}{
		{name:"rgb",source:"0.25 0.5 0.75 setrgbcolor currentrgbcolor",want:[]float64{64.0/255,128.0/255,191.0/255}},
		{name:"gray from red",source:"1 0 0 setrgbcolor currentgray",want:[]float64{0.3}},
		{name:"gray from green",source:"0 1 0 setrgbcolor currentgray",want:[]float64{0.59}},
		{name:"gray from blue",source:"0 0 1 setrgbcolor currentgray",want:[]float64{0.11}},
		{name:"gray",source:"0.5 setgray currentgray",want:[]float64{128.0/255}},
	}
	for _, test := range tests {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(1,1); if err!=nil {t.Fatal(err)}
			state,err:=graphics.NewState(surface); if err!=nil {t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100); if err!=nil {t.Fatal(err)}
			if err:=context.AttachGraphicsState(state); err!=nil {t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32); if err!=nil {t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source)); if err!=nil {t.Fatal(err)}
			program,err:=object.Convert(parsed); if err!=nil {t.Fatal(err)}
			if err:=interpreter.Execute(program); err!=nil {t.Fatal(err)}
			if got:=context.OperandStack.Len(); got!=len(test.want) {t.Fatalf("operand stack depth = %d, want %d",got,len(test.want))}
			for i,want:=range test.want {
				value,_:=context.OperandStack.Peek(len(test.want)-1-i)
				got,ok:=numeric(value)
				if !ok || math.Abs(got-want)>1e-9 {t.Fatalf("component %d = %v, want %g",i,value,want)}
			}
		})
	}
}

func TestCurrentCMYKColorOperatorFromSource(t *testing.T) {
	tests:=[]struct{name,source string;want [4]float64}{
		{name:"red",source:"1 0 0 setrgbcolor currentcmykcolor",want:[4]float64{0,1,1,0}},
		{name:"green",source:"0 1 0 setrgbcolor currentcmykcolor",want:[4]float64{1,0,1,0}},
		{name:"blue",source:"0 0 1 setrgbcolor currentcmykcolor",want:[4]float64{1,1,0,0}},
		{name:"black",source:"0 setgray currentcmykcolor",want:[4]float64{0,0,0,1}},
		{name:"setcmykcolor quantized round trip",source:"0.1 0.2 0.3 0.1 setcmykcolor currentcmykcolor",want:[4]float64{0, 0.1111111111111111, 0.2222222222222222, 48.0/255}},
	}
	for _,test:=range tests {
		t.Run(test.name,func(t *testing.T) {
			surface,err:=raster.NewSurface(1,1); if err!=nil {t.Fatal(err)}
			state,err:=graphics.NewState(surface); if err!=nil {t.Fatal(err)}
			context,err:=NewExecutionContext(16,8,100); if err!=nil {t.Fatal(err)}
			if err:=context.AttachGraphicsState(state); err!=nil {t.Fatal(err)}
			interpreter,err:=NewInterpreter(context,NewStandardOperatorRegistry(),32); if err!=nil {t.Fatal(err)}
			parsed,err:=parser.ParseSource([]byte(test.source)); if err!=nil {t.Fatal(err)}
			program,err:=object.Convert(parsed); if err!=nil {t.Fatal(err)}
			if err:=interpreter.Execute(program); err!=nil {t.Fatal(err)}
			if got:=context.OperandStack.Len(); got!=4 {t.Fatalf("operand stack depth = %d, want 4",got)}
			for i,want:=range test.want {
				value,_:=context.OperandStack.Peek(3-i)
				got,ok:=numeric(value)
				if !ok || math.Abs(got-want)>1e-9 {t.Fatalf("component %d = %v, want %g",i,value,want)}
			}
		})
	}
}


func TestMakeFontComposesAffineFontMatrixAndPreservesFontDictionary(t *testing.T) {
	surface, err := raster.NewSurface(32, 24)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }

	source := "/Helvetica findfont dup /UniqueTag 73 put [2 0.5 -0.25 3 4 6] makefont dup /UniqueTag get exch setfont"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute makefont: %v", err) }
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("makefont program left %d operands; want preserved custom entry", got)
	}
	custom, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	if custom.Kind != object.IntegerKind || custom.Value != int64(73) {
		t.Fatalf("custom font dictionary entry = %#v; want 73", custom)
	}
	font, ok := state.CurrentFont()
	if !ok { t.Fatal("makefont result was not selected") }
	want := graphics.Matrix{A: 0.002, B: 0.0005, C: -0.00025, D: 0.003, TX: 4, TY: 6}
	got := font.Matrix
	for name, pair := range map[string][2]float64{
		"A": {got.A, want.A}, "B": {got.B, want.B}, "C": {got.C, want.C},
		"D": {got.D, want.D}, "TX": {got.TX, want.TX}, "TY": {got.TY, want.TY},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-15 {
			t.Errorf("FontMatrix.%s = %.12g; want %.12g", name, pair[0], pair[1])
		}
	}
}

func TestMakeFontPreservesCustomEncoding(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	source := "/Helvetica findfont dup /Encoding get 65 /B put [1 0 0 1 0 0] makefont setfont"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute makefont with custom Encoding: %v", err) }
	font, ok := state.CurrentFont()
	if !ok { t.Fatal("makefont result was not selected") }
	if glyph, ok := font.GlyphName('A'); !ok || glyph != "B" {
		t.Fatalf("makefont Encoding[65] = %q, %v; want B", glyph, ok)
	}
}

func TestMakeFontRejectsInvalidMatrixWithoutConsumingOperands(t *testing.T) {
	for _, test := range []struct {
		name string
		source string
		want error
	}{
		{name: "wrong length", source: "/Helvetica findfont [1 0] makefont", want: ErrRangeCheck},
		{name: "nonnumeric component", source: "/Helvetica findfont [1 0 0 1 0 (bad)] makefont", want: ErrTypeCheck},
		{name: "singular matrix", source: "/Helvetica findfont [1 0 0 0 0 0] makefont", want: ErrRangeCheck},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if !errors.Is(err, test.want) {
				t.Fatalf("makefont error = %v; want %v", err, test.want)
			}
			if got := context.OperandStack.Len(); got != 2 {
				t.Fatalf("failed makefont consumed operands: depth = %d; want 2", got)
			}
		})
	}
}

func TestMakeFontResultRemainsExtensible(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	source := "/Helvetica findfont [1 0 0 1 0 0] makefont dup /CustomAfterMake 91 put /CustomAfterMake get"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute makefont extension: %v", err) }
	value, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	if value.Kind != object.IntegerKind || value.Value != int64(91) {
		t.Fatalf("custom makefont result entry = %#v; want 91", value)
	}
	if !NewStandardOperatorRegistry().Has("makefont") {
		t.Fatal("standard registry does not contain makefont")
	}
}


func TestMakeFontDoesNotMutateOriginalFontDictionary(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil { t.Fatal(err) }
	// Keep the original dictionary on the stack while makefont returns its
	// transformed copy, then read both FontMatrix values independently.
	source := "/Helvetica findfont dup [2 0.5 -0.25 3 4 6] makefont /FontMatrix get 0 get exch /FontMatrix get 0 get"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute makefont immutability program: %v", err) }
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("makefont immutability program left %d operands; want transformed and original matrix values", got)
	}
	original, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	transformed, err := context.OperandStack.Peek(1)
	if err != nil { t.Fatal(err) }
	for name, value := range map[string]struct{ got, want float64 }{
		"original": {original.Value.(float64), 0.001},
		"transformed": {transformed.Value.(float64), 0.002},
	} {
		if value.got != value.want {
			t.Errorf("%s FontMatrix.A = %g; want %g", name, value.got, value.want)
		}
	}
}


func TestMakeFontSelectedBySetFontRendersShowWithTransformedMatrix(t *testing.T) {
	surface, err := raster.NewSurface(96, 48)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 32, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }

	// Exercise the full findfont → makefont → setfont → moveto → show path.
	source := "/Helvetica findfont [2 0.5 -0.25 3 4 6] makefont setfont 8 24 moveto (Hi) show"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute transformed-font show program: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("transformed-font show left %d operands; want 0", got)
	}
	font, selected := state.CurrentFont()
	if !selected || font.Name != "Helvetica" {
		t.Fatalf("selected font = %+v, %v; want transformed Helvetica", font, selected)
	}
	want := graphics.Matrix{A: 0.002, B: 0.0005, C: -0.00025, D: 0.003}
	for name, pair := range map[string][2]float64{
		"A": {font.Matrix.A, want.A}, "B": {font.Matrix.B, want.B},
		"C": {font.Matrix.C, want.C}, "D": {font.Matrix.D, want.D},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-15 {
			t.Errorf("selected FontMatrix.%s = %.12g; want %.12g", name, pair[0], pair[1])
		}
	}
	operations := state.TextOperations()
	if len(operations) != 1 {
		t.Fatalf("text operations = %d; want exactly one show operation", len(operations))
	}
	operation := operations[0]
	if operation.FontName != "Helvetica" || operation.Text != "Hi" {
		t.Fatalf("show operation = %+v; want Helvetica text Hi", operation)
	}
	for name, pair := range map[string][2]float64{
		"A": {operation.Matrix.A, want.A}, "B": {operation.Matrix.B, want.B},
		"C": {operation.Matrix.C, want.C}, "D": {operation.Matrix.D, want.D},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-15 {
			t.Errorf("recorded show matrix.%s = %.12g; want %.12g", name, pair[0], pair[1])
		}
	}
}


func TestMakeFontShowComposesCurrentTransformationMatrix(t *testing.T) {
	surface, err := raster.NewSurface(128, 64)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 32, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }

	// The CTM is concatenated after makefont. show must record CTM × FontMatrix,
	// not just the font's local transform or the page transform alone.
	source := "/Helvetica findfont [2 0.5 -0.25 3 4 6] makefont setfont [1.5 0.25 -0.5 2 7 9] concat 8 24 moveto (Hi) show"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute transformed-font CTM/show program: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("transformed-font CTM/show left %d operands; want 0", got)
	}
	operations := state.TextOperations()
	if len(operations) != 1 {
		t.Fatalf("text operations = %d; want exactly one show operation", len(operations))
	}
	operation := operations[0]
	if operation.FontName != "Helvetica" || operation.Text != "Hi" {
		t.Fatalf("show operation = %+v; want Helvetica text Hi", operation)
	}
	want := graphics.Matrix{A: 0.00275, B: 0.0015, C: -0.001875, D: 0.0059375}
	for name, pair := range map[string][2]float64{
		"A": {operation.Matrix.A, want.A}, "B": {operation.Matrix.B, want.B},
		"C": {operation.Matrix.C, want.C}, "D": {operation.Matrix.D, want.D},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-15 {
			t.Errorf("recorded CTM × FontMatrix.%s = %.12g; want %.12g", name, pair[0], pair[1])
		}
	}
	if operation.Matrix.TX != 0 || operation.Matrix.TY != 0 {
		t.Errorf("recorded text glyph matrix translation = (%g,%g); want zero because text origin is tracked separately", operation.Matrix.TX, operation.Matrix.TY)
	}
}


func TestCurrentColorSpaceOperatorFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want string
		wantSpace graphics.DeviceColorSpace
	}{
		{name: "default", source: "currentcolorspace", want: "DeviceGray", wantSpace: graphics.DeviceGrayColorSpace},
		{name: "explicit RGB", source: "[/DeviceRGB] setcolorspace currentcolorspace", want: "DeviceRGB", wantSpace: graphics.DeviceRGBColorSpace},
		{name: "setrgbcolor shorthand", source: "1 0 0 setrgbcolor currentcolorspace", want: "DeviceRGB", wantSpace: graphics.DeviceRGBColorSpace},
		{name: "setgray shorthand", source: "0.5 setgray currentcolorspace", want: "DeviceGray", wantSpace: graphics.DeviceGrayColorSpace},
		{name: "setcmykcolor shorthand", source: "0 0 0 1 setcmykcolor currentcolorspace", want: "DeviceCMYK", wantSpace: graphics.DeviceCMYKColorSpace},
		{name: "gsave grestore", source: "[/DeviceRGB] setcolorspace gsave [/DeviceCMYK] setcolorspace grestore currentcolorspace", want: "DeviceRGB", wantSpace: graphics.DeviceRGBColorSpace},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 128)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
			if got := context.OperandStack.Len(); got != 1 {
				t.Fatalf("operand stack depth = %d, want one returned color-space array", got)
			}
			value, err := context.OperandStack.Peek(0)
			if err != nil { t.Fatal(err) }
			if value.Kind != object.ArrayKind { t.Fatalf("result kind = %s, want array", value.Kind) }
			array, ok := value.Value.(*object.Array)
			if !ok || array == nil { t.Fatalf("result array payload = %#v", value.Value) }
			entries, err := array.Values()
			if err != nil { t.Fatal(err) }
			if len(entries) != 1 || entries[0].Kind != object.LiteralNameKind || entries[0].Value != test.want {
				t.Fatalf("currentcolorspace result = %#v; want [/ %s]", entries, test.want)
			}
			if got := state.CurrentDeviceColorSpace(); got != test.wantSpace {
				t.Fatalf("currentcolorspace changed graphics-state selection: got %v, want %v", got, test.wantSpace)
			}
		})
	}
}



func TestSeparationNoneColorantSuppressesPaintingAndRestores(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	source := "0 1 0 setrgbcolor gsave [/Separation /None /DeviceGray { 1 exch sub }] setcolorspace currentcolorspace setcolorspace 0.25 setcolor 0 0 2 2 rectfill grestore 0 0 2 2 rectfill"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute None colorant program: %v", err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 255, B: 0, A: 255}) {
		t.Fatalf("pixel after grestore = %+v; want restored green paint", got)
	}
	if got := surface.RGBA().RGBAAt(1, 1); got != (color.RGBA{R: 0, G: 255, B: 0, A: 255}) {
		t.Fatalf("pixel after None fill and restored fill = %+v; want green", got)
	}
	if len(state.Operations()) != 1 { t.Fatalf("paint operation count = %d; want only post-grestore paint", len(state.Operations())) }
}

func TestSeparationNoneColorantDoesNotInvokeTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	called := false
	if err := state.SetSeparationColorSpace("None", graphics.DeviceNAlternateGray, func(float64) ([]float64, error) {
		called = true
		return []float64{0}, nil
	}); err != nil { t.Fatal(err) }
	if err := state.SetColor([]float64{0.5}); err != nil { t.Fatal(err) }
	if called { t.Fatal("None colorant invoked TintTransform") }
	if err := state.RectFill(0, 0, 1, 1); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) { t.Fatalf("None colorant pixel = %+v; want no output", got) }
}


func TestDeviceNColorSpaceSetColorAndCurrentColorSpaceFromSource(t *testing.T) {
	tests := []struct {
		name, source string
		want color.RGBA
		colorants []string
	}{
		{name:"two-channel RGB transform", source:"[/DeviceN [/Cyan /Magenta] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace currentcolorspace setcolorspace 0.25 0.75 setcolor 0 0 1 1 rectfill", want:color.RGBA{R:0,G:191,B:0,A:255}, colorants:[]string{"Cyan","Magenta"}},
		{name:"four-channel CMYK transform", source:"[/DeviceN [/Cyan /Magenta /Yellow /Black] /DeviceCMYK { 0 pop }] setcolorspace currentcolorspace setcolorspace 0.1 0.2 0.3 0.4 setcolor 0 0 1 1 rectfill", want:color.RGBA{R:138,G:122,B:107,A:255}, colorants:[]string{"Cyan","Magenta","Yellow","Black"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1,1); if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(32,16,1000); if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx,NewStandardOperatorRegistry(),128); if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(tc.source)); if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute DeviceN: %v",err) }
			if got := surface.RGBA().RGBAAt(0,0); got != tc.want { t.Fatalf("DeviceN pixel = %+v; want %+v",got,tc.want) }
			descriptor, ok := state.CurrentDeviceNColorSpace(); if !ok { t.Fatal("DeviceN descriptor lost") }
			if !reflect.DeepEqual(descriptor.Colorants,tc.colorants) { t.Fatalf("colorants = %v; want %v",descriptor.Colorants,tc.colorants) }
			if !descriptor.TintProgramAvailable { t.Fatal("DeviceN TintTransform program not retained") }
			if ctx.OperandStack.Len()!=0 { t.Fatalf("operand stack depth=%d; want 0",ctx.OperandStack.Len()) }
		})
	}
}


func TestDeviceNSetColorSpaceInitializesFullTintColor(t *testing.T) {
	surface, err := raster.NewSurface(1,1); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32,16,1000); if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx,NewStandardOperatorRegistry(),128); if err != nil { t.Fatal(err) }
	source := "[/DeviceN [/Cyan /Magenta] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace 0 0 1 1 rectfill"
	parsed, err := parser.ParseSource([]byte(source)); if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute default DeviceN color: %v",err) }
	if got := surface.RGBA().RGBAAt(0,0); got != (color.RGBA{G:255,A:255}) { t.Fatalf("default DeviceN paint=%+v; want full tint transform output",got) }
}

func TestDeviceNSetColorRequiresEveryTintOperand(t *testing.T) {
	surface, err := raster.NewSurface(1,1); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32,16,1000); if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx,NewStandardOperatorRegistry(),128); if err != nil { t.Fatal(err) }
	source := "[/DeviceN [/Cyan /Magenta] /DeviceRGB { 0 0 0 }] setcolorspace 0.5 setcolor"
	parsed, err := parser.ParseSource([]byte(source)); if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackUnderflow) { t.Fatalf("setcolor error = %v; want stackunderflow",err) }
	if ctx.OperandStack.Len()!=1 { t.Fatalf("failed setcolor consumed operands; stack depth=%d",ctx.OperandStack.Len()) }
}

func TestDeviceNColorSpaceGSaveGRestoreAndInvalidColorants(t *testing.T) {
	surface, err := raster.NewSurface(1,1); if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface); if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(32,16,1000); if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx,NewStandardOperatorRegistry(),128); if err != nil { t.Fatal(err) }
	source := "[/DeviceN [/Orange /Blue] /DeviceRGB { 0 1 0 }] setcolorspace gsave [/DeviceRGB] setcolorspace grestore currentcolorspace pop 0.2 0.3 setcolor 0 0 1 1 rectfill"
	parsed, err := parser.ParseSource([]byte(source)); if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute state restore: %v",err) }
	if got := surface.RGBA().RGBAAt(0,0); got != (color.RGBA{G:255,A:255}) { t.Fatalf("restored DeviceN pixel=%+v",got) }
	if _, ok := state.CurrentDeviceNColorSpace(); !ok { t.Fatal("grestore did not restore DeviceN descriptor") }
	for _, source := range []string{
		"[/DeviceN [/None] /DeviceGray { 1 }] setcolorspace",
		"[/DeviceN [/All] /DeviceGray { 1 }] setcolorspace",
		"[/DeviceN [/Cyan /Cyan] /DeviceGray { 1 }] setcolorspace",
		"[/DeviceN [] /DeviceGray { 1 }] setcolorspace",
		"[/DeviceN [/Cyan] /DeviceGray { roll }] setcolorspace",
		"[/DeviceN [/Cyan] /DeviceRGB { 0 }] setcolorspace",
	} {
		invalidSurface, err := raster.NewSurface(1,1); if err != nil { t.Fatal(err) }
		invalidState, err := graphics.NewState(invalidSurface); if err != nil { t.Fatal(err) }
		invalidContext, err := NewExecutionContext(32,16,1000); if err != nil { t.Fatal(err) }
		if err := invalidContext.AttachGraphicsState(invalidState); err != nil { t.Fatal(err) }
		invalidInterpreter, err := NewInterpreter(invalidContext,NewStandardOperatorRegistry(),128); if err != nil { t.Fatal(err) }
		parsed, err := parser.ParseSource([]byte(source)); if err != nil { t.Fatal(err) }
		program, err := object.Convert(parsed); if err != nil { t.Fatal(err) }
		if err := invalidInterpreter.Execute(program); err == nil { t.Fatalf("expected invalid DeviceN color space for %q",source) }
		if invalidContext.OperandStack.Len()!=1 { t.Fatalf("invalid setcolorspace consumed operand for %q",source) }
	}
}

func TestCurrentColorSpacePreservesSeparationDescriptorFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		wantColorant string
		wantPixel color.RGBA
	}{
		{name: "round trip gray tint transform", source: "[/Separation /SpotGray /DeviceGray { 1 exch sub }] setcolorspace currentcolorspace setcolorspace 0.25 setcolor 0 0 1 1 rectfill", wantColorant: "SpotGray", wantPixel: color.RGBA{R: 191, G: 191, B: 191, A: 255}},
		{name: "round trip RGB arithmetic transform", source: "[/Separation /SpotRGB /DeviceRGB { dup 0.5 mul exch 0 exch }] setcolorspace currentcolorspace setcolorspace 0.5 setcolor 0 0 1 1 rectfill", wantColorant: "SpotRGB", wantPixel: color.RGBA{R: 64, B: 128, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute: %v", err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != tc.wantPixel {
				t.Fatalf("round-tripped Separation pixel = %+v; want %+v", got, tc.wantPixel)
			}
			descriptor, ok := state.CurrentSeparationColorSpace()
			if !ok { t.Fatal("Separation descriptor was lost after currentcolorspace round trip") }
			if descriptor.Colorant != tc.wantColorant { t.Fatalf("colorant = %q; want %q", descriptor.Colorant, tc.wantColorant) }
			if len(descriptor.TintProgram) == 0 { t.Fatal("round-tripped TintTransform program was not retained") }
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}

func TestCurrentColorSpaceRejectsOpaqueProgrammaticSeparationTransform(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetSeparationColorSpace("OpaqueSpot", graphics.DeviceNAlternateGray, func(tint float64) ([]float64, error) {
		return []float64{1 - tint}, nil
	}); err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 128)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("currentcolorspace"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
		t.Fatalf("currentcolorspace error = %v; want %v for an opaque callback", err, ErrRangeCheck)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0 after rejected query", context.OperandStack.Len())
	}
}

func TestCurrentColorSpaceRestoresSeparationDescriptor(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(32, 16, 1000)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("gsave [/Separation /Spot /DeviceGray { 1 exch sub }] setcolorspace grestore currentcolorspace"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatal(err) }
	value, err := context.OperandStack.Peek(0)
	if err != nil { t.Fatal(err) }
	array, ok := value.Value.(*object.Array)
	if !ok || array == nil { t.Fatalf("currentcolorspace result = %#v; want array", value.Value) }
	entries, err := array.Values()
	if err != nil { t.Fatal(err) }
	if len(entries) != 1 || entries[0].Value != "DeviceGray" {
		t.Fatalf("restored currentcolorspace = %#v; want [/DeviceGray]", entries)
	}
	if _, ok := state.CurrentSeparationColorSpace(); ok {
		t.Fatal("grestore did not restore the prior device color space")
	}
}

func TestSetColorUsesSelectedSeparationTintFromSource(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	calls := 0
	transform := func(tint float64) ([]float64, error) {
		calls++
		return []float64{tint, 0, 1 - tint}, nil
	}
	if err := state.SetSeparationColorSpace("SpotOrange", graphics.DeviceNAlternateRGB, transform); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 128)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("0.25 setcolor 0 0 2 2 rectfill"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute Separation setcolor: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	if calls != 1 {
		t.Fatalf("tint transform calls = %d; want 1", calls)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R:64, B:191, A:255}); got != want {
		t.Fatalf("Separation setcolor output = %+v; want %+v", got, want)
	}
}

func TestSetColorSeparationTintValidationPreservesOperands(t *testing.T) {
	tests := []struct {
		name string
		source string
		want error
	}{
		{name: "underflow", source: "setcolor", want: ErrStackUnderflow},
		{name: "rangecheck", source: "1.5 setcolor", want: ErrRangeCheck},
		{name: "typecheck", source: "(bad) setcolor", want: ErrTypeCheck},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			transform := func(tint float64) ([]float64, error) { return []float64{tint}, nil }
			if err := state.SetSeparationColorSpace("SpotGray", graphics.DeviceNAlternateGray, transform); err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(16, 8, 128)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if !errors.Is(err, test.want) {
				t.Fatalf("execute error = %v; want %v", err, test.want)
			}
			if context.OperandStack.Len() == 0 && test.name != "underflow" {
				t.Fatal("failed setcolor unexpectedly consumed its tint operand")
			}
		})
	}
}


func TestSeparationColorSpaceArrayAndTintProcedureFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
	}{
		{name: "gray complement", source: "[/Separation /SpotGray /DeviceGray { 1 exch sub }] setcolorspace 0.25 setcolor 0 0 1 1 rectfill", want: color.RGBA{R:191,G:191,B:191,A:255}},
		{name: "rgb arithmetic", source: "[/Separation /SpotRGB /DeviceRGB { dup 0.5 mul exch 0 exch }] setcolorspace 0.5 setcolor 0 0 1 1 rectfill", want: color.RGBA{R:64,B:128,A:255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 16, 1000)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute: %v", err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want { t.Fatalf("pixel = %+v; want %+v", got, test.want) }
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}

func TestSeparationTintProcedureRejectsUnsafeOperator(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("[/Separation /Spot /DeviceGray { currentfile }] setcolorspace 0.5 setcolor"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("unsafe TintTransform error = %v; want %v", err, ErrUndefinedName)
	}
}


func TestDeviceNNoneColorantsFromSource(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
	}{
		{
			name: "repeated None positions remain in TintTransform input",
			source: "[/DeviceN [/None /None /Cyan] /DeviceRGB { pop pop pop 0.2 0.4 0.6 }] setcolorspace 0.2 0.4 0.6 setcolor 0 0 moveto 1 0 lineto 1 1 lineto 0 1 lineto closepath fill",
			want: color.RGBA{R: 51, G: 102, B: 153, A: 255},
		},
		{
			name: "all None colorants produce no paint",
			source: "[/DeviceN [/None /None] /DeviceRGB { pop pop 1 0 0 }] setcolorspace 0.2 0.8 setcolor 0 0 moveto 1 0 lineto 1 1 lineto 0 1 lineto closepath fill",
			want: color.RGBA{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 512)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute DeviceN source: %v", err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("DeviceN /None pixel = %+v; want %+v", got, test.want)
			}
			if context.OperandStack.Len() != 0 { t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len()) }
		})
	}
}


func TestDeviceNNoneColorantsInImageDictionary(t *testing.T) {
	tests := []struct {
		name string
		source string
		want color.RGBA
		wantOperations int
	}{
		{
			name: "mixed None positions convert DeviceN image samples",
			source: "[/DeviceN [/None /None /Cyan] /DeviceRGB { pop pop pop 0.2 0.4 0.6 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /DataSource <204060> put image",
			want: color.RGBA{R: 51, G: 102, B: 153, A: 255},
			wantOperations: 1,
		},
		{
			name: "all None suppresses DeviceN image output",
			source: "[/DeviceN [/None /None] /DeviceRGB { pop pop 1 0 0 }] setcolorspace 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace /DeviceN put dup /DataSource <2040> put image",
			want: color.RGBA{},
			wantOperations: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(64, 16, 1024)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute DeviceN image: %v", err) }
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("DeviceN image pixel = %+v; want %+v", got, test.want)
			}
			if got := len(state.ImageOperations()); got != test.wantOperations {
				t.Fatalf("DeviceN image operation count = %d; want %d", got, test.wantOperations)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
			}
		})
	}
}


// TestDeviceNProcedureDataSourcePrematureEndAlignsPackedRows verifies that
// short procedure-backed DeviceN images preserve complete rows at packed
// 1/2/4/8-bit depths and never paint an incomplete final row.
func TestDeviceNProcedureDataSourcePrematureEndAlignsPackedRows(t *testing.T) {
	tests := []struct {
		name       string
		bits       int
		firstRow   string
		partialRow string
		want       []color.RGBA
	}{
		{
			name:     "one-bit packed components",
			bits:     1,
			firstRow: "50",
			want: []color.RGBA{
				{G: 255, A: 255},
				{G: 255, A: 255},
			},
		},
		{
			name:     "two-bit packed components",
			bits:     2,
			firstRow: "32",
			want: []color.RGBA{
				{G: 255, A: 255},
				{G: 170, A: 255},
			},
		},
		{
			name:       "four-bit packed components with partial final row",
			bits:       4,
			firstRow:   "0f08",
			partialRow: "0f",
			want: []color.RGBA{
				{G: 255, A: 255},
				{G: 136, A: 255},
			},
		},
		{
			name:       "eight-bit components with partial final row",
			bits:       8,
			firstRow:   "00ff0080",
			partialRow: "00",
			want: []color.RGBA{
				{G: 255, A: 255},
				{G: 128, A: 255},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "/n 0 def [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
				"8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put " +
				fmt.Sprintf("dup /BitsPerComponent %d put ", test.bits) +
				"dup /ImageMatrix [1 0 0 1 0 0] put dup /Decode [0 1 0 1] put " +
				"dup /DataSource { n 0 eq { /n 1 def <" + test.firstRow + "> } " +
				"{ n 1 eq { /n 2 def <" + test.partialRow + "> } { <> } ifelse } ifelse } put image"

			surface, err := raster.NewSurface(2, 2)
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
			parsed, err := parser.ParseSource([]byte(source))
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
				t.Fatalf("execute packed DeviceN image: %v", err)
			}

			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			for x, want := range test.want {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
					t.Errorf("complete row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
			}
			for x := 0; x < 2; x++ {
				if got := operations[0].Pixels.RGBAAt(x, 1).A; got != 0 {
					t.Errorf("incomplete row pixel (%d,1) alpha = %d; want transparent", x, got)
				}
			}
			if got := ctx.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
		})
	}
}


// TestImageProcedureDataSourcePrematureEndAlignsPackedDeviceRows exercises
// byte-aligned scanline termination for grayscale, RGB, and CMYK images.
func TestImageProcedureDataSourcePrematureEndAlignsPackedDeviceRows(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		width, bits int
		firstRow, partialRow string
		want []color.RGBA
	}{
		{name: "DeviceGray 1-bit nine-pixel row", colorSpace: "/DeviceGray", width: 9, bits: 1, firstRow: "aa80", partialRow: "ff", want: []color.RGBA{{R:255,G:255,B:255,A:255}, {A:255}, {R:255,G:255,B:255,A:255}, {A:255}, {R:255,G:255,B:255,A:255}, {A:255}, {R:255,G:255,B:255,A:255}, {A:255}, {R:255,G:255,B:255,A:255}}},
		{name: "DeviceGray 2-bit five-pixel row", colorSpace: "/DeviceGray", width: 5, bits: 2, firstRow: "c9c0", partialRow: "ff", want: []color.RGBA{{R:255,G:255,B:255,A:255}, {R:0,G:0,B:0,A:255}, {R:170,G:170,B:170,A:255}, {R:85,G:85,B:85,A:255}, {R:255,G:255,B:255,A:255}}},
		{name: "DeviceGray 4-bit three-pixel row", colorSpace: "/DeviceGray", width: 3, bits: 4, firstRow: "f080", partialRow: "ff", want: []color.RGBA{{R:255,G:255,B:255,A:255}, {R:0,G:0,B:0,A:255}, {R:136,G:136,B:136,A:255}}},
		{name: "DeviceGray 8-bit three-pixel row", colorSpace: "/DeviceGray", width: 3, bits: 8, firstRow: "ff0080", partialRow: "ffff", want: []color.RGBA{{R:255,G:255,B:255,A:255}, {R:0,G:0,B:0,A:255}, {R:128,G:128,B:128,A:255}}},
		{name: "DeviceRGB 1-bit three-pixel row", colorSpace: "/DeviceRGB", width: 3, bits: 1, firstRow: "8880", partialRow: "ff", want: []color.RGBA{{R:255,A:255}, {G:255,A:255}, {B:255,A:255}}},
		{name: "DeviceRGB 2-bit two-pixel row", colorSpace: "/DeviceRGB", width: 2, bits: 2, firstRow: "c0c0", partialRow: "ff", want: []color.RGBA{{R:255,A:255}, {G:255,A:255}}},
		{name: "DeviceRGB 4-bit one-pixel row", colorSpace: "/DeviceRGB", width: 1, bits: 4, firstRow: "f0f0", partialRow: "ff", want: []color.RGBA{{R:255,B:255,A:255}}},
		{name: "DeviceRGB 8-bit one-pixel row", colorSpace: "/DeviceRGB", width: 1, bits: 8, firstRow: "ff0080", partialRow: "ffff", want: []color.RGBA{{R:255,B:128,A:255}}},
		{name: "DeviceCMYK 8-bit one-pixel row", colorSpace: "/DeviceCMYK", width: 1, bits: 8, firstRow: "00ff0000", partialRow: "ffff", want: []color.RGBA{{R:255,B:255,A:255}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, 2)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := fmt.Sprintf(
				"/n 0 def 8 dict dup /ImageType 1 put dup /Width %d put dup /Height 2 put "+
					"dup /BitsPerComponent %d put dup /ImageMatrix [%d 0 0 2 0 0] put "+
					"dup /ColorSpace %s put dup /DataSource { "+
					"n 0 eq { /n 1 def <%s> } "+
					"{ n 1 eq { /n 2 def <%s> } { <> } ifelse } ifelse "+
					"} put image",
				test.width, test.bits, test.width, test.colorSpace, test.firstRow, test.partialRow,
			)
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("execute %s image: %v", test.colorSpace, err) }
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			pixels := operations[0].Pixels
			for x, want := range test.want {
				if got := pixels.RGBAAt(x, 0); got != want { t.Errorf("complete row pixel (%d,0) = %+v; want %+v", x, got, want) }
			}
			for x := 0; x < test.width; x++ {
				if got := pixels.RGBAAt(x, 1).A; got != 0 { t.Errorf("partial row pixel (%d,1) alpha = %d; want transparent", x, got) }
			}
			if got := ctx.OperandStack.Len(); got != 0 { t.Fatalf("operand stack depth = %d; want 0", got) }
		})
	}
}


// TestImageProcedureDataSourcePrematureEndAlignsPackedCMYKRows extends
// truncated-row coverage to packed DeviceCMYK component samples.
func TestImageProcedureDataSourcePrematureEndAlignsPackedCMYKRows(t *testing.T) {
	tests := []struct {
		name string
		width, bits int
		firstRow, partialRow string
		want []color.RGBA
	}{
		{
			name: "one-bit three-pixel row",
			width: 3, bits: 1, firstRow: "0f00", partialRow: "ff",
			want: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 255},
				{R: 0, G: 0, B: 0, A: 255},
				{R: 255, G: 255, B: 255, A: 255},
			},
		},
		{
			name: "two-bit three-pixel row",
			width: 3, bits: 2, firstRow: "00ff00", partialRow: "ff",
			want: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 255},
				{R: 0, G: 0, B: 0, A: 255},
				{R: 255, G: 255, B: 255, A: 255},
			},
		},
		{
			name: "four-bit one-pixel row",
			width: 1, bits: 4, firstRow: "0000", partialRow: "ff",
			want: []color.RGBA{{R: 255, G: 255, B: 255, A: 255}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(test.width, 2)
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

			source := fmt.Sprintf(
				"/n 0 def 8 dict dup /ImageType 1 put dup /Width %d put dup /Height 2 put "+
					"dup /BitsPerComponent %d put dup /ImageMatrix [%d 0 0 2 0 0] put "+
					"dup /ColorSpace /DeviceCMYK put dup /DataSource { "+
					"n 0 eq { /n 1 def <%s> } "+
					"{ n 1 eq { /n 2 def <%s> } { <> } ifelse } ifelse "+
					"} put image",
				test.width, test.bits, test.width, test.firstRow, test.partialRow,
			)
			parsed, err := parser.ParseSource([]byte(source))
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
				t.Fatalf("execute DeviceCMYK image: %v", err)
			}

			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			pixels := operations[0].Pixels
			for x, want := range test.want {
				if got := pixels.RGBAAt(x, 0); got != want {
					t.Errorf("complete row pixel (%d,0) = %+v; want %+v", x, got, want)
				}
			}
			for x := 0; x < test.width; x++ {
				if got := pixels.RGBAAt(x, 1).A; got != 0 {
					t.Errorf("partial row pixel (%d,1) alpha = %d; want transparent", x, got)
				}
			}
			if got := ctx.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
		})
	}
}


// TestImageDictionaryDeviceCMYK12BitRowsRemainByteAligned verifies that each
// 12-bit CMYK scanline starts at its own byte boundary and that the second
// row is not decoded from residual bits of the first row.
func TestImageDictionaryDeviceCMYK12BitRowsRemainByteAligned(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put " +
		"dup /DataSource <000fff800000fff000000fff> put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute two-row 12-bit DeviceCMYK image: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operation count = %d; want 1", len(operations))
	}
	if got, want := operations[0].Pixels.RGBAAt(0, 0), (color.RGBA{R: 255, B: 127, A: 255}); got != want {
		t.Errorf("first 12-bit CMYK row pixel = %+v; want %+v", got, want)
	}
	if got, want := operations[0].Pixels.RGBAAt(0, 1), (color.RGBA{A: 255}); got != want {
		t.Errorf("second 12-bit CMYK row pixel = %+v; want %+v", got, want)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestImageDictionaryDeviceCMYKProcedureSourceAccumulatesRows verifies that a
// procedure-backed 12-bit CMYK source may provide one complete scanline per
// invocation and that the continuation assembles the complete image.
func TestImageDictionaryDeviceCMYKProcedureSourceAccumulatesRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put " +
		"dup /DataSource { <000fff800000> } put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute chunked 12-bit DeviceCMYK image: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operation count = %d; want 1", len(operations))
	}
	want := color.RGBA{R: 255, B: 127, A: 255}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != want {
			t.Errorf("12-bit CMYK procedure row %d pixel = %+v; want %+v", y, got, want)
		}
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestImageDictionaryDeviceCMYKProcedureSourceAppliesDecodeAcrossRows verifies
// that chunked 12-bit procedure data is decoded with the same per-component
// Decode mapping on every byte-aligned scanline.
func TestImageDictionaryDeviceCMYKProcedureSourceAppliesDecodeAcrossRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	source := "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put dup /DataSource { <000fff800000> } put " +
		"dup /Decode [1 0 0 1 0 1 0 1] put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operation count = %d; want 1", len(operations))
	}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != (color.RGBA{B: 127, A: 255}) {
			t.Errorf("decoded CMYK row %d pixel = %+v; want {B:127 A:255}", y, got)
		}
	}
}


// TestImageDictionaryDeviceCMYKProcedureSourcePreservesInterpolationAcrossRows
// verifies that a chunked multi-row CMYK image retains its interpolation hint
// while applying component Decode values to every row.
func TestImageDictionaryDeviceCMYKProcedureSourcePreservesInterpolationAcrossRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	source := "9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put dup /DataSource { <000fff800000> } put " +
		"dup /Decode [1 0 0 1 0 1 0 1] put dup /Interpolate true put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operation count = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("image operation lost /Interpolate true")
	}
	want := color.RGBA{B: 127, A: 255}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != want {
			t.Errorf("interpolated CMYK row %d pixel = %+v; want %+v", y, got, want)
		}
	}
}

func TestColorImageOperatorPlanarProcedureExecStackOverflowIsAtomic(t *testing.T) {
	// The program has ten top-level objects, exactly filling the execution
	// stack. The source procedure has ten children, so scheduling its marker
	// and body must fail as one atomic operation without consuming operands.
	source := "1 1 8 [1 0 0 1 0 0] { 0 0 0 0 0 0 0 0 0 0 } <00> <00> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}

	surface, err := raster.NewSurface(1, 1)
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
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecStackOverflow) {
		t.Fatalf("execute oversized planar source procedure = %v; want ErrExecStackOverflow", err)
	}
	if got := context.OperandStack.Len(); got != 9 {
		t.Fatalf("operand stack after rejected scheduling = %d; want original 9 operands preserved", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("execution stack after rejected scheduling = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after rejected scheduling = %d; want 0", len(operations))
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after rejected scheduling = %+v; want unchanged transparent pixel", got)
	}
}

func TestColorImageOperatorPlanarProcedureFailuresRestoreStacks(t *testing.T) {
	cases := []struct {
		name string
		source string
		want error
	}{
		{name: "red plane returns non-string", source: "1 1 8 [1 0 0 1 0 0] { 99 } <00> <00> true 3 colorimage", want: ErrTypeCheck},
		{name: "green plane returns non-string", source: "1 1 8 [1 0 0 1 0 0] <ff> { 99 } <00> true 3 colorimage", want: ErrTypeCheck},
		{name: "blue plane returns non-string", source: "1 1 8 [1 0 0 1 0 0] <ff> <00> { 99 } true 3 colorimage", want: ErrTypeCheck},
		{name: "red plane execution error", source: "1 1 8 [1 0 0 1 0 0] { 99 missingImageSourceName } <00> <00> true 3 colorimage", want: ErrUndefinedName},
		{name: "green plane execution error", source: "1 1 8 [1 0 0 1 0 0] <ff> { 99 missingImageSourceName } <00> true 3 colorimage", want: ErrUndefinedName},
		{name: "blue plane execution error", source: "1 1 8 [1 0 0 1 0 0] <ff> <00> { 99 missingImageSourceName } true 3 colorimage", want: ErrUndefinedName},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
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
			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, tc.want) {
				t.Fatalf("execute failed planar colorimage source = %v; want %v", err, tc.want)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after failed planar source = %d; want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("execution stack after failed planar source = %p; want restored nil entry stack", context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after failed planar source = %d; want 0", len(operations))
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("pixel after failed planar source = %+v; want unchanged transparent pixel", got)
			}
		})
	}
}

func TestColorImageOperatorPlanarProcedureSourcesRejectPrematureEnd(t *testing.T) {
	// A planar source that returns an empty chunk before its complete plane
	// is available must fail without recording or drawing a partial RGB image.
	cases := []struct {
		name   string
		source string
	}{
		{
			name:   "first component",
			source: "1 1 8 [1 0 0 1 0 0] { <> } { <00> } { <00> } true 3 colorimage",
		},
		{
			name:   "middle component",
			source: "1 1 8 [1 0 0 1 0 0] { <ff> } { <> } { <00> } true 3 colorimage",
		},
		{
			name:   "last component",
			source: "1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } { <> } true 3 colorimage",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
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
			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
				t.Fatalf("execute incomplete planar colorimage = %v; want ErrRangeCheck", err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("execution stack after failed image = %p; want restored nil entry stack", context.ExecutionStack)
			}
			if operations := state.Operations(); len(operations) != 0 {
				t.Fatalf("image operations = %d; want 0", len(operations))
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("pixel after rejected image = %+v; want unchanged transparent pixel", got)
			}
		})
	}
}

// TestImageProcedureSourceFailuresDiscardTemporaryOperands verifies that both
// an invalid procedure result and an execution error after temporary pushes
// restore the operand stack to the image operator's caller boundary.
func TestImageProcedureSourceFailuresDiscardTemporaryOperands(t *testing.T) {
	cases := []struct {
		name       string
		procedure  string
		want       error
	}{
		{name: "non-string result", procedure: "{ 99 }", want: ErrTypeCheck},
		{name: "execution error after temporary push", procedure: "{ 99 missingImageSourceName }", want: ErrUndefinedName},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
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

			source := "1 1 8 [1 0 0 1 0 0] " + tc.procedure + " image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, tc.want) {
				t.Fatalf("execute image with failing source %s = %v; want %v", tc.procedure, err, tc.want)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth after failed source = %d; want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("execution stack after failed source = %p; want restored nil entry stack", context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after failed source = %d; want 0", len(operations))
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("pixel after failed source = %+v; want unchanged transparent pixel", got)
			}
		})
	}
}

// TestImageMaskAndDeviceNProcedureSourceFailuresDiscardTemporaryOperands
// verifies that failed image-source procedures restore the caller's stacks
// without recording a partial image for imagemask and DeviceN image paths.
func TestImageMaskAndDeviceNProcedureSourceFailuresDiscardTemporaryOperands(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "imagemask",
			source: "1 1 true [1 0 0 1 0 0] { 99 } imagemask",
		},
		{
			name: "DeviceN image dictionary",
			source: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
				"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
				"dup /ColorSpace /DeviceN put dup /DataSource { 99 } put image",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(64, 16, 512)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}

			parsed, err := parser.ParseSource([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, ErrTypeCheck) {
				t.Fatalf("execute failing %s source = %v; want %v", tc.name, err, ErrTypeCheck)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth after failed source = %d; want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("execution stack after failed source = %p; want restored nil entry stack", context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after failed source = %d; want 0", len(operations))
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("pixel after failed source = %+v; want unchanged transparent pixel", got)
			}
		})
	}
}

// TestDeviceNImageProcedureSourcePreservesPackedRowsAcrossChunks verifies
// byte-aligned rows for packed DeviceN samples when procedure chunks split
// rows and the middle chunk crosses the scanline boundary.
func TestDeviceNImageProcedureSourcePreservesPackedRowsAcrossChunks(t *testing.T) {
	tests := []struct {
		name       string
		width      int
		bits       int
		firstByte  string
		middle     string
		lastByte   string
		wantGreen  [][]uint8
	}{
		{
			name: "one-bit components",
			width: 5, bits: 1,
			firstByte: "66", middle: "4099", lastByte: "80",
			wantGreen: [][]uint8{{255, 0, 255, 0, 255}, {0, 255, 0, 255, 0}},
		},
		{
			name: "two-bit components",
			width: 3, bits: 2,
			firstByte: "3c", middle: "30c3", lastByte: "c0",
			wantGreen: [][]uint8{{255, 0, 255}, {0, 255, 0}},
		},
		{
			name: "four-bit components",
			width: 2, bits: 4,
			firstByte: "0f", middle: "f0f0", lastByte: "0f",
			wantGreen: [][]uint8{{255, 0}, {0, 255}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
				"/n 0 def 9 dict dup /ImageType 1 put " +
				fmt.Sprintf("dup /Width %d put dup /Height 2 put dup /BitsPerComponent %d put ", test.width, test.bits) +
				"dup /ImageMatrix [1 0 0 2 0 0] put dup /Decode [0 1 0 1] put " +
				"dup /ColorSpace /DeviceN put dup /Interpolate true put dup /DataSource { " +
				"n 0 eq { /n 1 def <" + test.firstByte + "> } " +
				"{ n 1 eq { /n 2 def <" + test.middle + "> } { <" + test.lastByte + "> } ifelse } ifelse " +
				"} put image"

			surface, err := raster.NewSurface(test.width, 2)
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
			parsed, err := parser.ParseSource([]byte(source))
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
				t.Fatalf("execute packed chunked DeviceN image: %v", err)
			}

			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			if !operations[0].Interpolate {
				t.Fatal("packed DeviceN image lost /Interpolate true")
			}
			for y, row := range test.wantGreen {
				for x, green := range row {
					want := color.RGBA{G: green, A: 255}
					if got := operations[0].Pixels.RGBAAt(x, y); got != want {
						t.Errorf("packed DeviceN pixel (%d,%d) = %+v; want %+v", x, y, got, want)
					}
				}
			}
			if got := ctx.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
		})
	}
}

// TestDeviceNImageProcedureSourceAppliesPackedDecodeAcrossChunks verifies
// that Decode remapping is applied to packed DeviceN samples after procedure
// chunks have been assembled across byte-aligned scanline boundaries.
func TestDeviceNImageProcedureSourceAppliesPackedDecodeAcrossChunks(t *testing.T) {
	tests := []struct {
		name      string
		width     int
		bits      int
		firstByte string
		middle    string
		lastByte  string
		wantGreen [][]uint8
	}{
		{
			name: "one-bit components", width: 5, bits: 1,
			firstByte: "66", middle: "4099", lastByte: "80",
			wantGreen: [][]uint8{{0, 255, 0, 255, 0}, {255, 0, 255, 0, 255}},
		},
		{
			name: "two-bit components", width: 3, bits: 2,
			firstByte: "3c", middle: "30c3", lastByte: "c0",
			wantGreen: [][]uint8{{0, 255, 0}, {255, 0, 255}},
		},
		{
			name: "four-bit components", width: 2, bits: 4,
			firstByte: "0f", middle: "f0f0", lastByte: "0f",
			wantGreen: [][]uint8{{0, 255}, {255, 0}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
				"/n 0 def 9 dict dup /ImageType 1 put " +
				fmt.Sprintf("dup /Width %d put dup /Height 2 put dup /BitsPerComponent %d put ", test.width, test.bits) +
				"dup /ImageMatrix [1 0 0 2 0 0] put dup /Decode [0 1 1 0] put " +
				"dup /ColorSpace /DeviceN put dup /Interpolate true put dup /DataSource { " +
				"n 0 eq { /n 1 def <" + test.firstByte + "> } " +
				"{ n 1 eq { /n 2 def <" + test.middle + "> } { <" + test.lastByte + "> } ifelse } ifelse " +
				"} put image"

			surface, err := raster.NewSurface(test.width, 2)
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
			parsed, err := parser.ParseSource([]byte(source))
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
				t.Fatalf("execute packed DeviceN image with Decode: %v", err)
			}

			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			if !operations[0].Interpolate {
				t.Fatal("packed DeviceN Decode image lost /Interpolate true")
			}
			for y, row := range test.wantGreen {
				for x, green := range row {
					want := color.RGBA{G: green, A: 255}
					if got := operations[0].Pixels.RGBAAt(x, y); got != want {
						t.Errorf("packed DeviceN Decode pixel (%d,%d) = %+v; want %+v", x, y, got, want)
					}
				}
			}
			if got := ctx.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
		})
	}
}

// TestDeviceNImageProcedureSourceAppliesDecodeAcrossChunks verifies that
// per-colorant Decode pairs are applied after procedure chunks are assembled,
// including when a component pair spans a chunk and scanline boundary.
func TestDeviceNImageProcedureSourceAppliesDecodeAcrossChunks(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := "[/DeviceN [/Cyan /Magenta] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"/n 0 def 9 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /Decode [0 1 1 0] put dup /ColorSpace /DeviceN put dup /Interpolate true put dup /DataSource { " +
		"n 0 eq { /n 1 def <40> } { n 1 eq { /n 2 def <c040> } { <c0> } ifelse } ifelse " +
		"} put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute DeviceN image with chunked Decode: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("DeviceN image lost /Interpolate true")
	}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != (color.RGBA{G: 63, A: 255}) {
			t.Errorf("Decoded DeviceN image pixel (0,%d) = %+v; want %+v", y, got, color.RGBA{G: 63, A: 255})
		}
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}

// TestDeviceNImageProcedureSourceAccumulatesChunksAcrossRows verifies that
// a DeviceN image data-source procedure can return partial component data
// across scanline boundaries without losing its color-space transform.
func TestDeviceNImageProcedureSourceAccumulatesChunksAcrossRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := "[/DeviceN [/Cyan /Magenta] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"/n 0 def 8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /ColorSpace /DeviceN put dup /Interpolate true put dup /DataSource { " +
		"n 0 eq { /n 1 def <40> } { n 1 eq { /n 2 def <c040> } { <c0> } ifelse } ifelse " +
		"} put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute chunked DeviceN image: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("DeviceN image lost /Interpolate true")
	}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != (color.RGBA{G: 192, A: 255}) {
			t.Errorf("DeviceN image pixel (0,%d) = %+v; want %+v", y, got, color.RGBA{G: 192, A: 255})
		}
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}



// TestDeviceNProcedureDataSourceAccumulatesPackedChunksBeforePrematureEnd
// verifies that several short procedure results can complete a packed row,
// while a later incomplete row is kept out of the rendered image.
func TestDeviceNProcedureDataSourceAccumulatesPackedChunksBeforePrematureEnd(t *testing.T) {
	source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"/n 0 def 9 dict dup /ImageType 1 put dup /Width 5 put dup /Height 2 put " +
		"dup /BitsPerComponent 1 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /Decode [0 1 0 1] put dup /ColorSpace /DeviceN put " +
		"dup /DataSource { n 0 eq { /n 1 def <66> } " +
		"{ n 1 eq { /n 2 def <40> } " +
		"{ n 2 eq { /n 3 def <99> } { <> } ifelse } ifelse } ifelse } put image"

	surface, err := raster.NewSurface(5, 2)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute chunked packed DeviceN image: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	wantGreen := []uint8{255, 0, 255, 0, 255}
	for x, green := range wantGreen {
		want := color.RGBA{G: green, A: 255}
		if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
			t.Errorf("complete packed row pixel (%d,0) = %+v; want %+v", x, got, want)
		}
		if got := operations[0].Pixels.RGBAAt(x, 1).A; got != 0 {
			t.Errorf("incomplete packed row pixel (%d,1) alpha = %d; want transparent", x, got)
		}
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestDeviceNProcedureDataSourcePrematureEndPreservesPackedDecodeAndInterpolation
// verifies Decode and interpolation metadata remain effective when a packed
// procedure source ends after several chunks inside its final scanline.
func TestDeviceNProcedureDataSourcePrematureEndPreservesPackedDecodeAndInterpolation(t *testing.T) {
	source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"/n 0 def 10 dict dup /ImageType 1 put dup /Width 5 put dup /Height 2 put " +
		"dup /BitsPerComponent 1 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /Decode [0 1 1 0] put dup /ColorSpace /DeviceN put dup /Interpolate true put " +
		"dup /DataSource { n 0 eq { /n 1 def <66> } " +
		"{ n 1 eq { /n 2 def <40> } " +
		"{ n 2 eq { /n 3 def <99> } { <> } ifelse } ifelse } ifelse } put image"

	surface, err := raster.NewSurface(5, 2)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute packed DeviceN image with Decode and premature end: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("packed DeviceN image lost /Interpolate true")
	}
	wantGreen := []uint8{0, 255, 0, 255, 0}
	for x, green := range wantGreen {
		want := color.RGBA{G: green, A: 255}
		if got := operations[0].Pixels.RGBAAt(x, 0); got != want {
			t.Errorf("complete decoded row pixel (%d,0) = %+v; want %+v", x, got, want)
		}
		if got := operations[0].Pixels.RGBAAt(x, 1).A; got != 0 {
			t.Errorf("incomplete decoded row pixel (%d,1) alpha = %d; want transparent", x, got)
		}
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestDeviceNProcedureDataSourceEmptyFirstChunkProducesTransparentImage verifies
// that an immediately empty procedure result terminates a packed DeviceN image
// without painting pixels or leaving temporary operands behind.
func TestDeviceNProcedureDataSourceEmptyFirstChunkProducesTransparentImage(t *testing.T) {
	source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"10 dict dup /ImageType 1 put dup /Width 5 put dup /Height 2 put " +
		"dup /BitsPerComponent 1 put dup /ImageMatrix [1 0 0 2 0 0] put " +
		"dup /Decode [0 1 1 0] put dup /ColorSpace /DeviceN put " +
		"dup /Interpolate true put dup /DataSource { <> } put image"

	surface, err := raster.NewSurface(5, 2)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute DeviceN image with empty first data chunk: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("empty packed DeviceN image lost /Interpolate true")
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := operations[0].Pixels.RGBAAt(x, y).A; got != 0 {
				t.Errorf("empty-source pixel (%d,%d) alpha = %d; want transparent", x, y, got)
			}
		}
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestDeviceRGBProcedureDataSourceEmptyFirstChunkProducesTransparentImage verifies
// an empty first procedure result is handled consistently for ImageType 1 RGB
// data sources and does not paint or leak operands.
func TestDeviceRGBProcedureDataSourceEmptyFirstChunkProducesTransparentImage(t *testing.T) {
	source := "10 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceRGB put dup /Interpolate true put " +
		"dup /DataSource { <> } put image"

	surface, err := raster.NewSurface(2, 1)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute DeviceRGB image with empty first data chunk: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("empty DeviceRGB image lost /Interpolate true")
	}
	for x := 0; x < 2; x++ {
		if got := operations[0].Pixels.RGBAAt(x, 0).A; got != 0 {
			t.Errorf("empty-source RGB pixel (%d,0) alpha = %d; want transparent", x, got)
		}
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}

// TestDeviceCMYKProcedureDataSourceEmptyFirstChunkProducesTransparentImage verifies
// an empty initial procedure result terminates a 12-bit CMYK image without
// painting partial samples or leaking operands.
func TestDeviceCMYKProcedureDataSourceEmptyFirstChunkProducesTransparentImage(t *testing.T) {
	source := "10 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put dup /Decode [0 1 0 1 0 1 0 1] put " +
		"dup /Interpolate true put dup /DataSource { <> } put image"

	surface, err := raster.NewSurface(1, 1)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute DeviceCMYK image with empty first data chunk: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("empty DeviceCMYK image lost /Interpolate true")
	}
	if got := operations[0].Pixels.RGBAAt(0, 0).A; got != 0 {
		t.Errorf("empty-source CMYK pixel alpha = %d; want transparent", got)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}

// TestDeviceCMYKProcedureDataSourcePrematureEndPreservesCompleteRows verifies
// that a chunked 12-bit CMYK source keeps complete rows, leaves the missing
// remainder transparent, and retains Decode and Interpolate metadata.
func TestDeviceCMYKProcedureDataSourcePrematureEndPreservesCompleteRows(t *testing.T) {
	source := "/chunk 0 def " +
		"10 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put " +
		"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace /DeviceCMYK put dup /Decode [0 1 0 1 0 1 0 1] put " +
		"dup /Interpolate true put dup /DataSource { chunk 0 eq { /chunk 1 def <000ffffff000> } { () } ifelse } put image"

	surface, err := raster.NewSurface(1, 2)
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
	parsed, err := parser.ParseSource([]byte(source))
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
		t.Fatalf("execute truncated 12-bit DeviceCMYK image: %v", err)
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("truncated DeviceCMYK image lost /Interpolate true")
	}
	pixels := operations[0].Pixels
	if got := pixels.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
		t.Fatalf("image snapshot bounds = %v; want 1x2", got)
	}
	if got := pixels.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("complete CMYK row pixel = %+v; want opaque red", got)
	}
	if got := pixels.RGBAAt(0, 1).A; got != 0 {
		t.Errorf("incomplete CMYK row alpha = %d; want transparent", got)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
}


// TestColorImageOperatorPlanarProcedureSourcesDiscardPartialPlaneOnPrematureEnd
// verifies that a planar component which yields partial bytes and then EOF
// fails atomically and releases its image-source continuation.
func TestColorImageOperatorPlanarProcedureSourcesDiscardPartialPlaneOnPrematureEnd(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "first component",
			source: "/planarRCount 0 def 2 1 8 [1 0 0 1 0 0] { planarRCount 0 eq { /planarRCount 1 def <ff> } { () } ifelse } { <0000> } { <0000> } true 3 colorimage",
		},
		{
			name:   "middle component",
			source: "/planarGCount 0 def 2 1 8 [1 0 0 1 0 0] { <0000> } { planarGCount 0 eq { /planarGCount 1 def <ff> } { () } ifelse } { <0000> } true 3 colorimage",
		},
		{
			name:   "last component",
			source: "/planarBCount 0 def 2 1 8 [1 0 0 1 0 0] { <0000> } { <0000> } { planarBCount 0 eq { /planarBCount 1 def <ff> } { () } ifelse } true 3 colorimage",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 1)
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
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); !errors.Is(err, ErrRangeCheck) {
				t.Fatalf("execute partial planar colorimage = %v; want ErrRangeCheck", err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth after failed planar source = %d; want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("execution stack after failed planar source = %p; want restored nil entry stack", context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after failed planar source = %d; want 0", len(operations))
			}
			for y := 0; y < 1; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after failed planar source = %+v; want unchanged transparent pixel", x, y, got)
					}
				}
			}
		})
	}
}


func TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndRestoresStacks(t *testing.T) {
	// A 5x2 plane at 2 bits per sample needs four bytes. Returning one byte
	// and then an empty string must reject the incomplete plane atomically.
	source := "/planarRCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"{ planarRCount 0 eq { /planarRCount 1 def <ff> } { () } ifelse } " +
		"<00000000> <00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}

	surface, err := raster.NewSurface(5, 2)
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
		t.Fatalf("execute incomplete sub-byte planar component = %v; want ErrRangeCheck", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after incomplete sub-byte plane = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after incomplete sub-byte plane = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after incomplete sub-byte plane = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after incomplete sub-byte plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) after incomplete sub-byte plane = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}


func TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndInLaterComponentsRestoresStacks(t *testing.T) {
	// A 5x2 plane at 2 bits per sample needs four bytes. Exercise partial
	// component-plane EOF in green and blue after earlier planes completed.
	cases := []struct {
		name   string
		source string
	}{
		{
			name: "green component",
			source: "/planarGCount 0 def 5 2 2 [1 0 0 1 0 0] " +
				"<00000000> " +
				"{ planarGCount 0 eq { /planarGCount 1 def <ff> } { () } ifelse } " +
				"<00000000> true 3 colorimage",
		},
		{
			name: "blue component",
			source: "/planarBCount 0 def 5 2 2 [1 0 0 1 0 0] " +
				"<00000000> <00000000> " +
				"{ planarBCount 0 eq { /planarBCount 1 def <ff> } { () } ifelse } " +
				"true 3 colorimage",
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
			surface, err := raster.NewSurface(5, 2)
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
				t.Fatalf("execute incomplete sub-byte %s plane = %v; want ErrRangeCheck", tc.name, err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after incomplete %s plane = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after incomplete %s plane = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after incomplete %s plane = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("image operations after incomplete %s plane = %d; want 0", tc.name, len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 5; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after incomplete %s plane = %+v; want unchanged transparent pixel", x, y, tc.name, got)
					}
				}
			}
		})
	}
}


func TestColorImageOperatorPlanarProcedureSubByteMultipleChunksPrematureEndRestoresStacks(t *testing.T) {
	// A 5x2 plane at 2 bits per sample needs four bytes. Two one-byte
	// chunks are accumulated before the procedure returns an empty string.
	source := "/planarGCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"<00000000> " +
		"{ planarGCount 0 eq { /planarGCount 1 def <ff> } " +
		"{ planarGCount 1 eq { /planarGCount 2 def <aa> } { () } ifelse } ifelse } " +
		"<00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(5, 2)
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
		t.Fatalf("execute incomplete multi-chunk sub-byte green plane = %v; want ErrRangeCheck", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after incomplete multi-chunk plane = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after incomplete multi-chunk plane = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after incomplete multi-chunk plane = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after incomplete multi-chunk plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) after incomplete multi-chunk plane = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}

func TestColorImageOperatorPlanarProcedureBudgetFailureRestoresStacks(t *testing.T) {
	// Nine literal operands and the colorimage dispatch consume ten steps.
	// The first procedure literal then runs, and the next one exhausts the
	// budget while the image-source continuation marker is still pending.
	source := "1 1 8 [1 0 0 1 0 0] { 123 456 0 0 0 0 0 0 0 0 } <00> <00> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}

	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 16, 11)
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
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("execute budget-limited planar source procedure = %v; want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 11 {
		t.Fatalf("execution steps = %d; want 11 (first procedure object admitted)", got)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after aborted continuation = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after aborted continuation = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after aborted continuation = %d; want 0", len(operations))
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after aborted continuation = %+v; want unchanged transparent pixel", got)
	}
}


type cancelAfterContextErrCalls struct {
	calls     int
	cancelAt  int
	done      chan struct{}
	cancelled bool
}

func newCancelAfterContextErrCalls(cancelAt int) *cancelAfterContextErrCalls {
	return &cancelAfterContextErrCalls{cancelAt: cancelAt, done: make(chan struct{})}
}

func (c *cancelAfterContextErrCalls) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c *cancelAfterContextErrCalls) Done() <-chan struct{}       { return c.done }
func (c *cancelAfterContextErrCalls) Value(any) any               { return nil }
func (c *cancelAfterContextErrCalls) Err() error {
	c.calls++
	if !c.cancelled && c.calls >= c.cancelAt {
		close(c.done)
		c.cancelled = true
	}
	if c.cancelled {
		return context.Canceled
	}
	return nil
}

func TestColorImageOperatorPlanarProcedureContextCancellationRestoresStacks(t *testing.T) {
	// Execute checks cancellation once on entry and once before each object.
	// Ten top-level objects schedule the continuation; call 12 admits the
	// first procedure literal, and call 13 cancels before the next one.
	source := "1 1 8 [1 0 0 1 0 0] { 123 456 0 0 0 0 0 0 0 0 } <00> <00> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}

	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 64)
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
	cancelContext := newCancelAfterContextErrCalls(13)
	if err := interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: cancelContext}); !errors.Is(err, context.Canceled) {
		t.Fatalf("execute cancelled planar source procedure = %v; want context.Canceled", err)
	}
	if got := cancelContext.calls; got != 13 {
		t.Fatalf("context cancellation checks = %d; want 13 (after first procedure literal)", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after cancelled continuation = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after cancelled continuation = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after cancelled continuation = %d; want 0", len(operations))
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after cancelled continuation = %+v; want unchanged transparent pixel", got)
	}
}

func TestColorImageOperatorPlanarProcedureCancellationAfterChunkConsumptionRestoresStacks(t *testing.T) {
	// The first one-byte result is consumed by the continuation, which then
	// schedules the same source procedure for the remaining two bytes. The
	// context cancels before the second procedure invocation.
	source := "1 1 8 [1 0 0 1 0 0] { <ff> } <00> <00> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 64)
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
	cancelContext := newCancelAfterContextErrCalls(14)
	if err := interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: cancelContext}); !errors.Is(err, context.Canceled) {
		t.Fatalf("execute cancelled planar source after partial chunk = %v; want context.Canceled", err)
	}
	if got := cancelContext.calls; got != 14 {
		t.Fatalf("context cancellation checks = %d; want 14 (after the continuation consumed the first chunk)", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after cancelled partial continuation = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after cancelled partial continuation = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after cancelled partial continuation = %d; want 0", len(operations))
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after cancelled partial continuation = %+v; want unchanged transparent pixel", got)
	}
}

func TestColorImageOperatorPlanarProcedureCancellationBetweenComponentSourcesRestoresStacks(t *testing.T) {
	// The first procedure supplies the complete red plane. Its continuation
	// stores that plane and schedules the green procedure; cancellation must
	// stop execution before the second component source can run.
	source := "1 1 8 [1 0 0 1 0 0] { <ff> } { <00> } <00> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 64)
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
	// Execute checks once on entry and once before each top-level object.
	// The first source literal runs at check 11, its continuation switches
	// to the second source at check 12, and check 13 cancels before it runs.
	cancelContext := newCancelAfterContextErrCalls(13)
	if err := interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: cancelContext}); !errors.Is(err, context.Canceled) {
		t.Fatalf("execute cancelled between planar component sources = %v; want context.Canceled", err)
	}
	if got := cancelContext.calls; got != 13 {
		t.Fatalf("context cancellation checks = %d; want 13 (after first plane completion and second source scheduling)", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after cancelled plane transition = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after cancelled plane transition = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after cancelled plane transition = %d; want 0", len(operations))
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel after cancelled plane transition = %+v; want unchanged transparent pixel", got)
	}
}

func TestColorImageOperatorPlanarProcedureSourcesStreamMultipleChunks(t *testing.T) {
	// Every component is procedure-backed and returns its two-byte plane in
	// two separate one-byte strings. This exercises continuation completion
	// and source switching for all three component streams in one image.
	source := "/planarR 0 def /planarG 0 def /planarB 0 def " +
		"2 1 8 [1 0 0 1 0 0] " +
		"{ planarR 0 eq { /planarR 1 def <ff> } { <00> } ifelse } " +
		"{ planarG 0 eq { /planarG 1 def <00> } { <ff> } ifelse } " +
		"{ planarB 0 eq { /planarB 1 def <20> } { <40> } ifelse } " +
		"true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := executionContext.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(executionContext, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute three procedure-backed planar streams: %v", err)
	}
	want := []color.RGBA{{R: 255, B: 32, A: 255}, {G: 255, B: 64, A: 255}}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after complete planar streams = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after complete planar streams = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("image snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
}

func TestColorImageOperatorPlanarProcedureSourcesStreamSubByteRows(t *testing.T) {
	// Each procedure returns one byte per invocation. For a 9-pixel-wide,
	// two-row, 1-bit plane, each row occupies two independently aligned bytes.
	redSource := "{ planarR 0 eq { /planarR 1 def <80> } " +
		"{ planarR 1 eq { /planarR 2 def <80> } " +
		"{ planarR 2 eq { /planarR 3 def <40> } { /planarR 4 def <00> } ifelse } ifelse } ifelse }"
	greenSource := "{ planarG 0 eq { /planarG 1 def <40> } " +
		"{ planarG 1 eq { /planarG 2 def <00> } " +
		"{ planarG 2 eq { /planarG 3 def <80> } { /planarG 4 def <80> } ifelse } ifelse } ifelse }"
	blueSource := "{ planarB 0 eq { /planarB 1 def <20> } " +
		"{ planarB 1 eq { /planarB 2 def <00> } " +
		"{ planarB 2 eq { /planarB 3 def <40> } { /planarB 4 def <00> } ifelse } ifelse } ifelse }"
	source := "/planarR 0 def /planarG 0 def /planarB 0 def " +
		"9 2 1 [1 0 0 1 0 0] " + redSource + " " + greenSource + " " + blueSource +
		" true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(9, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(128, 16, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if err := executionContext.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(executionContext, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute sub-byte multi-row planar streams: %v", err)
	}
	want := make([]color.RGBA, 18)
	redBits := []int{0, 8, 10}
	greenBits := []int{1, 9, 17}
	blueBits := []int{2, 10}
	for i := range want {
		want[i].A = 255
	}
	for _, index := range redBits {
		want[index].R = 255
	}
	for _, index := range greenBits {
		want[index].G = 255
	}
	for _, index := range blueBits {
		want[index].B = 255
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 9; x++ {
			expected := want[y*9+x]
			if got := surface.RGBA().RGBAAt(x, y); got != expected {
				t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after sub-byte planar streams = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after sub-byte planar streams = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 9; x++ {
			expected := want[y*9+x]
			if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
				t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, expected, got)
			}
		}
	}
}

func TestColorImageOperatorPlanarProcedureSourcesStreamTwoAndFourBitRows(t *testing.T) {
	for _, bits := range []int{2, 4} {
		bits := bits
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			width, height := 5, 2
			if bits == 4 {
				width = 3
			}
			maxSample := (1 << bits) - 1
			rowBytes := (width*bits + 7) / 8
			planeBytes := make([][]byte, 3)
			want := make([]color.RGBA, width*height)
			for channel := 0; channel < 3; channel++ {
				planeBytes[channel] = make([]byte, rowBytes*height)
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						index := y*width + x
						sample := 0
						if (index+channel)%3 == 0 {
							sample = maxSample
						}
						if channel == 0 {
							want[index].R = uint8(sample * 255 / maxSample)
						} else if channel == 1 {
							want[index].G = uint8(sample * 255 / maxSample)
						} else {
							want[index].B = uint8(sample * 255 / maxSample)
						}
						want[index].A = 255
						bitOffset := x * bits
						byteIndex := y*rowBytes + bitOffset/8
						shift := 8 - bits - bitOffset%8
						planeBytes[channel][byteIndex] |= byte(sample << shift)
					}
				}
			}
			procedure := func(name string, data []byte) string {
				body := fmt.Sprintf("<%02x>", data[len(data)-1])
				for i := len(data) - 2; i >= 0; i-- {
					body = fmt.Sprintf("%s %d eq { /%s %d def <%02x> } { %s } ifelse",
						name, i, name, i+1, data[i], body)
				}
				return fmt.Sprintf("/%s 0 def { %s }", name, body)
			}
			source := fmt.Sprintf("%d %d %d [1 0 0 1 0 0] %s %s %s true 3 colorimage",
				width, height, bits,
				procedure("planarR", planeBytes[0]),
				procedure("planarG", planeBytes[1]),
				procedure("planarB", planeBytes[2]))
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			surface, err := raster.NewSurface(width, height)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			executionContext, err := NewExecutionContext(128, 16, 4096)
			if err != nil {
				t.Fatal(err)
			}
			if err := executionContext.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(executionContext, NewStandardOperatorRegistry(), 512)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute %d-bit multi-row planar streams: %v", bits, err)
			}
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					expected := want[y*width+x]
					if got := surface.RGBA().RGBAAt(x, y); got != expected {
						t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
					}
				}
			}
			if got := executionContext.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack after %d-bit planar streams = %d; want 0", bits, got)
			}
			if executionContext.ExecutionStack != nil {
				t.Fatalf("context execution stack after %d-bit planar streams = %p; want restored nil entry stack", bits, executionContext.ExecutionStack)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					expected := want[y*width+x]
					if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
						t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
					}
				}
			}
		})
	}
}


func TestColorImageOperatorPlanarProcedureCancellationDuringSubBytePlaneRestoresStacks(t *testing.T) {
	// A 5-pixel row at 2 bits per sample occupies two bytes. The procedure
	// returns one byte per invocation, so cancellation after the first chunk
	// leaves a partially accumulated row in the red component plane.
	source := "5 2 2 [1 0 0 1 0 0] { <ff> } <00000000> <00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 10 {
		t.Fatalf("top-level program object count = %d; want 10", got)
	}

	surface, err := raster.NewSurface(5, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 64)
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

	// The first one-byte procedure result is consumed, then cancellation is
	// observed before the procedure runs again to complete the sub-byte plane.
	cancelContext := newCancelAfterContextErrCalls(14)
	if err := interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: cancelContext}); !errors.Is(err, context.Canceled) {
		t.Fatalf("execute cancelled sub-byte planar source = %v; want context.Canceled", err)
	}
	if got := cancelContext.calls; got != 14 {
		t.Fatalf("context cancellation checks = %d; want 14 (after first partial-plane chunk)", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after cancelled sub-byte plane = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after cancelled sub-byte plane = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after cancelled partial plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel after cancelled partial plane at (%d,%d) = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}


func TestColorImageOperatorPlanarProcedureSubByteMultipleChunksMalformedResultRestoresStacks(t *testing.T) {
	// A 5x2 plane at 2 bits per sample needs four bytes. The green
	// procedure yields two bytes across separate continuations, then returns
	// an integer instead of a string while the component plane is incomplete.
	source := "/planarGCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"<00000000> " +
		"{ planarGCount 0 eq { /planarGCount 1 def <ff> } " +
		"{ planarGCount 1 eq { /planarGCount 2 def <aa> } { 123 } ifelse } ifelse } " +
		"<00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(5, 2)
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
	if err := interpreter.Execute(program); !errors.Is(err, ErrTypeCheck) {
		t.Fatalf("execute malformed multi-chunk sub-byte green plane = %v; want ErrTypeCheck", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after malformed multi-chunk plane = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after malformed multi-chunk plane = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after malformed multi-chunk plane = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after malformed multi-chunk plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) after malformed multi-chunk plane = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}


func TestColorImageOperatorPlanarProcedureSubByteMultipleChunksExecutionFailureRestoresStacks(t *testing.T) {
	// A 5x2 plane at 2 bits per sample needs four bytes. The green
	// procedure yields two one-byte chunks, then executes an undefined name
	// while the component plane is still incomplete.
	source := "/planarGCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"<00000000> " +
		"{ planarGCount 0 eq { /planarGCount 1 def <ff> } " +
		"{ planarGCount 1 eq { /planarGCount 2 def <aa> } { missingPlanarChunkSource } ifelse } ifelse } " +
		"<00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(5, 2)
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
	if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("execute failing multi-chunk sub-byte green plane = %v; want ErrUndefinedName", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after failed multi-chunk plane = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after failed multi-chunk plane = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after failed multi-chunk plane = %p; want restored nil entry stack", context.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after failed multi-chunk plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) after failed multi-chunk plane = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}

func TestColorImageOperatorPlanarProcedureCancellationAfterMultipleSubByteChunksRestoresStacks(t *testing.T) {
	// A 5x2, 2-bit plane needs four bytes. Let the procedure yield two
	// one-byte chunks, then cancel before its third invocation. This leaves
	// one complete row and one partial row buffered in the source continuation.
	source := "/planarChunkCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"{ planarChunkCount 0 eq { /planarChunkCount 1 def <ff> } " +
		"{ planarChunkCount 1 eq { /planarChunkCount 2 def <aa> } { <55> } ifelse } ifelse } " +
		"<00000000> <00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 13 {
		t.Fatalf("top-level program object count = %d; want 13", got)
	}
	surface, err := raster.NewSurface(5, 2)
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

	// The first procedure invocation consumes checks 15–24. The continuation
	// schedules the second invocation; its nested branch consumes checks
	// 26–41. Check 43 is the next source invocation, after two chunks have
	// been appended and before a third chunk can be produced.
	cancelContext := newCancelAfterContextErrCalls(43)
	if err := interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: cancelContext}); !errors.Is(err, context.Canceled) {
		t.Fatalf("execute cancelled after multiple sub-byte planar chunks = %v; want context.Canceled", err)
	}
	if got := cancelContext.calls; got != 43 {
		t.Fatalf("context cancellation checks = %d; want 43 (after two partial-plane chunks)", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after cancelled multi-chunk plane = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after cancelled multi-chunk plane = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after cancelled multi-chunk plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel after cancelled multi-chunk plane at (%d,%d) = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}

func TestColorImageOperatorPlanarProcedureSubByteMultipleChunksBudgetFailureRestoresStacks(t *testing.T) {
	// A 5x2, 2-bit plane needs four bytes. The procedure supplies two
	// one-byte chunks, then the execution budget expires before the third
	// invocation can complete the plane.
	source := "/planarBudgetChunkCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"{ planarBudgetChunkCount 0 eq { /planarBudgetChunkCount 1 def <ff> } " +
		"{ planarBudgetChunkCount 1 eq { /planarBudgetChunkCount 2 def <aa> } { <55> } ifelse } ifelse } " +
		"<00000000> <00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 13 {
		t.Fatalf("top-level program object count = %d; want 13", got)
	}
	surface, err := raster.NewSurface(5, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(32, 16, 41)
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
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("execute budget-limited multi-chunk sub-byte planar source = %v; want ErrExecutionLimit", err)
	}
	if got := executionContext.Steps(); got != 41 {
		t.Fatalf("execution steps = %d; want budget boundary 41", got)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after budget-limited multi-chunk plane = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after budget-limited multi-chunk plane = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after budget-limited multi-chunk plane = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel after budget-limited multi-chunk plane at (%d,%d) = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}


func TestColorImageOperatorPlanarProcedureSubByteMultipleChunksOperandOverflowRestoresStacks(t *testing.T) {
	// The first invocation contributes one byte to a 5x2, 2-bit plane.
	// The second invocation overflows the bounded operand stack before it
	// can return the next chunk; the buffered partial plane must be discarded.
	source := "/planarOverflowChunkCount 0 def 5 2 2 [1 0 0 1 0 0] " +
		"{ planarOverflowChunkCount 0 eq { /planarOverflowChunkCount 1 def <ff> } " +
		"{ 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 <aa> } ifelse } " +
		"<00000000> <00000000> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(program.Objects); got != 13 {
		t.Fatalf("top-level program object count = %d; want 13", got)
	}
	surface, err := raster.NewSurface(5, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	executionContext, err := NewExecutionContext(16, 16, 256)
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
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("execute operand-stack-limited multi-chunk sub-byte planar source = %v; want ErrStackOverflow", err)
	}
	if got := executionContext.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after multi-chunk source overflow = %d; want caller boundary 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after multi-chunk source overflow = %d; want 0", got)
	}
	if executionContext.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", executionContext.ExecutionStack)
	}
	if operations := state.ImageOperations(); len(operations) != 0 {
		t.Fatalf("image operations after multi-chunk source overflow = %d; want 0", len(operations))
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel after multi-chunk source overflow at (%d,%d) = %+v; want unchanged transparent pixel", x, y, got)
			}
		}
	}
}

func TestColorImageOperatorChunky12BitProcedurePrematureEndPreservesCompleteRowsAndRestoresStacks(t *testing.T) {
	// A 3x2 chunky RGB image has a 14-byte packed row. The procedure
	// supplies exactly that row, then signals EOF; the complete row must
	// render while the missing row remains transparent.
	source := "/chunky12Count 0 def 3 2 12 [1 0 0 -1 0 2] " +
		"{ chunky12Count 0 eq { /chunky12Count 1 def <fff000000000fff000000000fff0> } { () } ifelse } " +
		"false 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(3, 2)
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
		t.Fatalf("execute prematurely terminated chunky 12-bit colorimage: %v", err)
	}

	// The raster surface uses device-space row order, placing the first
	// PostScript image row at y=1 for this image matrix.
	want := []color.RGBA{
		{}, {}, {},
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != want[y*3+x] {
				t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, want[y*3+x])
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	// Image-operation snapshots retain PostScript image-space row order,
	// which is vertically opposite to the VM raster surface's device rows.
	snapshotWant := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
		{}, {}, {},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := operations[0].Pixels.RGBAAt(x, y); got != snapshotWant[y*3+x] {
				t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, snapshotWant[y*3+x])
			}
		}
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after partial chunky image = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after partial chunky image = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", context.ExecutionStack)
	}
}

func TestColorImageOperatorChunky12BitProcedurePartialFinalRowPreservesCompleteRowsAndRestoresStacks(t *testing.T) {
	// A 3x2 chunky RGB image has a 14-byte packed row. The procedure
	// supplies one complete row plus five bytes of the next row, then signals EOF; the complete row must
	// render while the missing row remains transparent.
	source := "/chunky12Count 0 def 3 2 12 [1 0 0 -1 0 2] " +
		"{ chunky12Count 0 eq { /chunky12Count 1 def <fff000000000fff000000000fff0123456789a> } { () } ifelse } " +
		"false 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := raster.NewSurface(3, 2)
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
		t.Fatalf("execute partially terminated chunky 12-bit colorimage: %v", err)
	}

	// The raster surface uses device-space row order, placing the first
	// PostScript image row at y=1 for this image matrix.
	want := []color.RGBA{
		{}, {}, {},
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != want[y*3+x] {
				t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, want[y*3+x])
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	// Image-operation snapshots retain PostScript image-space row order,
	// which is vertically opposite to the VM raster surface's device rows.
	snapshotWant := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
		{}, {}, {},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := operations[0].Pixels.RGBAAt(x, y); got != snapshotWant[y*3+x] {
				t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, snapshotWant[y*3+x])
			}
		}
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack after partial chunky image = %d; want 0", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after partial chunky image = %d; want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatalf("context execution stack after Execute = %p; want restored nil entry stack", context.ExecutionStack)
	}
}


// TestColorImageOperatorPlanar12BitProcedurePartialPlanePrematureEndRestoresStacks
// verifies that an EOF before the first complete planar row leaves the image
// transparent while consuming its operands and restoring execution stacks.
func TestColorImageOperatorPlanar12BitProcedurePartialPlanePrematureEndRestoresStacks(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{
			name: "red component",
			source: "/planarRCount 0 def 2 2 12 [1 0 0 1 0 0] " +
				"{ planarRCount 0 eq { /planarRCount 1 def <ff> } { () } ifelse } " +
				"<000000000000> <000000000000> true 3 colorimage",
		},
		{
			name: "green component",
			source: "2 2 12 [1 0 0 1 0 0] <000000000000> " +
				"/planarGCount 0 def " +
				"{ planarGCount 0 eq { /planarGCount 1 def <ff> } { () } ifelse } " +
				"<000000000000> true 3 colorimage",
		},
		{
			name: "blue component",
			source: "2 2 12 [1 0 0 1 0 0] <000000000000> <000000000000> " +
				"/planarBCount 0 def " +
				"{ planarBCount 0 eq { /planarBCount 1 def <ff> } { () } ifelse } " +
				"true 3 colorimage",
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
				t.Fatalf("operand stack after incomplete 12-bit %s plane = %d; want 0", tc.name, got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack after incomplete 12-bit %s plane = %d; want 0", tc.name, got)
			}
			if context.ExecutionStack != nil {
				t.Fatalf("context execution stack after incomplete 12-bit %s plane = %p; want restored nil entry stack", tc.name, context.ExecutionStack)
			}
			if operations := state.ImageOperations(); len(operations) != 1 {
				t.Fatalf("image operations after incomplete 12-bit %s plane = %d; want 1", tc.name, len(operations))
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
						t.Errorf("pixel (%d,%d) after incomplete 12-bit %s plane = %+v; want transparent pixel", x, y, tc.name, got)
					}
				}
			}
		})
	}
}


func TestDeviceNImageProcedurePartial12BitEOFRecordsDecodedCompleteRow(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	source := []byte(`[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/n 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n 0 eq { /n 1 def <000fff800000ffffff> } { <> } ifelse
} put image`)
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
		t.Fatalf("execute DeviceN partial image procedure: %v", err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("DeviceN image operations = %+v; want one decoded image snapshot", operations)
	}
	want := map[color.RGBA]int{
		{G: 128, A: 255}: 1,
		{A: 255}: 1,
		{}: 2,
	}
	for label, pixels := range map[string]*image.RGBA{
		"surface": surface.RGBA(),
		"snapshot": operations[0].Pixels,
	} {
		got := make(map[color.RGBA]int)
		for y := 0; y < 2; y++ {
			for x := 0; x < 2; x++ {
				got[pixels.RGBAAt(x, y)]++
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s DeviceN partial image pixels = %v; want %v", label, got, want)
		}
	}
}


func TestDeviceNImageProcedurePartial12BitEOFAccumulatesUnevenChunks(t *testing.T) {
	cases := []struct {
		name   string
		chunks string
	}{
		{name: "one-byte boundary", chunks: "<00> <0fff800000> <ffffff>"},
		{name: "split packed sample", chunks: "<000f> <ff8000> <00ffffff>"},
		{name: "complete-row boundary", chunks: "<000fff8000> <00ffffff>"},
		{name: "four uneven chunks", chunks: "<000f> <ff> <800000ff> <ffff>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 2)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			ctx, err := NewExecutionContext(64, 16, 512)
			if err != nil {
				t.Fatal(err)
			}
			if err := ctx.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			source := []byte(fmt.Sprintf(`[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/chunks [%s] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image`, tc.chunks))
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
				t.Fatalf("execute chunked DeviceN partial image: %v", err)
			}
			if got := ctx.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("interpreter execution stack depth = %d; want 0", got)
			}
			if ctx.ExecutionStack != nil {
				t.Fatalf("context execution stack = %p; want restored nil entry stack", ctx.ExecutionStack)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 || operations[0].Pixels == nil {
				t.Fatalf("DeviceN image operations = %+v; want one decoded image snapshot", operations)
				}
			want := map[color.RGBA]int{
				{G: 128, A: 255}: 1,
				{A: 255}: 1,
				{}: 2,
			}
			for label, pixels := range map[string]*image.RGBA{
				"surface":  surface.RGBA(),
				"snapshot": operations[0].Pixels,
			} {
				got := make(map[color.RGBA]int)
				for y := 0; y < 2; y++ {
					for x := 0; x < 2; x++ {
						got[pixels.RGBAAt(x, y)]++
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s DeviceN partial image pixels = %v; want %v", label, got, want)
				}
			}
		})
	}
}

// TestColorImageOperatorChunkedTwelveBitProcedureEOFPreservesCompleteRows
// verifies chunky RGB data-source continuations retain complete 12-bit rows
// while discarding a truncated trailing row after the procedure signals EOF.
func TestColorImageOperatorChunkedTwelveBitProcedureEOFPreservesCompleteRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// A 1-pixel RGB row occupies five bytes at 12 bits per component.
	// The procedure supplies one complete row, two bytes of the next row,
	// then an empty string to signal EOF.
	source := "/chunks [ <12> <3a> <bc> <ff> <f0> <45> <67> <> ] def " +
		"/index 0 def " +
		"1 2 12 [1 0 0 1 0 0] " +
		"{ chunks index get /index index 1 add def } false 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute chunked 12-bit RGB colorimage: %v", err)
	}

	want := []color.RGBA{{R: 18, G: 171, B: 255, A: 255}, {A: 0}}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Errorf("pixel (0,%d) = %+v; want %+v", y, got, expected)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
	}
	if operations := state.ImageOperations(); len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
}

// TestColorImageOperatorPlanar12BitProcedureEOFPreservesCommonCompleteRows
// verifies planar colorimage keeps rows complete in every component plane
// when one procedure ends after returning a fragment of the next row.
func TestColorImageOperatorPlanar12BitProcedureEOFPreservesCommonCompleteRows(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// Each 1-pixel 12-bit component row is two bytes. Red supplies one
	// complete row plus one byte of the next row, then explicitly signals EOF.
	// Green and blue contain both rows; only their common complete row may draw.
	source := "/redChunks [ <12> <30> <56> <> ] def /redIndex 0 def " +
		"1 2 12 [1 0 0 1 0 0] " +
		"{ redChunks redIndex get /redIndex redIndex 1 add def } " +
		"<45607890> <7890abcd> true 3 colorimage"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute planar 12-bit colorimage with truncated red plane: %v", err)
	}

	want := []color.RGBA{{R: 18, G: 69, B: 120, A: 255}, {A: 0}}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Errorf("pixel (0,%d) = %+v; want %+v", y, got, expected)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d; want 0", context.OperandStack.Len())
	}
	if operations := state.ImageOperations(); len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
}


// TestImageOperatorCMYK12BitProcedureEOFPreservesCompleteMultiPixelRows
// verifies a four-component 12-bit ImageType 1 source paints complete rows
// and leaves a truncated trailing row transparent.
func TestImageOperatorCMYK12BitProcedureEOFPreservesCompleteMultiPixelRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	// Two 12-bit CMYK pixels occupy twelve bytes per row. Supply one full
	// row, then only two bytes of the next row before signaling EOF.
	source := []byte(`/chunks [ <000000000000000000000000> <ffff> <> ] def
/index 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ColorSpace /DeviceCMYK put
dup /ImageMatrix [1 0 0 1 0 0] put
dup /DataSource { chunks index get /index index 1 add def } put image`)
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
		t.Fatalf("execute partial 12-bit CMYK image: %v", err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for label, pixels := range map[string]*image.RGBA{
		"surface": surface.RGBA(),
		"snapshot": operations[0].Pixels,
	} {
		for x := 0; x < 2; x++ {
			if got := pixels.RGBAAt(x, 0).A; got != 255 {
				t.Errorf("%s complete-row pixel (%d,0) alpha = %d; want 255", label, x, got)
			}
			if got := pixels.RGBAAt(x, 1).A; got != 0 {
				t.Errorf("%s incomplete-row pixel (%d,1) alpha = %d; want 0", label, x, got)
			}
		}
	}
}

// TestDeviceNImageProcedurePartial12BitEOFPreservesCompleteMultiPixelRows
// verifies packed DeviceN samples retain both pixels in a complete row while
// discarding all pixels from a truncated second row.
func TestDeviceNImageProcedurePartial12BitEOFPreservesCompleteMultiPixelRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/chunks [ <000fff800000> <ffff> <> ] def
/index 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /Decode [0 1 0 0.5] put
dup /DataSource { chunks index get /index index 1 add def } put image`)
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
		t.Fatalf("execute partial 12-bit DeviceN image: %v", err)
	}
	if got := ctx.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for label, pixels := range map[string]*image.RGBA{
		"surface": surface.RGBA(),
		"snapshot": operations[0].Pixels,
	} {
		for x := 0; x < 2; x++ {
			if got := pixels.RGBAAt(x, 0).A; got != 255 {
				t.Errorf("%s complete-row pixel (%d,0) alpha = %d; want 255", label, x, got)
			}
			if got := pixels.RGBAAt(x, 1).A; got != 0 {
				t.Errorf("%s incomplete-row pixel (%d,1) alpha = %d; want 0", label, x, got)
			}
		}
	}
}


func TestImageDictionaryMultipleDataSourcesRejectsMalformedSources(t *testing.T) {
	tests := []struct {
		name string
		colorSpace string
		fields string
		wantErr error
	}{
		{name: "non-array source", colorSpace: "/DeviceRGB", fields: "dup /DataSource <000000> put", wantErr: ErrTypeCheck},
		{name: "too few component sources", colorSpace: "/DeviceRGB", fields: "dup /DataSource [<00> <00>] put", wantErr: ErrRangeCheck},
		{name: "too many component sources", colorSpace: "/DeviceRGB", fields: "dup /DataSource [<00> <00> <00> <00>] put", wantErr: ErrRangeCheck},
		{name: "non-string non-procedure component", colorSpace: "/DeviceRGB", fields: "dup /DataSource [<00> 1 <00>] put", wantErr: ErrTypeCheck},
		{name: "unsupported grayscale color space", colorSpace: "/DeviceGray", fields: "dup /DataSource [<00> <00> <00>] put", wantErr: ErrRangeCheck},
		{name: "multiple data sources is not boolean", colorSpace: "/DeviceRGB", fields: "dup /MultipleDataSources 1 put dup /DataSource [<00> <00> <00>] put", wantErr: ErrTypeCheck},
		{name: "short component string", colorSpace: "/DeviceRGB", fields: "dup /DataSource [<> <00> <00>] put", wantErr: ErrRangeCheck},
		{name: "non-executable component procedure", colorSpace: "/DeviceRGB", fields: "dup /DataSource [<00> { <00> } <00>] put dup /DataSource get 1 { <00> } noaccess put", wantErr: ErrInvalidAccess},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := "12 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
				"dup /ColorSpace " + test.colorSpace + " put dup /MultipleDataSources true put " +
				test.fields + " image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatalf("ParseSource: %v", err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatalf("Convert: %v", err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); !errors.Is(err, test.wantErr) {
				t.Fatalf("Execute error = %v; want %v", err, test.wantErr)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Fatalf("invalid source recorded %d image operations", len(operations))
			}
		})
	}
}


func TestImageDictionaryMultipleDataSourcesPreservesDecodeAndInterpolate(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`12 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /Interpolate true put dup /Decode [1 0 0 1 0 1] put
dup /DataSource [<00> { <80> } <ff>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}
	want := color.RGBA{R: 255, G: 128, B: 255, A: 255}
	if got := surface.RGBA().RGBAAt(0, 0); got != want {
		t.Fatalf("surface pixel = %+v; want %+v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("image operation Interpolate = false; want true")
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got != want {
		t.Fatalf("snapshot pixel = %+v; want %+v", got, want)
	}
}

func TestImageDictionaryMultipleDataSourcesAssemblesSplit12BitProcedureChunks(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/redChunks [<12> <3456>] def /redIndex 0 def
/greenChunks [<78> <9abc>] def /greenIndex 0 def
/blueChunks [<de> <f012>] def /blueIndex 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [
	{ redChunks redIndex get /redIndex redIndex 1 add def }
	{ greenChunks greenIndex get /greenIndex greenIndex 1 add def }
	{ blueChunks blueIndex get /blueIndex blueIndex 1 add def }
] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute split 12-bit planar procedures: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 18, G: 120, B: 222, A: 255},
		{R: 69, G: 171, B: 1, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
}

func TestImageDictionaryMultipleDataSourcesDiscardsAsymmetricPartialRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/redChunks [<000555> <aaafff>] def /redIndex 0 def
/greenChunks [<550aaa> <00>] def /greenIndex 0 def
/blueChunks [<fff000> <123456>] def /blueIndex 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [
	{ redChunks redIndex get /redIndex redIndex 1 add def }
	{ greenIndex 2 lt { greenChunks greenIndex get /greenIndex greenIndex 1 add def } { <> } ifelse }
	{ blueChunks blueIndex get /blueIndex blueIndex 1 add def }
] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute asymmetric 12-bit planar EOF: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 0, G: 85, B: 255, A: 255},
		{R: 85, G: 170, B: 0, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
		if got := surface.RGBA().RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("surface pixel (%d,1) = %+v; want transparent", x, got)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	if got := operations[0].Pixels.Bounds().Dy(); got != 2 {
		t.Fatalf("snapshot height = %d; want original image height 2", got)
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
		if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("snapshot pixel (%d,1) = %+v; want transparent", x, got)
		}
	}
}

func TestImageDictionaryMultipleDataSourcesEOFBeforeFirstCompleteRow(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<000555aaafff> { <> } <fff000123456>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute planar EOF before first complete row: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("surface pixel (%d,%d) = %+v; want transparent", x, y, got)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one transparent snapshot", operations)
	}
	if got := operations[0].Pixels.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("snapshot size = %v; want 2x2", got)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := operations[0].Pixels.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("snapshot pixel (%d,%d) = %+v; want transparent", x, y, got)
			}
		}
	}
}

func TestImageDictionaryMultipleDataSourcesRunsAllProcedurePlanesIndependently(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/redChunks [<10> <20>] def /redIndex 0 def
/greenChunks [<30> <40>] def /greenIndex 0 def
/blueChunks [<50> <60>] def /blueIndex 0 def
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [
	{ redChunks redIndex get /redIndex redIndex 1 add def }
	{ greenChunks greenIndex get /greenIndex greenIndex 1 add def }
	{ blueChunks blueIndex get /blueIndex blueIndex 1 add def }
] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute all-procedure planar image: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 0x10, G: 0x30, B: 0x50, A: 255},
		{R: 0x20, G: 0x40, B: 0x60, A: 255},
	}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Errorf("surface pixel (0,%d) = %+v; want %+v", y, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for y, expected := range want {
		if got := operations[0].Pixels.RGBAAt(0, y); got != expected {
			t.Errorf("snapshot pixel (0,%d) = %+v; want %+v", y, got, expected)
		}
	}
}


func TestImageDictionaryValidatesExplicitDeviceNColorSpaceDescriptor(t *testing.T) {
	validPrefix := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace "
	dictionary := func(descriptor string) string {
		return "7 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace " + descriptor + " put dup /DataSource <40c0> put image"
	}
	tests := []struct {
		name string
		descriptor string
		want error
	}{
		{name: "reversed colorants", descriptor: "[/DeviceN [/Blue /Orange] /DeviceRGB { exch pop 0 exch 0 }]", want: ErrRangeCheck},
		{name: "non-name colorant", descriptor: "[/DeviceN [1 /Blue] /DeviceRGB { exch pop 0 exch 0 }]", want: ErrTypeCheck},
		{name: "different alternate space", descriptor: "[/DeviceN [/Orange /Blue] /DeviceGray { exch pop 0 }]", want: ErrRangeCheck},
		{name: "non-name alternate space", descriptor: "[/DeviceN [/Orange /Blue] 42 { exch pop 0 exch 0 }]", want: ErrTypeCheck},
		{name: "different tint transform", descriptor: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0.5 }]", want: ErrRangeCheck},
		{name: "non-procedure tint transform", descriptor: "[/DeviceN [/Orange /Blue] /DeviceRGB 42]", want: ErrTypeCheck},
		{name: "wrong descriptor arity", descriptor: "[/DeviceN [/Orange /Blue] /DeviceRGB]", want: ErrRangeCheck},
		{name: "unsupported tint operator", descriptor: "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch foo }]", want: ErrRangeCheck},
		{name: "oversized tint program", descriptor: "[/DeviceN [/Orange /Blue] /DeviceRGB { " + strings.Repeat("1 ", separationTintProcedureStepLimit+1) + " }]", want: ErrExecutionLimit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			source := validPrefix + dictionary(test.descriptor)
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 512)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if !errors.Is(err, test.want) {
				t.Fatalf("image with %s error = %v; want %v", test.name, err, test.want)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid descriptor recorded %d image operations; want 0", got)
			}
		})
	}
}


func TestImageDictionaryValidatesDecodeAndInterpolate(t *testing.T) {
	validPrefix := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace "
	tests := []struct {
		name string
		entry string
		dataSource string
		want error
	}{
		{name: "decode is not an array", entry: "/Decode 1", want: ErrTypeCheck},
		{name: "decode has wrong component count", entry: "/Decode [0 1 0]", want: ErrRangeCheck},
		{name: "decode contains a non-number", entry: "/Decode [0 1 /bad 1]", want: ErrTypeCheck},
		{name: "interpolate is not a boolean", entry: "/Interpolate 1", want: ErrTypeCheck},
		{name: "data source is not a string or procedure", dataSource: "42", want: ErrTypeCheck},
		{name: "data source string is too short", dataSource: "<40>", want: ErrRangeCheck},
		{name: "data source string is not readable", dataSource: "<40c0> noaccess", want: ErrInvalidAccess},
		{name: "data source procedure is not executable", dataSource: "{} noaccess", want: ErrInvalidAccess},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			ctx, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			sourceData := test.dataSource
			if sourceData == "" { sourceData = "<40c0>" }
			source := validPrefix + "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put dup /DataSource " + sourceData + " put "
			if test.entry != "" {
				source += "dup " + test.entry + " put "
			}
			source += "image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 512)
			if err != nil { t.Fatal(err) }
			err = interpreter.Execute(program)
			if !errors.Is(err, test.want) {
				t.Fatalf("image with %s error = %v; want %v", test.name, err, test.want)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid image dictionary recorded %d image operations; want 0", got)
			}
			if got := ctx.OperandStack.Len(); got != 1 {
				t.Fatalf("operand stack depth after rejected image dictionary = %d; want original dictionary preserved (1)", got)
			}
		})
	}
}



func TestImageDictionaryMultipleDataSourcesMixesStringAndProcedurePlanes(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<10> { <30> } <50>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute mixed string/procedure planar image: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := color.RGBA{R: 0x10, G: 0x30, B: 0x50, A: 255}
	if got := surface.RGBA().RGBAAt(0, 0); got != want {
		t.Fatalf("surface pixel = %+v; want %+v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got != want {
		t.Fatalf("snapshot pixel = %+v; want %+v", got, want)
	}
}


func TestImageDictionaryMultipleDataSourcesMixesSplit12BitProcedurePlaneWithStringPlanes(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/greenChunks [<30> <0400>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<100200> { greenChunks greenIndex get /greenIndex greenIndex 1 add def } <500600>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute mixed 12-bit planar image with split procedure chunks: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 16, G: 48, B: 80, A: 255},
		{R: 32, G: 64, B: 96, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
}


func TestImageDictionaryMultipleDataSourcesInterleavesMixedOneBitPlanesAcrossByteBoundary(t *testing.T) {
	surface, err := raster.NewSurface(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/greenChunks [<60>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 1 put
dup /BitsPerComponent 1 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<a0> { greenChunks greenIndex get /greenIndex greenIndex 1 add def } <c0>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute mixed one-bit planar image: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 255, G: 0, B: 255, A: 255},
		{R: 0, G: 255, B: 255, A: 255},
		{R: 255, G: 255, B: 0, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}
}


func TestImageDictionaryMultipleDataSourcesInterleavesMixedTwoAndFourBitPlanes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []color.RGBA
	}{
		{
			name: "two-bit samples",
			source: `/greenChunks [<e4>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 1 put
dup /BitsPerComponent 2 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<18> { greenChunks greenIndex get /greenIndex greenIndex 1 add def } <4c>] put image`,
			want: []color.RGBA{
				{R: 0, G: 255, B: 85, A: 255},
				{R: 85, G: 170, B: 0, A: 255},
				{R: 170, G: 85, B: 255, A: 255},
			},
		},
		{
			name: "four-bit samples",
			source: `/greenChunks [<4560>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 1 put
dup /BitsPerComponent 4 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<1230> { greenChunks greenIndex get /greenIndex greenIndex 1 add def } <7890>] put image`,
			want: []color.RGBA{
				{R: 17, G: 68, B: 119, A: 255},
				{R: 34, G: 85, B: 136, A: 255},
				{R: 51, G: 102, B: 153, A: 255},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(3, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := graphics.NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(64, 16, 512)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.AttachGraphicsState(state); err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatalf("ParseSource: %v", err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("Execute mixed low-bit-depth planar image: %v", err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
			for x, expected := range test.want {
				if got := surface.RGBA().RGBAAt(x, 0); got != expected {
					t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
				}
			}
			operations := state.ImageOperations()
			if len(operations) != 1 || operations[0].Pixels == nil {
				t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
			}
			for x, expected := range test.want {
				if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
					t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
				}
			}
		})
	}
}


func TestImageDictionaryMultipleDataSourcesSplitsEightBitProcedurePlaneAcrossRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/greenChunks [<10> <2030> <40>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 2] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<10203040> { greenChunks greenIndex get /greenIndex greenIndex 1 add def } <50607080>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute multi-row mixed 8-bit planar image: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := [][]color.RGBA{
		{{R: 16, G: 16, B: 80, A: 255}, {R: 32, G: 32, B: 96, A: 255}},
		{{R: 48, G: 48, B: 112, A: 255}, {R: 64, G: 64, B: 128, A: 255}},
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one decoded snapshot", operations)
	}
	for y := range want {
		for x, expected := range want[y] {
			if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
				t.Errorf("snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
}


func TestImageDictionaryMultipleDataSourcesEightBitEOFDiscardsPartialSecondRow(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(64, 16, 512)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}

	source := []byte(`/greenChunks [<10> <2030>] def /greenIndex 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [<10203040> { greenIndex 2 lt { greenChunks greenIndex get /greenIndex greenIndex 1 add def } { <> } ifelse } <50607080>] put image`)
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute 8-bit planar image with partial second row: %v", err)
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand stack depth = %d; want 0", got)
	}

	want := []color.RGBA{
		{R: 0x10, G: 0x10, B: 0x50, A: 255},
		{R: 0x20, G: 0x20, B: 0x60, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("surface pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
		for y := 1; y < 2; y++ {
			if got := surface.RGBA().RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("surface pixel (%d,%d) = %+v; want transparent", x, y, got)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("image operations = %+v; want one partial decoded snapshot", operations)
	}
	if got := operations[0].Pixels.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("snapshot size = %v; want 2x2", got)
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("snapshot pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
		if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("snapshot pixel (%d,1) = %+v; want transparent", x, got)
		}
	}
}

func TestImageDictionaryMultipleDataSourcesValidatesComponentSourcesBeforeScheduling(t *testing.T) {
	tests := []struct {
		name       string
		setup      string
		components string
		want       error
	}{
		{
			name:       "component string is not readable",
			setup:      "/sources [<10> <20> <30>] def sources 0 get noaccess pop ",
			components: "sources",
			want:       ErrInvalidAccess,
		},
		{
			name:       "component string is too short",
			components: "[<> <20> <30>]",
			want:       ErrRangeCheck,
		},
		{
			name:       "component procedure is not executable",
			setup:      "/sources [{ 16 } <20> <30>] def sources 0 get noaccess pop ",
			components: "sources",
			want:       ErrInvalidAccess,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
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
			source := test.setup + "8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
				"dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put " +
				"dup /DataSource " + test.components + " put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 512)
			if err != nil {
				t.Fatal(err)
			}
			err = interpreter.Execute(program)
			if !errors.Is(err, test.want) {
				t.Fatalf("image with %s error = %v; want %v", test.name, err, test.want)
			}
			if got := ctx.OperandStack.Len(); got != 1 {
				t.Fatalf("operand stack depth after rejected multiple-source image = %d; want original dictionary preserved (1)", got)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid component sources recorded %d image operations; want 0", got)
			}
		})
	}
}


func TestImageDictionaryProcedureInterpolateChangesRasterSamples(t *testing.T) {
	tests := []struct {
		name string
		interpolate bool
		want []uint8
	}{
		{name: "nearest neighbor", interpolate: false, want: []uint8{0, 0, 255, 255}},
		{name: "bilinear", interpolate: true, want: []uint8{0, 64, 191, 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(4, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(32, 8, 256)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			interpolate := "false"
			if test.interpolate { interpolate = "true" }
			source := "9 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put " +
				"dup /BitsPerComponent 8 put dup /ImageMatrix [0.5 0 0 1 0 0] put " +
				"dup /ColorSpace /DeviceGray put dup /Interpolate " + interpolate +
				" put dup /DataSource { <00ff> } put image"
			parsed, err := parser.ParseSource([]byte(source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil { t.Fatalf("Execute: %v", err) }
			for x, want := range test.want {
				if got := surface.RGBA().RGBAAt(x, 0); got.R != want || got.A != 255 {
					t.Errorf("pixel %d = %+v; want gray=%d alpha=255", x, got, want)
				}
			}
			operations := state.ImageOperations()
			if len(operations) != 1 || operations[0].Interpolate != test.interpolate {
				t.Fatalf("image operation snapshots = %#v; want Interpolate=%t", operations, test.interpolate)
			}
		})
	}
}


func TestImageDictionaryRejectsInaccessibleSeparationTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	source := "/tint { dup dup } def /restrictedTint /tint load noaccess def " +
		"/imageCS 4 array def imageCS 0 /Separation put imageCS 1 /Orange put " +
		"imageCS 2 /DeviceRGB put imageCS 3 /restrictedTint load put " +
		"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace imageCS put dup /DataSource <80> put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrInvalidAccess) {
		t.Fatalf("Execute() error = %v; want %v", err, ErrInvalidAccess)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d; want original image dictionary preserved", got)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for inaccessible TintTransform", got)
	}
}


func TestImageDictionaryRejectsInaccessibleDeviceNTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(64, 16, 4096)
	if err != nil { t.Fatal(err) }
	if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	source := "[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace " +
		"/tint { exch pop 0 exch 0 } def /restrictedTint /tint load noaccess def " +
		"/imageCS 4 array def imageCS 0 /DeviceN put imageCS 1 [/Orange /Blue] put " +
		"imageCS 2 /DeviceRGB put imageCS 3 /restrictedTint load put " +
		"8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put " +
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put " +
		"dup /ColorSpace imageCS put dup /DataSource <80c0> put image"
	parsed, err := parser.ParseSource([]byte(source))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); !errors.Is(err, ErrInvalidAccess) {
		t.Fatalf("Execute() error = %v; want %v", err, ErrInvalidAccess)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d; want original image dictionary preserved", got)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 for inaccessible TintTransform", got)
	}
}

func TestImageDictionaryAcceptsExecuteOnlyTintTransforms(t *testing.T) {
	tests := []struct {
		name, source string
	}{
		{
			name: "Separation",
			source: `/tint { dup dup } def /restrictedTint /tint load executeonly def
				/imageCS 4 array def imageCS 0 /Separation put imageCS 1 /Orange put
				imageCS 2 /DeviceRGB put imageCS 3 /restrictedTint load put
				8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
				dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
				dup /ColorSpace imageCS put dup /DataSource <80> put image`,
		},
		{
			name: "DeviceN",
			source: `[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
				/tint { exch pop 0 exch 0 } def /restrictedTint /tint load executeonly def
				/imageCS 4 array def imageCS 0 /DeviceN put imageCS 1 [/Orange /Blue] put
				imageCS 2 /DeviceRGB put imageCS 3 /restrictedTint load put
				8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
				dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
				dup /ColorSpace imageCS put dup /DataSource <80c0> put image`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := graphics.NewState(surface)
			if err != nil { t.Fatal(err) }
			context, err := NewExecutionContext(64, 16, 4096)
			if err != nil { t.Fatal(err) }
			if err := context.AttachGraphicsState(state); err != nil { t.Fatal(err) }
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil { t.Fatal(err) }
			program, err := object.Convert(parsed)
			if err != nil { t.Fatal(err) }
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 256)
			if err != nil { t.Fatal(err) }
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute image with execute-only TintTransform: %v", err)
			}
			if got := context.OperandStack.Len(); got != 0 {
				t.Fatalf("operand stack depth = %d; want 0", got)
			}
			if got := len(state.ImageOperations()); got != 1 {
				t.Fatalf("image operations = %d; want 1", got)
			}
		})
	}
}

func TestGraphicsOperatorRelativeLineTo(t *testing.T) {
	surface, err := raster.NewSurface(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := graphics.NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(16, 8, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetCTM(graphics.Matrix{A: 2, D: 3, TX: 10, TY: 20}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.AttachGraphicsState(state); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parser.ParseSource([]byte("newpath 1 2 moveto 4 5 rlineto currentpoint"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute rlineto program: %v", err)
	}
	if got := ctx.OperandStack.Len(); got != 2 {
		t.Fatalf("operand stack depth = %d; want currentpoint pair", got)
	}
	x, _ := ctx.OperandStack.Peek(1)
	y, _ := ctx.OperandStack.Peek(0)
	// currentpoint is specified in user space, even though the stored path
	// geometry is transformed into device space by the CTM.
	if x.Value != float64(5) || y.Value != float64(7) {
		t.Fatalf("currentpoint after transformed rlineto = (%v,%v); want user-space (5,7)", x.Value, y.Value)
	}
	path := state.Path()
	if len(path) != 1 || len(path[0].Segments) != 1 || path[0].Segments[0].Command != graphics.PathSegmentLine {
		t.Fatalf("path after rlineto = %+v; want one native line segment", path)
	}
	if got, want := path[0].Segments[0].End, (graphics.Point{X: 20, Y: 41}); got != want {
		t.Fatalf("device-space rlineto endpoint = %+v; want %+v", got, want)
	}
}

func TestGraphicsOperatorRelativeCurveTo(t *testing.T) {
	surface, err := raster.NewSurface(64, 64)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(graphics.Matrix{A: 2, D: 3, TX: 10, TY: 20}); err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(16, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("newpath 1 2 moveto 2 2 3 4 5 6 rcurveto currentpoint"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute rcurveto program: %v", err) }
	if got := ctx.OperandStack.Len(); got != 2 { t.Fatalf("operand stack depth = %d; want currentpoint pair", got) }
	x, _ := ctx.OperandStack.Peek(1)
	y, _ := ctx.OperandStack.Peek(0)
	if x.Value != float64(6) || y.Value != float64(8) {
		t.Fatalf("currentpoint after transformed rcurveto = (%v,%v); want user-space (6,8)", x.Value, y.Value)
	}
	path := state.Path()
	if len(path) != 1 || len(path[0].Segments) != 1 || path[0].Segments[0].Command != graphics.PathSegmentCubic {
		t.Fatalf("path after rcurveto = %+v; want one native cubic segment", path)
	}
}

func TestGraphicsOperatorRelativeCurveToPreservesOperandsOnError(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil { t.Fatal(err) }
	for i := 1; i <= 6; i++ {
		if err := ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(i)}); err != nil { t.Fatal(err) }
	}
	if err := registry.Execute("rcurveto", ctx); err == nil {
		t.Fatal("rcurveto without graphics state succeeded")
	}
	if got := ctx.OperandStack.Len(); got != 6 { t.Fatalf("operand stack depth after failed rcurveto = %d; want 6", got) }
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	if err := registry.Execute("rcurveto", ctx); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("rcurveto without current point = %v; want nocurrentpoint", err)
	}
	if got := ctx.OperandStack.Len(); got != 6 { t.Fatalf("operand stack depth after nocurrentpoint = %d; want 6", got) }
}

func TestGraphicsOperatorRelativeMoveTo(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetCTM(graphics.Matrix{A: 2, D: 3, TX: 10, TY: 20}); err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(16, 8, 256)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(ctx, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	parsed, err := parser.ParseSource([]byte("newpath 1 2 moveto 4 5 rmoveto currentpoint"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute rmoveto program: %v", err) }
	if got := ctx.OperandStack.Len(); got != 2 { t.Fatalf("operand stack depth = %d; want currentpoint pair", got) }
	x, _ := ctx.OperandStack.Peek(1)
	y, _ := ctx.OperandStack.Peek(0)
	if x.Value != float64(5) || y.Value != float64(7) {
		t.Fatalf("currentpoint after transformed rmoveto = (%v,%v); want user-space (5,7)", x.Value, y.Value)
	}
	path := state.Path()
	if len(path) != 2 || len(path[0].Points) != 1 || len(path[1].Points) != 1 {
		t.Fatalf("path after rmoveto = %+v; want two one-point subpaths", path)
	}
	if got, want := path[1].Points[0], (graphics.Point{X: 20, Y: 41}); got != want {
		t.Fatalf("device-space rmoveto point = %+v; want %+v", got, want)
	}
}

func TestGraphicsOperatorRelativeMoveToPreservesOperandsOnError(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil { t.Fatal(err) }
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	} {
		if err := ctx.OperandStack.Push(value); err != nil { t.Fatal(err) }
	}
	if err := registry.Execute("rmoveto", ctx); err == nil {
		t.Fatal("rmoveto without graphics state succeeded")
	}
	if got := ctx.OperandStack.Len(); got != 2 {
		t.Fatalf("operand stack depth after failed rmoveto = %d; want 2", got)
	}
	surface, err := raster.NewSurface(8, 8)
	if err != nil { t.Fatal(err) }
	state, err := graphics.NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := ctx.AttachGraphicsState(state); err != nil { t.Fatal(err) }
	if err := registry.Execute("rmoveto", ctx); !errors.Is(err, ErrNoCurrentPoint) {
		t.Fatalf("rmoveto without current point = %v; want nocurrentpoint", err)
	}
	if got := ctx.OperandStack.Len(); got != 2 {
		t.Fatalf("operand stack depth after nocurrentpoint = %d; want 2", got)
	}
}

func TestGraphicsOperatorRelativeLineToPreservesOperandsOnError(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	} {
		if err := ctx.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("rlineto", ctx); err == nil {
		t.Fatal("rlineto without graphics state succeeded")
	}
	if got := ctx.OperandStack.Len(); got != 2 {
		t.Fatalf("operand stack depth after failed rlineto = %d; want 2", got)
	}
}
