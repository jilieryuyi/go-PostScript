	if err := validatePDFResourceObjectTypes(invalidFontSubtype, objectOffsets, resources, len(invalidFontSubtype)); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("font with unsupported /Subtype /Type3 error = %v; want ErrInvalidOptions", err)
	}
	invalidBaseFont := mutateSameLength("/BaseFont /Helvetica", "/BaseFont (Helvetica")
	if err := validatePDFResourceObjectTypes(invalidBaseFont, objectOffsets, resources, len(invalidBaseFont)); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("font with non-name /BaseFont value error = %v; want ErrInvalidOptions", err)
	}
	mismatchedBaseFont := mutateSameLength("/BaseFont /Helvetica", "/BaseFont /HelveticA")
	if err := validatePDFResourceObjectTypes(mismatchedBaseFont, objectOffsets, resources, len(mismatchedBaseFont)); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("font with mismatched /BaseFont value error = %v; want ErrInvalidOptions", err)
	}

	invalidSoftMasks := []struct {
		name string
		pdf  []byte
	}{
		{
			name: "soft-mask dimensions differ from parent image",
			pdf: mutateSameLength("/Width 1 /Height 1 /ColorSpace /DeviceGray", "/Width 2 /Height 1 /ColorSpace /DeviceGray"),
		},
		{