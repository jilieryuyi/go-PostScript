## Increment 5272 — FunctionType 0 sampled Separation tint functions

- [x] Replace FunctionType 0's previous type-only acceptance with sampled-function parameter and stream validation.
- [x] Require a one-dimensional tint Domain, a positive integer Size entry, supported BitsPerSample values (1, 2, 4, 8, 12, 16, 24, 32), and a Range vector matching the alternate color-space component count.
- [x] Validate optional Encode and Decode vector arity, optional Order (1 or 3), finite numeric values, and ordered Range pairs.
- [x] Resolve the sampled function stream through the bounded direct-Length stream decoder; support unfiltered and FlateDecode data only.
- [x] Calculate the exact packed sample byte count with overflow/resource bounds and reject truncated or oversized sample payloads.
- [x] Require Size array values to be lexical PDF integers rather than accepting real-valued spellings such as 2.0.
- [x] Add tests for unfiltered and FlateDecode sample streams, invalid bit depth, missing Range, zero/noninteger Size, sample length mismatch, component arity, reversed Range, Encode/Decode arity, invalid Order, and cancellation.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: FUNCTIONTYPE 0 SAMPLED STREAM STRUCTURAL VALIDATION IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go 1.26 formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, parsePDFColorSpaceFunctionIntegerArrayContext and validatePDFType0SampledTintFunctionContext; FunctionType 0 dispatch in validatePDFSeparationTintFunctionObjectContext. Tests: render/render_test.go, TestValidatePDFType0SampledTintFunction and expanded TestValidatePDFSeparationTintFunctionObject.
- **Boundary:** FunctionType 0 is restricted to one input dimension (the Separation/Type 3 tint-function use case) and at most 16 output components. Only unfiltered and single FlateDecode streams with direct /Length are supported; DecodeParms and other filters are rejected. Sample streams are bounded to 1 MiB. This validates structure and byte count, not sample interpolation/evaluation. FunctionType 4 calculator streams remain unvalidated beyond the FunctionType marker; tint-function execution remains unimplemented.
- **Next:** Validate FunctionType 4 calculator stream boundaries and a deliberately bounded calculator token grammar; then validate Type 3 child-function compatibility and begin DeviceN color-space resources.
