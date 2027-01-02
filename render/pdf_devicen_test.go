package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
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
		{name: "repeated None colorant", input: "[/DeviceN [/None /None /Cyan] /DeviceRGB 12 0 R]", wantColorants: 3},
		{name: "None colorant mixed with ordinary colorant", input: "[/DeviceN [/None /Magenta] /DeviceRGB 12 0 R]", wantColorants: 2},
		{name: "All special colorant is forbidden", input: "[/DeviceN [/All /Cyan] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "empty colorant list", input: "[/DeviceN [] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "too many colorants", input: "[/DeviceN [/C1 /C2 /C3 /C4 /C5 /C6 /C7 /C8 /C9 /C10 /C11 /C12 /C13 /C14 /C15 /C16 /C17] /DeviceRGB 12 0 R]", wantErr: true},
		{name: "unsupported alternate", input: "[/DeviceN [/Cyan] /Lab 12 0 R]", wantErr: true},
		{name: "missing tint function", input: "[/DeviceN [/Cyan] /DeviceRGB]", wantErr: true},
		{name: "nonzero generation", input: "[/DeviceN [/Cyan] /DeviceRGB 12 1 R]", wantErr: true},
		{name: "attributes dictionary with DeviceN subtype", input: "[/DeviceN [/Cyan] /DeviceRGB 12 0 R << /Subtype /DeviceN >>]", wantColorants: 1},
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
	aliases, definitions, err := parsePDFColorSpaceResourceDefinitionsWithResolverContext(context.Background(), []byte("/Spot [/DeviceN [/Cyan /Magenta] /DeviceGray 12 0 R]"), nil)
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



func TestPDFDeviceNNoneColorantsPreserveTintInputArity(t *testing.T) {
	// /None occupies a tint-transform input position even though it does not
	// identify a printable colorant. Do not collapse these entries when
	// validating the sampled function's multidimensional input domain.
	function := []byte("<< /FunctionType 0 /Domain [0 1 0 1 0 1] /Size [2 2 2] /BitsPerSample 8 /Range [0 1] /Length 8 >>\nstream\n\x00\x20\x40\x60\x80\xa0\xc0\xff\nendstream")
	resolve := func(number, generation int) ([]byte, error) {
		if number != 12 || generation != 0 { return nil, ErrInvalidOptions }
		return function, nil
	}
	aliases, definitions, err := parsePDFColorSpaceResourceDefinitionsWithResolverContext(context.Background(), []byte("/Spot [/DeviceN [/None /None /Cyan] /DeviceGray 12 0 R]"), nil)
	if err != nil { t.Fatalf("parse DeviceN resource: %v", err) }
	definition := definitions["Spot"]
	if aliases["Spot"] != "/DeviceN" || definition.components != 3 || len(definition.colorants) != 3 { t.Fatalf("DeviceN /None entries were not retained as tint inputs: %#v", definition) }
	if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, definition.alternateComponents, resolve, definition.components); err != nil { t.Fatalf("three-input sampled tint function rejected: %v", err) }
	if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, definition.alternateComponents, resolve, definition.components-1); err == nil { t.Fatal("two-input validation unexpectedly accepted a three-input DeviceN function") }
}

func TestPDFDeviceNTintFunctionCannotAliasSoftMaskObject(t *testing.T) {
	pages := []pdfVectorPage{{
		content: []byte("/Im1 Do\n"),
		images: []pdfImageResource{{
			Name: "Im1", Width: 1, Height: 1,
			RGB: []byte{10, 20, 30}, Alpha: []byte{128},
			ColorSpace: graphics.ImageColorSpaceRGB,
		}},
	}}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil { t.Fatalf("build PDF fixture: %v", err) }
	xrefOffset := bytes.Index(pdf, []byte("\nxref\n")) + 1
	if xrefOffset <= 0 { t.Fatal("fixture has no classic xref table") }
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[xrefOffset:]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse xref object count: %v", err)
	}
	offsets := make([]int, objectCount)
	xrefHeaderEnd := bytes.IndexByte(pdf[xrefOffset:], '\n') + xrefOffset + 1
	subsectionEnd := bytes.IndexByte(pdf[xrefHeaderEnd:], '\n') + xrefHeaderEnd
	entryStart := subsectionEnd + 1
	for objectNumber := range offsets {
		lineEnd := bytes.IndexByte(pdf[entryStart:], '\n')
		if lineEnd < 0 { t.Fatalf("xref entry %d is truncated", objectNumber) }
		var generation int
		var status byte
		if _, err := fmt.Sscanf(string(pdf[entryStart:entryStart+lineEnd]), "%d %d %c", &offsets[objectNumber], &generation, &status); err != nil {
			t.Fatalf("parse xref entry %d: %v", objectNumber, err)
		}
		entryStart += lineEnd + 1
	}
	maskReferenceAt := bytes.Index(pdf, []byte("/SMask "))
	if maskReferenceAt < 0 { t.Fatal("fixture has no soft-mask reference") }
	var maskObject int
	if _, err := fmt.Sscanf(string(pdf[maskReferenceAt:]), "/SMask %d 0 R", &maskObject); err != nil {
		t.Fatalf("parse soft-mask object: %v", err)
	}
	pageStart := bytes.Index(pdf, []byte("3 0 obj\n"))
	if pageStart < 0 { t.Fatal("page object 3 is missing") }
	pageEndRelative := bytes.Index(pdf[pageStart:], []byte("endobj"))
	if pageEndRelative < 0 { t.Fatal("page object has no endobj") }
	pageEnd := pageStart + pageEndRelative
	dictionaryEndRelative := bytes.LastIndex(pdf[pageStart:pageEnd], []byte(">>"))
	if dictionaryEndRelative < 0 { t.Fatal("page dictionary has no closing delimiter") }
	insertAt := pageStart + dictionaryEndRelative
	injected := []byte(fmt.Sprintf(" /ColorSpace << /Spot [/DeviceN [/Cyan /Magenta] /DeviceGray %d 0 R] >>", maskObject))
	mutated := make([]byte, 0, len(pdf)+len(injected))
	mutated = append(mutated, pdf[:insertAt]...)
	mutated = append(mutated, injected...)
	mutated = append(mutated, pdf[insertAt:]...)
	shift := len(injected)
	for objectNumber := range offsets {
		if offsets[objectNumber] >= insertAt { offsets[objectNumber] += shift }
	}
	xrefAt := bytes.Index(mutated, []byte("xref\n0 "))
	if xrefAt < 0 { t.Fatal("mutated fixture has no xref table") }
	mutatedXRefHeaderEnd := bytes.IndexByte(mutated[xrefAt:], '\n') + xrefAt + 1
	mutatedSubsectionEnd := bytes.IndexByte(mutated[mutatedXRefHeaderEnd:], '\n') + mutatedXRefHeaderEnd
	mutatedEntryStart := mutatedSubsectionEnd + 1
	for objectNumber := range offsets {
		entryAt := mutatedEntryStart + objectNumber*20
		if entryAt+10 > len(mutated) { t.Fatalf("mutated xref entry %d is truncated", objectNumber) }
		copy(mutated[entryAt:entryAt+10], fmt.Sprintf("%010d", offsets[objectNumber]))
	}
	startXRefMarker := []byte("startxref\n")
	startXRefAt := bytes.Index(mutated, startXRefMarker)
	if startXRefAt < 0 { t.Fatal("mutated fixture has no startxref") }
	startXRefValueAt := startXRefAt + len(startXRefMarker)
	startXRefEnd := bytes.IndexByte(mutated[startXRefValueAt:], '\n') + startXRefValueAt
	newXRef := strconv.Itoa(xrefOffset + shift)
	if len(newXRef) != startXRefEnd-startXRefValueAt { t.Fatal("updated startxref does not fit existing field") }
	copy(mutated[startXRefValueAt:startXRefEnd], newXRef)
	resources := []pdfVectorPageResources{{
		pageObject: 3, contentObject: 4,
		imageReferences: []pdfImageReference{{Name: "Im1", ObjectNumber: 5}},
	}}
	payloads := map[int]pdfImageResource{
		5: {Width: 1, Height: 1, RGB: []byte{10, 20, 30}, Alpha: []byte{128},
			ColorSpace: graphics.ImageColorSpaceRGB, ObjectNumber: 5, SoftMaskObjectNumber: maskObject},
	}
	err = validatePDFResourceObjectTypesContext(nil, mutated, offsets, resources, xrefOffset+shift, payloads)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("DeviceN tint function aliasing a soft-mask object error=%v; want ErrInvalidOptions", err)
	}
}


