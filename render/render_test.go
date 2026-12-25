func TestValidatePDFResourceObjectTypes(t *testing.T) {
	var output bytes.Buffer
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> /ExtGState << /GS128 6 0 R >> /XObject << /Im1 7 0 R >> >> >>",
		"<< /Length 7 >>\nstream\ncontent\nendstream",

		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 9 0 R >>",
		"<< /Type /ExtGState /ca 1 /CA 1 >>",
		"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length 14 /SMask 8 0 R >>\nstream\ncompressed-rgb\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length 4 >>\nstream\nmask\nendstream",
		"<< /Length 4 >>\nstream\ncmap\nendstream",
	}
	offsets := make([]int, len(objects)+1)
	for index, body := range objects {
		number := index + 1
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	resources := []pdfVectorPageResources{{pageObject: 3, contentObject: 4, fonts: []pdfFontReference{{name: "F1", object: 5, toUnicodeObject: 9}}, alphas: []pdfAlphaReference{{value: 128, object: 6}}, images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, Alpha: []byte{128}, ObjectNumber: 7, SoftMaskObjectNumber: 8}}}}
	if err := validatePDFResourceObjectTypes(output.Bytes(), offsets, resources, output.Len()); err != nil {
		t.Fatalf("valid resource object types rejected: %v", err)
	}
	badOutput := bytes.Replace(output.Bytes(), []byte("/Type /Font"), []byte("/Type /Pages"), 1)
	if err := validatePDFResourceObjectTypes(badOutput, offsets, resources, len(badOutput)); err == nil {
		t.Fatal("invalid font object type accepted")
	}
	badFontReference := bytes.Replace(output.Bytes(), []byte("/F1 5 0 R"), []byte("/F1 6 0 R"), 1)
	if err := validatePDFResourceObjectTypes(badFontReference, offsets, resources, len(badFontReference)); err == nil {
		t.Fatal("page font resource pointing to a non-font object was accepted")
	}
	mutateObjectLength := func(objectNumber int, oldLength, newLength string) []byte {
		mutated := append([]byte(nil), output.Bytes()...)
		start := offsets[objectNumber]
		end := len(mutated)
		if objectNumber+1 < len(offsets) {
			end = offsets[objectNumber+1]
		}
		object := mutated[start:end]
		oldEntry := []byte("/Length " + oldLength)
		if !bytes.Contains(object, oldEntry) {
			t.Fatalf("object %d does not contain expected length entry %q", objectNumber, oldEntry)
		}
		updated := bytes.Replace(object, oldEntry, []byte("/Length "+newLength), 1)
		if bytes.Equal(updated, object) || !bytes.Contains(updated, []byte("/Length "+newLength)) {
			t.Fatalf("object %d length mutation from %s to %s did not apply", objectNumber, oldLength, newLength)
		}
		copy(mutated[start:end], updated)
		return mutated
	}
	badContentStreamLength := mutateObjectLength(4, "7", "6")
	if err := validatePDFResourceObjectTypes(badContentStreamLength, offsets, resources, len(badContentStreamLength)); err == nil {
		t.Fatal("page content stream with a mismatched /Length was accepted")
	}
	badToUnicodeStreamLength := mutateObjectLength(9, "4", "3")
	if err := validatePDFResourceObjectTypes(badToUnicodeStreamLength, offsets, resources, len(badToUnicodeStreamLength)); err == nil {
		t.Fatal("ToUnicode CMap stream with a mismatched /Length was accepted")
	}
	badImageStreamLength := mutateObjectLength(7, "14", "13")
	if err := validatePDFResourceObjectTypes(badImageStreamLength, offsets, resources, len(badImageStreamLength)); err == nil {
		t.Fatal("image stream with a mismatched /Length was accepted")
	}
	badMaskStreamLength := mutateObjectLength(8, "4", "3")
	maskStart, maskEnd := offsets[8], offsets[9]
	if !bytes.Contains(badMaskStreamLength[maskStart:maskEnd], []byte("/Length 3")) {
		t.Fatal("soft-mask stream length mutation did not change object 8")
	}
	if err := validatePDFResourceObjectTypes(badMaskStreamLength, offsets, resources, len(badMaskStreamLength)); err == nil {
		t.Fatal("soft-mask stream with a mismatched /Length was accepted")
	}
	badImageDimensions := bytes.Replace(output.Bytes(), []byte("/Width 1 /Height 1 /ColorSpace /DeviceRGB"), []byte("/Width 2 /Height 1 /ColorSpace /DeviceRGB"), 1)
	if err := validatePDFResourceObjectTypes(badImageDimensions, offsets, resources, len(badImageDimensions)); err == nil {
		t.Fatal("image dimensions that differ from the declared resource were accepted")
	}
	badImageColorSpace := bytes.Replace(output.Bytes(), []byte("/ColorSpace /DeviceRGB /BitsPerComponent 8"), []byte("/ColorSpace /DeviceGray /BitsPerComponent 8"), 1)
	if err := validatePDFResourceObjectTypes(badImageColorSpace, offsets, resources, len(badImageColorSpace)); err == nil {
		t.Fatal("image color space that differs from the declared resource was accepted")
	}
	badImageBitDepth := bytes.Replace(output.Bytes(), []byte("/BitsPerComponent 8 /Filter /FlateDecode"), []byte("/BitsPerComponent 1 /Filter /FlateDecode"), 1)
	if err := validatePDFResourceObjectTypes(badImageBitDepth, offsets, resources, len(badImageBitDepth)); err == nil {
		t.Fatal("image with a non-8-bit sample depth was accepted")
	}
	badImageFilter := bytes.Replace(output.Bytes(), []byte("/Filter /FlateDecode"), []byte("/Filter /DCTDecode"), 1)
	if err := validatePDFResourceObjectTypes(badImageFilter, offsets, resources, len(badImageFilter)); err == nil {
		t.Fatal("image stream with an unexpected filter was accepted")
	}
	badImageType := bytes.Replace(output.Bytes(), []byte("/Type /XObject /Subtype /Image"), []byte("/Type /Font /Subtype /Image"), 1)
	if err := validatePDFResourceObjectTypes(badImageType, offsets, resources, len(badImageType)); err == nil {
		t.Fatal("image resource without an XObject type was accepted")
	}
	badMaskReference := bytes.Replace(output.Bytes(), []byte("/SMask 8 0 R"), []byte("/SMask 7 0 R"), 1)
	if err := validatePDFResourceObjectTypes(badMaskReference, offsets, resources, len(badMaskReference)); err == nil {
		t.Fatal("image soft-mask reference pointing to its RGB image object was accepted")
	}
	badMaskDimensions := bytes.Replace(output.Bytes(), []byte("/Width 1 /Height 1 /ColorSpace /DeviceGray"), []byte("/Width 2 /Height 1 /ColorSpace /DeviceGray"), 1)
	if err := validatePDFResourceObjectTypes(badMaskDimensions, offsets, resources, len(badMaskDimensions)); err == nil {