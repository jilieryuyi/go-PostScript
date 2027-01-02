package vm

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"errors"
	"io"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestFilterOperatorASCII85DecodePreservesFollowingPostScript(t *testing.T) {
	plain := []byte("image-data")
	encoded := make([]byte, ascii85.MaxEncodedLen(len(plain)))
	n := ascii85.Encode(encoded, plain)
	source := bytes.NewBuffer(append(append([]byte(nil), encoded[:n]...), []byte("~>/next")...))
	file, err := object.NewFile(source, nil, nil, object.FileReadOnly)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil { t.Fatal(err) }
	_ = ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "ASCII85Decode"})
	if err := operatorFilter(ctx); err != nil { t.Fatalf("filter: %v", err) }
	value, _ := ctx.OperandStack.Peek(0)
	filtered := value.Value.(*object.File)
	got, err := io.ReadAll(filtered)
	if err != nil { t.Fatalf("ReadAll: %v", err) }
	if !bytes.Equal(got, plain) { t.Fatalf("decoded %q, want %q", got, plain) }
	if remaining := source.String(); remaining != "/next" { t.Fatalf("source remainder %q, want /next", remaining) }
	if err := filtered.Close(); err != nil { t.Fatal(err) }
	if !file.CanRead() { t.Fatal("closing filter closed its caller-owned source") }
}

func TestFilterOperatorFlateDecodeChainsAfterASCII85(t *testing.T) {
	plain := []byte("streamed flate image payload")
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil { t.Fatal(err) }
	if err := zw.Close(); err != nil { t.Fatal(err) }
	encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
	n := ascii85.Encode(encoded, compressed.Bytes())
	source := bytes.NewBuffer(append(append([]byte(nil), encoded[:n]...), []byte("~>/tail")...))
	current, err := object.NewFile(source, nil, nil, object.FileReadOnly)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil { t.Fatal(err) }
	_ = ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: current})
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "ASCII85Decode"})
	if err := operatorFilter(ctx); err != nil { t.Fatal(err) }
	asciiValue, _ := ctx.OperandStack.Peek(0)
	asciiFile := asciiValue.Value.(*object.File)
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "FlateDecode"})
	if err := operatorFilter(ctx); err != nil { t.Fatal(err) }
	flateValue, _ := ctx.OperandStack.Peek(0)
	filtered := flateValue.Value.(*object.File)
	got, err := io.ReadAll(filtered)
	if err != nil { t.Fatalf("ReadAll: %v", err) }
	if !bytes.Equal(got, plain) { t.Fatalf("decoded %q, want %q", got, plain) }
	if remaining := source.String(); remaining != "/tail" { t.Fatalf("source remainder %q, want /tail", remaining) }
	if err := filtered.Close(); err != nil { t.Fatal(err) }
	if asciiFile.IsClosed() { t.Fatal("closing FlateDecode closed its ASCII85 source file") }
	if err := asciiFile.Close(); err != nil { t.Fatal(err) }
	if !current.CanRead() { t.Fatal("closing chained filters closed currentfile") }
}

func TestFilterOperatorRejectsUnsupportedFilterWithoutConsumingOperands(t *testing.T) {
	file, _ := object.NewFile(bytes.NewBufferString("data"), nil, nil, object.FileReadOnly)
	ctx, _ := NewExecutionContext(4, 4, 32)
	_ = ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "LZWDecode"})
	err := operatorFilter(ctx)
	if !errors.Is(err, ErrUndefinedName) { t.Fatalf("filter error = %v, want undefined filter", err) }
	if ctx.OperandStack.Len() != 2 { t.Fatalf("operand count = %d, want 2", ctx.OperandStack.Len()) }
}

func TestFilterOperatorRequiresReadableFileAndLiteralName(t *testing.T) {
	file, _ := object.NewFile(bytes.NewBufferString("data"), nil, nil, object.FileReadOnly)
	ctx, _ := NewExecutionContext(4, 4, 32)
	_ = ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
	_ = ctx.OperandStack.Push(object.Object{Kind: object.NameKind, Value: "ASCII85Decode"})
	if err := operatorFilter(ctx); !errors.Is(err, ErrTypeCheck) { t.Fatalf("filter name error = %v", err) }
}


func TestFilterOperatorFlateDecodeDefersCurrentFileRead(t *testing.T) {
	plain := []byte("image bytes after cairo_image")
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil { t.Fatal(err) }
	if err := zw.Close(); err != nil { t.Fatal(err) }
	encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
	n := ascii85.Encode(encoded, compressed.Bytes())
	prefix := []byte("cairo_image\n")
	input := append(append(append([]byte(nil), prefix...), encoded[:n]...), []byte("~>/after")...)
	source := bytes.NewBuffer(input)
	current, err := object.NewFile(source, nil, nil, object.FileReadOnly)
	if err != nil { t.Fatal(err) }
	ctx, err := NewExecutionContext(8, 4, 64)
	if err != nil { t.Fatal(err) }
	_ = ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: current})
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "ASCII85Decode"})
	if err := operatorFilter(ctx); err != nil { t.Fatal(err) }
	asciiValue, _ := ctx.OperandStack.Peek(0)
	asciiFile := asciiValue.Value.(*object.File)
	_ = ctx.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "FlateDecode"})
	if err := operatorFilter(ctx); err != nil { t.Fatalf("create lazy FlateDecode: %v", err) }
	flateValue, _ := ctx.OperandStack.Peek(0)
	flateFile := flateValue.Value.(*object.File)
	if _, err := io.ReadFull(source, make([]byte, len(prefix))); err != nil { t.Fatal(err) }
	got, err := io.ReadAll(flateFile)
	if err != nil { t.Fatalf("read deferred FlateDecode: %v", err) }
	if !bytes.Equal(got, plain) { t.Fatalf("decoded = %q, want %q", got, plain) }
	if remaining := source.String(); remaining != "/after" { t.Fatalf("source remainder = %q, want %q", remaining, "/after") }
	_ = flateFile.Close()
	_ = asciiFile.Close()
}

func TestStatusOperatorReportsOpenAndClosedFiles(t *testing.T) {
	file, err := object.NewFile(bytes.NewBufferString("data"), nil, nil, object.FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := NewExecutionContext(4, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file}); err != nil {
		t.Fatal(err)
	}
	if err := operatorStatus(ctx); err != nil {
		t.Fatalf("status open file: %v", err)
	}
	value, err := ctx.OperandStack.Peek(0)
	if err != nil || value.Kind != object.BooleanKind || value.Value != true {
		t.Fatalf("open file status = %#v, %v; want true", value, err)
	}
	if err := ctx.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := operatorStatus(ctx); err != nil {
		t.Fatalf("status closed file: %v", err)
	}
	value, err = ctx.OperandStack.Peek(0)
	if err != nil || value.Kind != object.BooleanKind || value.Value != false {
		t.Fatalf("closed file status = %#v, %v; want false", value, err)
	}
}

func TestStatusOperatorRejectsNonFileWithoutConsumingOperand(t *testing.T) {
	ctx, err := NewExecutionContext(4, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := operatorStatus(ctx); err == nil {
		t.Fatal("status accepted a non-file operand")
	}
	if ctx.OperandStack.Len() != 1 {
		t.Fatalf("operand count = %d, want 1", ctx.OperandStack.Len())
	}
}
