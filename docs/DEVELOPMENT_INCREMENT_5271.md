## Increment 5271 — Indexed Lookup streams and Separation stitching-function validation

- [x] Extend Indexed color-space definitions to accept generation-zero indirect Lookup stream objects in addition to direct hexadecimal strings.
- [x] Validate Lookup stream dictionaries with a single direct /Length, no /DecodeParms, and at most one supported filter.
- [x] Support unfiltered Lookup stream payloads and FlateDecode streams; bound compressed object data and decoded Lookup output to 1 MiB.
- [x] Verify stream payload boundaries against /Length and require a complete endstream token; reject unsupported filters, malformed lengths, missing stream delimiters, and trailing compressed data.
- [x] Validate Separation FunctionType 3 Domain, Functions references, increasing Bounds, and Encode vector arity.
- [x] Resolve referenced stitching child functions through the validated PDF object-body resolver; reject missing children, unsupported generations, cycles, and excessive nesting.
- [x] Bound recursive stitching-function graph validation to 8 levels and 256 distinct child objects.
- [x] Add regression tests for FlateDecode/unfiltered Indexed Lookup streams, unsupported filters, incorrect lengths, nonzero generations, Type 3 array arity/order, child resolution, missing children, and cycles.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: INDEXED LOOKUP STREAM RESOLUTION AND SEPARATION TYPE 3 STRUCTURAL/REFERENCE VALIDATION IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go 1.26 test, formatting, or vet pass is claimed.
- **Code:** render/pdf.go, decodePDFColorSpaceLookupStreamContext, parsePDFColorSpaceArrayDefinitionWithResolverContext, validatePDFType3TintFunctionContext, parsePDFColorSpaceFunctionReferenceArrayContext, validatePDFTintFunctionObjectGraphContext, and page-level resolver integration; render/render_test.go, TestParsePDFColorSpaceResourceDefinitionsResolveIndexedLookupStreams, expanded TestValidatePDFSeparationTintFunctionObject, and TestValidatePDFTintFunctionObjectGraph.
- **Boundary:** Lookup stream support is limited to direct /Length, no DecodeParms, and either no filter or a single FlateDecode filter. Decoded lookup data is bounded to 1 MiB. FunctionType 3 child references are checked recursively with a bounded depth and cycle detection. FunctionType 0 and 4 still receive only FunctionType-level structural checks; no tint-function execution is implemented. DeviceN, ICCBased, CalRGB/CalGray/Lab, Pattern-with-base-space, and other stream filters remain unsupported.
- **Next:** Validate FunctionType 0 sampled-function stream parameters (Size, BitsPerSample, Encode, Decode, Range) and FunctionType 4 calculator stream boundaries; then implement DeviceN and Pattern resource semantics.