func TestPDFDeviceNValidMultiInputTintFunctionObjectGraph(t *testing.T) {
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.7\n")
	offsets := make([]int, 6)
	objects := []string{
		"",
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 10 10] /Resources << /ColorSpace << /Spot [/DeviceN [/Cyan /Magenta] /DeviceGray 5 0 R] >> >> /Contents 4 0 R >>",
		"<< /Length 0 >>\nstream\n\nendstream",
		"<< /FunctionType 0 /Domain [0 1 0 1] /Size [2 2] /BitsPerSample 8 /Range [0 1] /Length 4 >>\nstream\n\x00\x40\x80\xff\nendstream",
	}
	for number := 1; number < len(objects); number++ {
		offsets[number] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", number, objects[number])
	}
	xrefOffset := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n", len(objects))
	pdf.WriteString("0000000000 65535 f \n")
	for number := 1; number < len(offsets); number++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects), xrefOffset)

	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
	err := validatePDFResourceObjectTypesContext(nil, pdf.Bytes(), offsets, resources, xrefOffset, map[int]pdfImageResource{})
	if err != nil {
		t.Fatalf("valid two-input DeviceN PDF object graph rejected: %v", err)
	}
}


func TestPDFDeviceNTintFunctionReferenceValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		generation int
		wantErr bool
	}{
		{name: "generation zero", generation: 0},
		{name: "nonzero generation", generation: 1, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dictionary := []byte(fmt.Sprintf("/Spot [/DeviceN [/Cyan] /DeviceGray 5 %d R]", test.generation))
			_, definitions, err := parsePDFColorSpaceResourceDefinitionsWithResolverContext(context.Background(), dictionary, nil)
			if test.wantErr {
				if err == nil { t.Fatal("nonzero tint-function generation was accepted") }
				return
			}
			if err != nil { t.Fatalf("parse DeviceN resource: %v", err) }
			definition := definitions["Spot"]
			if definition.functionObject != 5 || definition.functionGeneration != 0 {
				t.Fatalf("unexpected tint reference: %#v", definition)
			}
		})
	}
}

func TestPDFDeviceNTintFunctionRejectsCyclicFunctionGraph(t *testing.T) {
	function := []byte("<< /FunctionType 3 /Domain [0 1] /Functions [5 0 R] /Bounds [] /Encode [0 1] /Range [0 1] >>")
	resolve := func(number, generation int) ([]byte, error) {
		if number != 5 || generation != 0 { return nil, ErrInvalidOptions }
		return function, nil
	}
	if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, 1, resolve, 1); err == nil {
		t.Fatal("cyclic DeviceN tint-function graph was accepted")
	}
}


func TestPDFDeviceNTintFunctionRejectsInvalidChildReferences(t *testing.T) {
	for _, test := range []struct {
		name string
		reference string
	}{
		{name: "missing child object", reference: "99 0 R"},
		{name: "nonzero child generation", reference: "99 1 R"},
	} {
		t.Run(test.name, func(t *testing.T) {
			function := []byte(fmt.Sprintf("<< /FunctionType 3 /Domain [0 1] /Functions [%s] /Bounds [] /Encode [0 1] /Range [0 1] >>", test.reference))
			resolve := func(number, generation int) ([]byte, error) {
				return nil, ErrInvalidOptions
			}
			if err := validatePDFTintFunctionObjectGraphContext(context.Background(), function, 1, resolve, 1); err == nil {
				t.Fatalf("invalid child function reference %q was accepted", test.reference)
			}
		})
	}
}


