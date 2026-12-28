package render

import (
	"context"
	"testing"
)

func TestPDFDeviceNColorSpaceDefinition(t *testing.T) {
	tests := []struct {
		name string
		input string
		wantColorants int
		wantErr bool
	}{
		{name: "two colorants", input: "[/DeviceN [/Cyan /Magenta] /DeviceRGB 12 0 R]", wantColorants: 2},
		{name: "maximum colorants", input: "[/DeviceN [/C1 /C2 /C3 /C4 /C5 /C6 /C7 /C8 /C9 /C10 /C11 /C12 /C13 /C14 /C15 /C16] /DeviceCMYK 12 0 R]", wantColorants: 16},
		{name: "duplicate colorant", input: "[/DeviceN [/Cyan /Cyan] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "empty colorant list", input: "[/DeviceN [] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "too many colorants", input: "[/DeviceN [/C1 /C2 /C3 /C4 /C5 /C6 /C7 /C8 /C9 /C10 /C11 /C12 /C13 /C14 /C15 /C16 /C17] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "unsupported alternate", input: "[/DeviceN [/Cyan] /Lab 12 0 R]", wantErr: true},
		{name: "missing tint function", input: "[/DeviceN [/Cyan] /DeviceRGB]", wantErr: true},
		{name: "nonzero generation", input: "[/DeviceN [/Cyan] /DeviceRGB 12 1 R]", wantErr: true},
		{name: "attributes dictionary not yet supported", input: "[/DeviceN [/Cyan] /DeviceRGB 12 0 R << >>]", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition, end, err := parsePDFColorSpaceArrayDefinitionContext(context.Background(), []byte(test.input), 0)
			if (err != nil) != test.wantErr {
				t.Fatalf("parse error=%v wantErr=%t", err, test.wantErr)
			}
			if test.wantErr { return }
			if end != len(test.input) || definition.kind != "/DeviceN" || definition.components != test.wantColorants || len(definition.colorants) != test.wantColorants || definition.alternateComponents != 3 && test.wantColorants == 2 {
				t.Fatalf("unexpected DeviceN definition: %#v end=%d", definition, end)
			}
		})
	}
}

func TestPDFDeviceNResourceTintFunctionInputArity(t *testing.T) {
	function := []byte("<< /FunctionType 0 /Domain [0 1 0 1] /Size [2 2] /BitsPerSample 8 /Range [0 1] /Length 4 >>\nstream\n\x00\x40\x80\xff\nendstream")
	resolve := func(number, generation int) ([]byte, error) {
		if number != 12 || generation != 0 { return nil, ErrInvalidOptions }
		return function, nil
	}
	aliases, definitions, err := parsePDFColorSpaceResourceDefinitionsWithResolverContext(context.Background(), []byte("/Spot [/DeviceN [/Cyan /Magenta] /DeviceGray 20 0 R]"), func(number, generation int) ([]byte, error) {
		if number == 20 && generation == 0 { return []byte("[/DeviceN [/Cyan /Magenta] /DeviceGray 12 0 R]"), nil }
		return nil, ErrInvalidOptions
	})
	if err != nil { t.Fatalf("resource parse error: %v", err) }
	definition := definitions["Spot"]
	if aliases["Spot"] != "/DeviceN" || definition.components != 2 || definition.alternateComponents != 1 || definition.functionObject != 12 {
		t.Fatalf("unexpected resource definition: %#v aliases=%v", definition, aliases)
	}
	if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, definition.alternateComponents, resolve, definition.components); err != nil {
		t.Fatalf("two-input sampled tint function rejected: %v", err)
	}
	if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, definition.alternateComponents, resolve, 1); err == nil {
		t.Fatal("one-input validation unexpectedly accepted a two-dimensional function")
	}
	if err := validatePDFSeparationTintFunctionObjectContext(context.Background(), []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), 1, 2); err == nil {
		t.Fatal("DeviceN accepted an exponential function whose input arity is not supported")
	}
}
