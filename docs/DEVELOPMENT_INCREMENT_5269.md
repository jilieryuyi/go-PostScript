## Increment 5269 — add Indexed and Separation PDF color-space definitions

- [x] Add a bounded flat-array reader for page-local ColorSpace definitions (1 MiB input ceiling, at most eight array operands, cancellation-aware scanning); reject nested arrays/dictionaries and unsupported PDF object forms.
- [x] Introduce the typed `pdfColorSpaceDefinition` model and preserve page-local alias-to-definition mapping.
- [x] Implement Indexed definitions with DeviceGray/DeviceRGB/DeviceCMYK base spaces, integer hival in [0,255], hexadecimal lookup strings, odd-nibble padding, and exact lookup byte-length validation.
- [x] Implement Separation definitions with a colorant name, supported device alternate space, and a generation-zero indirect tint-function reference.
- [x] Validate referenced Separation function objects for a unique supported FunctionType entry (0, 2, 3, or 4); reject missing, duplicate, malformed, and unsupported function types.
- [x] Enforce one component for Indexed and Separation operators; Indexed values must be integer indices within hival and Separation tint values must be within [0,1].
- [x] Add parser, lookup-size, hival, alternate-space, tint-function, component-count, value-range, parser-limit/cancellation, and page-local alias-isolation regression tests in render/render_test.go.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: INDEXED AND STRUCTURAL SEPARATION VALIDATION IMPLEMENTED / LOCAL VALIDATION PENDING.** This session has no Go 1.26 checkout/runtime; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, pdfColorSpaceDefinition, parsePDFColorSpaceArrayValuesContext, parsePDFColorSpaceArrayDefinitionContext, parsePDFColorSpaceResourceDefinitionsContext, validatePDFSeparationTintFunctionObjectContext, and validatePDFContentObjectNestingContext; render/render_test.go, TestParsePDFColorSpaceResourceDefinitions, TestParsePDFColorSpaceDefinitionsHonorsBoundsAndCancellation, TestValidatePDFSeparationTintFunctionObject, TestValidatePDFColorSpaceResourcesArePageLocal, and TestValidatePDFContentIndexedAndSeparationColorSpaces.
- **Boundary:** Indexed currently accepts direct hexadecimal lookup strings only, and its base is limited to the three device spaces. Separation validates the tint-function reference and FunctionType dictionary entry but does not evaluate tint functions or fully validate each function type's Domain/Range/stream semantics. Indirect color-space array definitions, DeviceN, ICCBased, Cal*, and Pattern-with-base-space remain unsupported.
- **Next:** Add indirect array/object resolution with bounded object-generation checks; validate Indexed string and stream lookup forms; implement FunctionType-specific Separation tint-function validation/evaluation boundaries; then add DeviceN and Pattern base-space/resource validation.