func TestPDFDeviceNAttributesColorants(t *testing.T) {
	const sampledFunction = "<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"
	resolve := func(number, generation int) ([]byte, error) {
		if generation != 0 || (number != 10 && number != 20) { return nil, ErrInvalidOptions }
		return []byte(sampledFunction), nil
	}
	tests := []struct {
		name string
		input string
		wantErr bool
	}{
		{name: "matching separation colorant", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 20 0 R] >> >>]"},
		{name: "comment containing dictionary delimiters", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Colorants << % fake >> /Subtype /DeviceCMYK\n /Cyan [/Separation /Cyan /DeviceGray 20 0 R] >> >>]"},
		{name: "additional colorant not in DeviceN names", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Colorants << /Magenta [/Separation /Magenta /DeviceGray 20 0 R] >> >>]"},
		{name: "omitted subtype defaults to DeviceN", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Colorants << /Magenta [/Separation /Magenta /DeviceGray 20 0 R] >> >>]"},
		{name: "empty attributes dictionary defaults to DeviceN", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << >>]"},
		{name: "wrong subtype", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceCMYK >>]", wantErr: true},
		{name: "unsupported NChannel subtype", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /NChannel >>]", wantErr: true},
		{name: "unsupported process key", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Process /DeviceCMYK >>]", wantErr: true},
		{name: "duplicate subtype", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Subtype /DeviceN >>]", wantErr: true},
		{name: "wrong colorant definition type", input: "[/DeviceN [/Cyan] /DeviceGray 10 0 R << /Subtype /DeviceN /Colorants << /Cyan /DeviceRGB >> >>]", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), []byte(test.input), 0, resolve)
			if (err != nil) != test.wantErr { t.Fatalf("parse error=%v wantErr=%t", err, test.wantErr) }
			if !test.wantErr && (test.name == "matching separation colorant" || test.name == "additional colorant not in DeviceN names" || test.name == "omitted subtype defaults to DeviceN") {
				if len(definition.attributeFunctions) != 1 || definition.attributeFunctions[0].functionObject != 20 {
					t.Fatalf("nested Colorants Tint Function reference was not retained: %#v", definition.attributeFunctions)
				}
			}
		})
	}
}

func TestPDFDeviceNAttributesOptionalSubtypeDefault(t *testing.T) {
	for _, input := range []string{"<< >>", "<< /Colorants << >> >>"} {
		t.Run(input, func(t *testing.T) {
			definitions, _, err := validatePDFDeviceNAttributesDictionaryContext(context.Background(), []byte(input), nil)
			if err != nil { t.Fatalf("optional Subtype default rejected %q: %v", input, err) }
			if len(definitions) != 0 { t.Fatalf("unexpected Colorants definitions: %#v", definitions) }
		})
	}
}

func TestPDFDeviceNIndirectAttributesAndColorantsReferences(t *testing.T) {
	const function = "<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"
	tests := []struct {
		name string
		input string
		objects map[int]string
		wantAttributeObject int
		wantColorantsObject int
		wantFunctionObject int
	}{
		{
			name: "indirect attributes and indirect Colorants",
			input: "[/DeviceN [/Cyan] /DeviceGray 5 0 R 20 0 R]",
			objects: map[int]string{
				5: function,
				20: "<< /Colorants 21 0 R >>",
				21: "<< /Cyan [/Separation /Cyan /DeviceGray 22 0 R] >>",
				22: function,
			},
			wantAttributeObject: 20, wantColorantsObject: 21, wantFunctionObject: 22,
		},
		{
			name: "inline attributes and indirect Colorants",
			input: "[/DeviceN [/Cyan] /DeviceGray 5 0 R << /Colorants 21 0 R >>]",
			objects: map[int]string{5:function,21:"<< /Cyan [/Separation /Cyan /DeviceGray 22 0 R] >>",22:function},
			wantColorantsObject: 21, wantFunctionObject: 22,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resolve := func(number, generation int) ([]byte, error) {
				if generation != 0 { return nil, ErrInvalidOptions }
				body, ok := test.objects[number]
				if !ok { return nil, ErrInvalidOptions }
				return []byte(body), nil
			}
			definition, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), []byte(test.input), 0, resolve)
			if err != nil { t.Fatalf("parse indirect DeviceN metadata: %v", err) }
			if definition.attributeObject != test.wantAttributeObject || definition.colorantsObject != test.wantColorantsObject {
				t.Fatalf("retained attributes/colorants objects = %d/%d, want %d/%d", definition.attributeObject, definition.colorantsObject, test.wantAttributeObject, test.wantColorantsObject)
			}
			if len(definition.attributeFunctions) != 1 || definition.attributeFunctions[0].functionObject != test.wantFunctionObject {
				t.Fatalf("nested Colorants functions = %#v, want function object %d", definition.attributeFunctions, test.wantFunctionObject)
			}
		})
	}
}

func TestPDFDeviceNIndirectAttributesRejectInvalidReferences(t *testing.T) {
	for _, input := range []string{
		"[/DeviceN [/Cyan] /DeviceGray 5 0 R 20 1 R]",
		"[/DeviceN [/Cyan] /DeviceGray 5 0 R 99 0 R]",
		"[/DeviceN [/Cyan] /DeviceGray 5 0 R << /Colorants 21 1 R >>]",
		"[/DeviceN [/Cyan] /DeviceGray 5 0 R << /Colorants 99 0 R >>]",
	} {
		t.Run(input, func(t *testing.T) {
			resolve := func(number, generation int) ([]byte, error) {
				if generation == 0 && number == 5 { return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil }
				return nil, ErrInvalidOptions
			}
			if _, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), []byte(input), 0, resolve); err == nil {
				t.Fatalf("invalid indirect DeviceN metadata reference accepted: %s", input)
			}
		})
	}
}

func TestPDFDeviceNAttributesRejectMalformedDictionary(t *testing.T) {
	tests := []string{
		"<< /Subtype /DeviceN /Unknown true >>",
		"<< /Subtype /DeviceN /Process << /ColorSpace /DeviceCMYK /Components [/Cyan] >> >>",
		"<< /Subtype /DeviceN /MixingHints << /Solidities << /Cyan 1 >> >> >>",
		"<< /Subtype /DeviceN /Colorants << /Cyan [ >> >>",
		"<< /Subtype /DeviceN /Subtype /DeviceN >>",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, _, err := validatePDFDeviceNAttributesDictionaryContext(context.Background(), []byte(input), nil); err == nil {
				t.Fatalf("malformed or unsupported attributes dictionary %q was accepted", input)
			}
		})
	}
}


func buildDeviceNColorantsObjectGraphPDF(t *testing.T, nestedFunctionObject int, addFunctionDictionaryToPage bool, indirectColorants ...bool) ([]byte, []int, int) {
	t.Helper()
	indirect := len(indirectColorants) > 0 && indirectColorants[0]
	sharedFunction := len(indirectColorants) > 1 && indirectColorants[1]
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.7\n")
	pageFunctionEntries := ""
	if addFunctionDictionaryToPage {
		pageFunctionEntries = " /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1"
	}
	magentaFunctionObject := 7
	if sharedFunction { magentaFunctionObject = nestedFunctionObject }
	colorantEntries := fmt.Sprintf("/Cyan [/Separation /Cyan /DeviceGray %d 0 R] /Magenta [/Separation /Magenta /DeviceGray %d 0 R]", nestedFunctionObject, magentaFunctionObject)
	objects := []string{
		"",
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"",
		"<< /Length 0 >>\nstream\n\nendstream",
		"<< /FunctionType 0 /Domain [0 1 0 1] /Size [2 2] /BitsPerSample 8 /Range [0 1] /Length 4 >>\nstream\n\x00\x40\x80\xff\nendstream",
	}
	if indirect {
		colorantEntries = "/Cyan 6 0 R /Magenta 7 0 R"
		magentaFunctionRef := 9
		if sharedFunction { magentaFunctionRef = 8 }
		objects = append(objects,
			"[/Separation /Cyan /DeviceGray 8 0 R]",
			fmt.Sprintf("[/Separation /Magenta /DeviceGray %d 0 R]", magentaFunctionRef),
			"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
			"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
		)
	} else {
		objects = append(objects,
			"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
			"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
		)
	}
	page := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 10 10] /Resources << /ColorSpace << /Spot [/DeviceN [/Cyan /Magenta] /DeviceGray 5 0 R << /Subtype /DeviceN /Colorants << %s >> >>] >> >> /Contents 4 0 R%s >>", colorantEntries, pageFunctionEntries)
	objects[3] = page
	offsets := make([]int, len(objects))
	for number := 1; number < len(objects); number++ {
		offsets[number] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", number, objects[number])
	}
	xrefOffset := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n", len(objects))
	pdf.WriteString("0000000000 65535 f \n")
	for number := 1; number < len(offsets); number++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects), xrefOffset)
	return pdf.Bytes(), offsets, xrefOffset
}

func TestPDFDeviceNIndirectAttributesSharedObjectGraph(t *testing.T) {
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.7\n")
	objects := []string{
		"",
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 10 10] /Resources << /ColorSpace << /SpotA [/DeviceN [/Cyan] /DeviceGray 5 0 R 8 0 R] /SpotB [/DeviceN [/Cyan] /DeviceGray 9 0 R 8 0 R] >> >> /Contents 4 0 R >>",
		"<< /Length 0 >>\nstream\n\nendstream",
		"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
		"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
		"<< /Cyan [/Separation /Cyan /DeviceGray 6 0 R] >>",
		"<< /Subtype /DeviceN /Colorants 7 0 R >>",
		"<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>",
	}
	offsets := make([]int, len(objects))
	for number := 1; number < len(objects); number++ {
		offsets[number] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", number, objects[number])
	}
	xrefOffset := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n", len(objects))
	pdf.WriteString("0000000000 65535 f \n")
	for number := 1; number < len(offsets); number++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects), xrefOffset)
	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
	if err := validatePDFResourceObjectTypesContext(context.Background(), pdf.Bytes(), offsets, resources, xrefOffset); err != nil {
		t.Fatalf("shared indirect DeviceN attributes/Colorants objects rejected: %v", err)
	}
}

func TestPDFDeviceNColorantsCompleteObjectGraph(t *testing.T) {
	tests := []struct {
		name string
		nestedFunctionObject int
		addFunctionDictionaryToPage bool
		wantErr bool
	}{
		{name: "valid independent Colorants function", nestedFunctionObject: 6},
		{name: "Colorants function aliases page object", nestedFunctionObject: 3, addFunctionDictionaryToPage: true, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pdf, offsets, xrefOffset := buildDeviceNColorantsObjectGraphPDF(t, test.nestedFunctionObject, test.addFunctionDictionaryToPage)
			resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
			err := validatePDFResourceObjectTypesContext(context.Background(), pdf, offsets, resources, xrefOffset)
			if (err != nil) != test.wantErr {
				t.Fatalf("PDF resource validation error=%v wantErr=%t", err, test.wantErr)
			}
			if test.wantErr && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("object-role collision error=%v; want ErrInvalidOptions", err)
			}
		})
	}
}


func TestPDFDeviceNColorantsSharedTintFunctionObjectGraph(t *testing.T) {
	tests := []struct {
		name string
		nestedFunctionObject int
		pageDictionary bool
		indirect bool
		wantErr bool
	}{
		{name: "direct shared function", nestedFunctionObject: 6},
		{name: "indirect shared function", indirect: true},
		{name: "shared function aliases page object", nestedFunctionObject: 3, pageDictionary: true, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pdf, offsets, xrefOffset := buildDeviceNColorantsObjectGraphPDF(t, test.nestedFunctionObject, test.pageDictionary, test.indirect, true)
			resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
			err := validatePDFResourceObjectTypesContext(context.Background(), pdf, offsets, resources, xrefOffset)
			if (err != nil) != test.wantErr { t.Fatalf("shared Colorants graph error=%v wantErr=%t", err, test.wantErr) }
			if test.wantErr && !errors.Is(err, ErrInvalidOptions) { t.Fatalf("shared cross-role alias error=%v; want ErrInvalidOptions", err) }
		})
	}
}

func TestPDFDeviceNColorantsIndirectCompleteObjectGraph(t *testing.T) {
	pdf, offsets, xrefOffset := buildDeviceNColorantsObjectGraphPDF(t, 0, false, true)
	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4}}
	if err := validatePDFResourceObjectTypesContext(context.Background(), pdf, offsets, resources, xrefOffset); err != nil {
		t.Fatalf("valid indirect Colorants object graph rejected: %v", err)
	}
}

func TestPDFDeviceNColorantsRejectInvalidFunctionReferences(t *testing.T) {
	for _, test := range []struct {
		name string
		reference string
	}{
		{name: "missing function object", reference: "99 0 R"},
		{name: "nonzero generation", reference: "6 1 R"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := []byte(fmt.Sprintf("[/DeviceN [/Cyan] /DeviceGray 5 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray %s] >> >>]", test.reference))
			resolve := func(number, generation int) ([]byte, error) {
				if number == 5 && generation == 0 {
					return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil
				}
				if number == 6 && generation == 0 {
					return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil
				}
				return nil, ErrInvalidOptions
			}
			if _, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), input, 0, resolve); err == nil {
				t.Fatalf("invalid Colorants function reference %q was accepted", test.reference)
			}
		})
	}
}

func TestPDFDeviceNColorantsRejectDuplicateNames(t *testing.T) {
	input := []byte("[/DeviceN [/Cyan] /DeviceGray 5 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 6 0 R] /Cyan [/Separation /Cyan /DeviceGray 6 0 R] >> >>]")
	resolve := func(number, generation int) ([]byte, error) {
		if number == 5 || number == 6 {
			if generation == 0 {
				return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil
			}
		}
		return nil, ErrInvalidOptions
	}
	if _, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), input, 0, resolve); err == nil {
		t.Fatal("duplicate Colorants names were accepted")
	}
}


func TestPDFDeviceNColorantsSharedTintFunctionReferenceRetained(t *testing.T) {
	input := []byte("[/DeviceN [/Cyan /Magenta] /DeviceGray 5 0 R << /Subtype /DeviceN /Colorants << /Cyan [/Separation /Cyan /DeviceGray 8 0 R] /Magenta [/Separation /Magenta /DeviceGray 8 0 R] >> >>]")
	resolve := func(number, generation int) ([]byte, error) {
		if generation == 0 && (number == 5 || number == 8) { return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil }
		return nil, ErrInvalidOptions
	}
	definition, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), input, 0, resolve)
	if err != nil { t.Fatalf("parse shared Colorants Tint Function reference: %v", err) }
	if len(definition.attributeFunctions) != 2 { t.Fatalf("retained %d nested functions; want 2", len(definition.attributeFunctions)) }
	if definition.attributeFunctions[0].functionObject != 8 || definition.attributeFunctions[1].functionObject != 8 {
		t.Fatalf("shared Colorants function objects = %d, %d; want 8, 8", definition.attributeFunctions[0].functionObject, definition.attributeFunctions[1].functionObject)
	}
}

func TestPDFDeviceNColorantsIndirectSeparationDefinitions(t *testing.T) {
	input := []byte("[/DeviceN [/Cyan /Magenta] /DeviceGray 5 0 R << /Subtype /DeviceN /Colorants << /Cyan 6 0 R /Magenta 7 0 R >> >>]")
	resolve := func(number, generation int) ([]byte, error) {
		if generation != 0 { return nil, ErrInvalidOptions }
		switch number {
		case 6:
			return []byte("[/Separation /Cyan /DeviceGray 8 0 R]"), nil
		case 7:
			return []byte("[/Separation /Magenta /DeviceGray 9 0 R]"), nil
		case 8, 9:
			return []byte("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"), nil
		default:
			return nil, ErrInvalidOptions
		}
	}
	definition, _, err := parsePDFColorSpaceArrayDefinitionWithResolverContext(context.Background(), input, 0, resolve)
	if err != nil {
		t.Fatalf("parse DeviceN with indirect Colorants definitions: %v", err)
	}
	if len(definition.attributeFunctions) != 2 {
		t.Fatalf("retained %d nested functions; want 2", len(definition.attributeFunctions))
	}
	objects := map[int]bool{
		definition.attributeFunctions[0].functionObject: true,
		definition.attributeFunctions[1].functionObject: true,
	}
	if !objects[8] || !objects[9] {
		t.Fatalf("indirect Colorants Tint Function objects = %v; want 8 and 9", objects)
	}
}


// TestPDFPageImageSampleSetMemoizesAndReleasesSampleDigests verifies that
// repeated references to one sample buffer reuse its digest, duplicate
// buffers are discarded after canonicalization, and temporary indexes are
// released after page collection.
func TestPDFPageImageSampleSetMemoizesAndReleasesSampleDigests(t *testing.T) {
	set := newPDFPageImageSampleSet()
	index := make(map[[32]byte][]pdfImageSamplePlaneReference)
	samples := []byte{0, 64, 128, 255}

	shared, digest, err := set.shareSamplePlaneContext(context.Background(), index, 2, 1, samples)
	if err != nil {
		t.Fatalf("share original sample plane: %v", err)
	}
	if len(shared) != len(samples) || &shared[0] != &samples[0] {
		t.Fatal("first sample plane should remain the canonical backing buffer")
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("digest cache entries after first share = %d; want 1", len(set.sampleDigests))
	}

	again, againDigest, err := set.shareSamplePlaneContext(context.Background(), index, 2, 1, samples)
	if err != nil {
		t.Fatalf("share repeated sample buffer: %v", err)
	}
	if againDigest != digest || &again[0] != &samples[0] {
		t.Fatal("repeated sample buffer should reuse its digest and canonical storage")
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("digest cache entries after repeated share = %d; want 1", len(set.sampleDigests))
	}

	duplicate := append([]byte(nil), samples...)
	canonical, duplicateDigest, err := set.shareSamplePlaneContext(context.Background(), index, 2, 1, duplicate)
	if err != nil {
		t.Fatalf("share duplicate sample buffer: %v", err)
	}
	if duplicateDigest != digest || &canonical[0] != &samples[0] {
		t.Fatal("equal sample buffers should resolve to the original canonical storage")
	}
	if len(index) != 1 || len(index[pdfImageResourceDigestParts(2, 1, false, digest, [32]byte{})]) != 1 {
		t.Fatal("equal sample buffers should create exactly one canonical index entry")
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("digest cache retained discarded duplicate storage: entries=%d; want 1", len(set.sampleDigests))
	}

	set.release()
	if set.rgbPlanes != nil || set.grayPlanes != nil || set.alphaPlanes != nil || set.sampleDigests != nil {
		t.Fatal("release should clear all temporary sample-plane indexes")
	}
}

// TestPDFPageImageSampleSetReusesDigestAcrossPlaneIndexes verifies that an
// immutable sample buffer shared by RGB, Gray, and alpha resources is hashed
// once even though each resource class has an independent canonical index.
func TestPDFPageImageSampleSetReusesDigestAcrossPlaneIndexes(t *testing.T) {
	set := newPDFPageImageSampleSet()
	samples := []byte{16, 64, 128, 240}
	indexes := []map[[32]byte][]pdfImageSamplePlaneReference{
		set.rgbPlanes,
		set.grayPlanes,
		set.alphaPlanes,
	}
	var wantDigest [32]byte
	for i, index := range indexes {
		shared, digest, err := set.shareSamplePlaneContext(context.Background(), index, 2, 1, samples)
		if err != nil {
			t.Fatalf("share sample plane in index %d: %v", i, err)
		}
		if i == 0 {
			wantDigest = digest
		} else if digest != wantDigest {
			t.Fatalf("index %d digest = %x; want shared digest %x", i, digest, wantDigest)
		}
		if len(shared) != len(samples) || &shared[0] != &samples[0] {
			t.Fatalf("index %d did not retain the common immutable backing buffer", i)
		}
		if len(index) != 1 {
			t.Fatalf("index %d entries = %d; want 1", i, len(index))
		}
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("cross-index digest cache entries = %d; want 1", len(set.sampleDigests))
	}
	set.release()
	if set.sampleDigests != nil || set.rgbPlanes != nil || set.grayPlanes != nil || set.alphaPlanes != nil {
		t.Fatal("release should clear cross-index digest and plane references")
	}
}

type pdfSamplePlaneCancelContext struct {
	context.Context
	calls     int
	cancelAt  int
}

func (ctx *pdfSamplePlaneCancelContext) Err() error {
	ctx.calls++
	if ctx.calls >= ctx.cancelAt {
		return context.Canceled
	}
	return nil
}

// TestPDFPageImageSampleSetCancellationDuringCollisionDoesNotCacheDigest
// verifies that cancellation in the byte-comparison phase leaves both the
// canonical plane index and the candidate buffer's digest cache unchanged.
func TestPDFPageImageSampleSetCancellationDuringCollisionDoesNotCacheDigest(t *testing.T) {
	const sampleSize = 2 * pdfSamplePlaneChunkSize
	original := make([]byte, sampleSize)
	for i := range original {
		original[i] = byte(i*17 + i/251)
	}
	duplicate := append([]byte(nil), original...)
	set := newPDFPageImageSampleSet()
	index := make(map[[32]byte][]pdfImageSamplePlaneReference)

	if _, _, err := set.shareSamplePlaneContext(context.Background(), index, sampleSize, 1, original); err != nil {
		t.Fatalf("seed canonical sample plane: %v", err)
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("seed digest cache entries = %d; want 1", len(set.sampleDigests))
	}

	// Calls 1–3 check entry and hash chunks, 4–5 enter canonicalization,
	// and 6–7 check the two equality chunks. Cancel on the second compare chunk.
	ctx := &pdfSamplePlaneCancelContext{Context: context.Background(), cancelAt: 7}
	_, _, err := set.shareSamplePlaneContext(ctx, index, sampleSize, 1, duplicate)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("collision comparison cancellation error = %v; want context.Canceled", err)
	}
	if ctx.calls != ctx.cancelAt {
		t.Fatalf("context Err calls = %d; want cancellation at %d", ctx.calls, ctx.cancelAt)
	}
	if len(index) != 1 {
		t.Fatalf("canonical digest buckets after cancellation = %d; want 1", len(index))
	}
	for _, candidates := range index {
		if len(candidates) != 1 || &candidates[0].samples[0] != &original[0] {
			t.Fatal("canceled collision comparison changed the canonical sample index")
		}
	}
	candidateKey := pdfImageSampleDigestCacheKey{first: &duplicate[0], length: len(duplicate)}
	if _, exists := set.sampleDigests[candidateKey]; exists {
		t.Fatal("canceled collision comparison published the candidate digest")
	}
	if len(set.sampleDigests) != 1 {
		t.Fatalf("digest cache entries after cancellation = %d; want only the original buffer", len(set.sampleDigests))
	}
}

func TestPDFPageImageSampleSetCancellationDoesNotMutateIndexes(t *testing.T) {
	set := newPDFPageImageSampleSet()
	index := make(map[[32]byte][]pdfImageSamplePlaneReference)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := set.shareSamplePlaneContext(ctx, index, 1, 1, []byte{1, 2, 3})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("share canceled sample plane error = %v; want context.Canceled", err)
	}
	if len(index) != 0 || len(set.sampleDigests) != 0 {
		t.Fatal("canceled sample-plane sharing must not mutate indexes")
	}
}


// BenchmarkPDFPageImageSampleDigestCache compares repeated sample-plane sharing
// with and without the per-buffer digest cache. Both paths still perform the
// canonical-plane equality check; the difference is whether SHA-256 is
// recomputed for the same immutable backing buffer.
func BenchmarkPDFPageImageSampleDigestCache(b *testing.B) {
	for _, size := range []int{1 << 20, 4 << 20} {
		name := fmt.Sprintf("%dMiB", size>>20)
		samples := make([]byte, size)
		for i := range samples {
			samples[i] = byte(i*31 + i/251)
		}
		b.Run(name+"/uncached", func(b *testing.B) {
			index := make(map[[32]byte][]pdfImageSamplePlaneReference)
			b.SetBytes(int64(len(samples)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := sharePDFImageSamplePlaneWithDigestContext(nil, index, size, 1, samples); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/cached-same-buffer", func(b *testing.B) {
			set := newPDFPageImageSampleSet()
			index := make(map[[32]byte][]pdfImageSamplePlaneReference)
			if _, _, err := set.shareSamplePlaneContext(nil, index, size, 1, samples); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(len(samples)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := set.shareSamplePlaneContext(nil, index, size, 1, samples); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}


// BenchmarkPDFPageImageSampleSetMultiPage compares repeated sample buffers
// with separately allocated but equal buffers across a multi-page collection.
// Page and image structs are reset from templates per iteration so sharing does
// not turn the equal-distinct case into a same-buffer case after its first run.
func BenchmarkPDFPageImageSampleSetMultiPage(b *testing.B) {
	const pageCount = 8
	const sampleSize = 512 << 10
	rgbSamples := make([]byte, sampleSize)
	alphaSamples := make([]byte, sampleSize)
	for i := range rgbSamples {
		rgbSamples[i] = byte(i*17 + i/239)
		alphaSamples[i] = byte(i*29 + i/193)
	}

	for _, mode := range []string{"same-buffers", "equal-distinct-buffers"} {
		b.Run(mode, func(b *testing.B) {
			templates := make([]pdfVectorPage, pageCount)
			pages := make([]pdfVectorPage, pageCount)
			for pageIndex := 0; pageIndex < pageCount; pageIndex++ {
				rgb, alpha := rgbSamples, alphaSamples
				if mode == "equal-distinct-buffers" {
					rgb = append([]byte(nil), rgbSamples...)
					alpha = append([]byte(nil), alphaSamples...)
				}
				templates[pageIndex].images = []pdfImageResource{{
					Width: sampleSize, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
					RGB: rgb, Alpha: alpha,
				}}
				pages[pageIndex].images = make([]pdfImageResource, 1)
			}
			b.SetBytes(int64(pageCount * 2 * sampleSize))
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				set := newPDFPageImageSampleSet()
				for pageIndex := range pages {
					pages[pageIndex].images[0] = templates[pageIndex].images[0]
					if err := set.sharePageContext(nil, &pages[pageIndex]); err != nil {
						b.Fatal(err)
					}
				}
				if got := len(set.sampleDigests); got != 2 {
					b.Fatalf("sample digest cache entries = %d; want 2", got)
				}
				set.release()
			}
		})
	}
}


func TestPDFResourceValidatorStreamLengthBoundaries(t *testing.T) {
	for _, test := range []struct {
		name string
		separator string
		wantErr bool
	}{
		{name: "LF", separator: "\n"},
		{name: "CRLF", separator: "\r\n"},
		{name: "CR", separator: "\r"},
		{name: "missing EOL", wantErr: true},
		{name: "bytes before EOL", separator: "junk\n", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var pdf bytes.Buffer
			pdf.WriteString("%PDF-1.7\n")
			offsets := make([]int, 5)
			objects := []string{
				"",
				"<< /Type /Catalog /Pages 2 0 R >>",
				"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
				"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 10 10] /Resources << >> /Contents 4 0 R >>",
				"<< /Length 4 >>\nstream\nDATA" + test.separator + "endstream",
			}
			for number := 1; number < len(objects); number++ {
				offsets[number] = pdf.Len()
				fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", number, objects[number])
			}
			xrefOffset := pdf.Len()
			pdf.WriteString("xref\n0 5\n0000000000 65535 f \n")
			for number := 1; number < len(offsets); number++ {
				fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[number])
			}
			fmt.Fprintf(&pdf, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xrefOffset)

			err := validatePDFResourceObjectTypesContext(context.Background(), pdf.Bytes(), offsets,
				[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}}, xrefOffset)
			if test.wantErr && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("malformed stream boundary error = %v; want ErrInvalidOptions", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("valid %s stream boundary rejected: %v", test.name, err)
			}
		})
	}
}


func TestPDFColorSpaceLookupStreamBoundaries(t *testing.T) {
	for _, test := range []struct {
		name string
		separator string
		wantErr bool
	}{
		{name: "LF", separator: "\n"},
		{name: "CRLF", separator: "\r\n"},
		{name: "CR", separator: "\r"},
		{name: "missing EOL", wantErr: true},
		{name: "bytes before EOL", separator: "junk\n", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte("<< /Length 4 >>\nstream\nDATA" + test.separator + "endstream")
			got, err := decodePDFColorSpaceLookupStreamContext(context.Background(), body)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidOptions) {
					t.Fatalf("malformed lookup stream error = %v; want ErrInvalidOptions", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("valid %s lookup stream rejected: %v", test.name, err)
			}
			if !bytes.Equal(got, []byte("DATA")) {
				t.Fatalf("decoded lookup stream = %q; want DATA", got)
			}
		})
	}
}


func TestPDFStreamKeywordScannerHonorsCancellationInLongLexicalValues(t *testing.T) {
	for _, test := range []struct {
		name string
		value string
	}{
		{name: "comment", value: "%" + string(bytes.Repeat([]byte{'x'}, 8192)) + "\n"},
		{name: "literal string", value: "/Note (" + string(bytes.Repeat([]byte{'x'}, 8192)) + ") "},
		{name: "hexadecimal string", value: "/Note <" + string(bytes.Repeat([]byte{'A'}, 8192)) + "> "},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte("<< " + test.value + "/Length 4 >>\nstream\nDATA\nendstream")
			// The first Err call is the pre-scan trivia check; cancel on the
			// next call, which occurs at the scanner's 4096-byte checkpoint.
			ctx := &pdfSamplePlaneCancelContext{Context: context.Background(), cancelAt: 2}
			_, err := findPDFStreamKeywordContext(ctx, body)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("scanner error = %v; want context.Canceled", err)
			}
			if ctx.calls != 2 {
				t.Fatalf("context Err calls = %d; want exactly 2", ctx.calls)
			}
		})
	}
}


func TestPDFTopLevelDictionaryKeyScannerContainerBoundaries(t *testing.T) {
	for _, test := range []struct {
		name string
		dictionary string
		wantLength int
		wantValid bool
	}{
		{name: "nested dictionary inside array", dictionary: "<< /Note [1 << /Fake 99 >> 3] /Length 4 >>", wantLength: 1, wantValid: true},
		{name: "nested arrays and dictionary", dictionary: "<< /Note [1 [2 << /Fake 99 >> 3] 4] /Length 5 >>", wantLength: 1, wantValid: true},
		{name: "nested dictionary closes before inner array", dictionary: "<< /Nested << /Value [1 >> ] /Length 4 >>"},
		{name: "outer dictionary closes before array", dictionary: "<< /Note [1 >> ]"},
		{name: "unmatched array close", dictionary: "<< /Note 1 ] /Length 4 >>"},
		{name: "unterminated outer dictionary", dictionary: "<< /Length 4"},
		{name: "unterminated literal string", dictionary: "<< /Note (unfinished /Length 4 >>"},
		{name: "unterminated hex string", dictionary: "<< /Note <4142 /Length 4 >>"},
		{name: "invalid hex string", dictionary: "<< /Note <4G> /Length 4 >>"},
		{name: "unmatched single angle close", dictionary: "<< /Note 1 > /Length 4 >>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			count, valid := scanPDFTopLevelDictionaryKeys([]byte(test.dictionary), "Length", func(_, _ int) {})
			if count != test.wantLength || valid != test.wantValid {
				t.Fatalf("scanPDFTopLevelDictionaryKeys() = (%d, %t); want (%d, %t)", count, valid, test.wantLength, test.wantValid)
			}
		})
	}
}


func TestPDFDictionaryKeyLookupsRejectMalformedContainers(t *testing.T) {
	for _, test := range []struct {
		name string
		dictionary string
		wantCount int
		wantFound bool
	}{
		{name: "valid explicit dictionary", dictionary: "<< /Length 4 >>", wantCount: 1, wantFound: true},
		{name: "valid extracted dictionary body", dictionary: "/Length 4", wantCount: 1, wantFound: true},
		{name: "unterminated outer dictionary", dictionary: "<< /Length 4"},
		{name: "unterminated literal after key", dictionary: "<< /Length 4 /Note (unfinished"},
		{name: "invalid hex string after key", dictionary: "<< /Length 4 /Note <4G> >>"},
		{name: "unmatched array close after key", dictionary: "<< /Length 4 /Note 1 ] >>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			count := countPDFDictionaryKeys([]byte(test.dictionary), "Length")
			if count != test.wantCount {
				t.Fatalf("countPDFDictionaryKeys() = %d; want %d", count, test.wantCount)
			}
			position, found := findUniquePDFDictionaryValueStart([]byte(test.dictionary), "Length")
			if found != test.wantFound {
				t.Fatalf("findUniquePDFDictionaryValueStart() found = %t; want %t (position %d)", found, test.wantFound, position)
			}
			if test.wantFound && (position >= len(test.dictionary) || test.dictionary[position] != '4') {
				t.Fatalf("Length value position = %d; want the direct integer 4", position)
			}
		})
	}
}

func TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters(t *testing.T) {
	for _, test := range []struct {
		name string
		dictionary string
		wantErr bool
	}{
		{name: "nested dictionary", dictionary: "<< /Nested << /Fake 1 >> /Length 4 >>"},
		{name: "comment", dictionary: "<< /Length 4 % fake >> stream\n>>"},
		{name: "literal string", dictionary: "<< /Note (fake >> stream) /Length 4 >>"},
		{name: "literal string with escaped close", dictionary: "<< /Note (escaped \\) >> stream) /Length 4 >>"},
		{name: "literal string with octal escaped close", dictionary: "<< /Note (octal \\051 fake >> stream) /Length 4 >>"},
		{name: "unterminated literal string", dictionary: "<< /Note (unterminated /Length 4 >>", wantErr: true},
		{name: "literal string with dangling escape", dictionary: "<< /Note (dangling escape\\", wantErr: true},
		{name: "literal string with nested parentheses", dictionary: "<< /Note (outer (fake >> stream) inner) /Length 4 >>"},
		{name: "literal string with CRLF continuation", dictionary: "<< /Note (line\\\r\ncontinued >> stream) /Length 4 >>"},
		{name: "literal string with bare CR continuation", dictionary: "<< /Note (line\\\rcontinued >> stream) /Length 4 >>"},
		{name: "comment terminated by LF", dictionary: "<< /Length 4 % fake >> stream\n>>"},
		{name: "comment terminated by CR", dictionary: "<< /Length 4 % fake >> stream\r>>"},
		{name: "hex string", dictionary: "<< /Note <3e3e73747265616d> /Length 4 >>"},
		{name: "hex string with invalid digit", dictionary: "<< /Note <3G> /Length 4 >>", wantErr: true},
		{name: "hex string with nested opener", dictionary: "<< /Note <3<4> /Length 4 >>", wantErr: true},
		{name: "array containing nested dictionary", dictionary: "<< /Note [1 << /Fake 2 >> 3] /Length 4 >>"},
		{name: "nested dictionary closes before its array", dictionary: "<< /Nested << /Value [1 >> ] /Length 4 >>", wantErr: true},
		{name: "nested arrays containing nested dictionary", dictionary: "<< /Note [1 [2 << /Fake 3 >> 4] 5] /Length 4 >>"},
		{name: "array with fake dictionary close", dictionary: "<< /Note [1 2 >>] /Length 4 >>", wantErr: true},
		{name: "unmatched array close", dictionary: "<< /Note 1 ] /Length 4 >>", wantErr: true},
		{name: "unterminated array", dictionary: "<< /Note [1 2 /Length 4 >>", wantErr: true},
		{name: "unmatched literal-string close", dictionary: "<< /Note 1 ) /Length 4 >>", wantErr: true},
		{name: "unmatched single angle close", dictionary: "<< /Note 1 > /Length 4 >>", wantErr: true},
		{name: "unterminated nested dictionary", dictionary: "<< /Nested << /Length 4 >>", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte(test.dictionary + "\nstream\nDATA\nendstream")
			streamAt, scanErr := findPDFStreamKeywordContext(context.Background(), body)
			if test.wantErr {
				if !errors.Is(scanErr, ErrInvalidOptions) { t.Fatalf("scanner error = %v; want ErrInvalidOptions", scanErr) }
				return
			}
			if scanErr != nil { t.Fatalf("valid stream dictionary rejected: %v", scanErr) }
			if !bytes.HasPrefix(body[streamAt:], []byte("stream")) { t.Fatalf("scanner returned non-stream offset %d", streamAt) }
			if _, err := decodePDFColorSpaceLookupStreamContext(context.Background(), body); err != nil {
				t.Fatalf("valid stream rejected by decoder: %v", err)
			}
		})
	}
}


func TestPDFStreamKeywordScannerRejectsInvalidKeywordBoundaries(t *testing.T) {
	for _, test := range []struct {
		name string
		dictionary string
	}{
		{name: "keyword suffix", dictionary: "<< /Length 4 >>\nstreamX\nDATA\nendstream"},
		{name: "missing stream EOL", dictionary: "<< /Length 4 >>\nstreamDATA\nendstream"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := findPDFStreamKeywordContext(context.Background(), []byte(test.dictionary)); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("scanner error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}

func TestPDFStreamKeywordScannerHonorsPreCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := findPDFStreamKeywordContext(ctx, []byte("<< /Length 4 >>\nstream\nDATA\nendstream"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("scanner error = %v; want context.Canceled", err)
	}
}

func TestPDFColorSpaceLookupStreamEndstreamBoundaries(t *testing.T) {
	for _, test := range []struct {
		name string
		ending string
		wantErr bool
	}{
		{name: "LF separator", ending: "\nendstream"},
		{name: "CRLF separator", ending: "\r\nendstream"},
		{name: "CR separator", ending: "\rendstream"},
		{name: "missing separator", ending: "endstream", wantErr: true},
		{name: "keyword suffix", ending: "\nendstreamX", wantErr: true},
		{name: "trailing non-trivia", ending: "\nendstream\nextra", wantErr: true},
		{name: "trailing comment", ending: "\nendstream % trailing comment\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte("<< /Length 4 >>\nstream\nDATA" + test.ending)
			got, err := decodePDFColorSpaceLookupStreamContext(context.Background(), body)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidOptions) {
					t.Fatalf("malformed endstream boundary error = %v; want ErrInvalidOptions", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("valid endstream boundary rejected: %v", err)
			}
			if !bytes.Equal(got, []byte("DATA")) {
				t.Fatalf("decoded lookup stream = %q; want DATA", got)
			}
		})
	}
}
