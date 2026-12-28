## Increment 5273 — FunctionType 4 calculator tint-function stream validation

- [x] Replace FunctionType 4's previous type-only acceptance with Domain/Range and stream validation.
- [x] Require a one-dimensional finite Domain and a Range vector matching the alternate color-space component count; reject reversed Range pairs and duplicate parameter keys.
- [x] Decode only bounded unfiltered or single-FlateDecode streams with direct /Length; reject DecodeParms, unsupported filters, incorrect stream lengths, and trailing stream-object data.
- [x] Validate a deliberately bounded calculator-program lexical subset: one outer procedure, balanced nested procedures, whitespace/comments, finite PDF numeric tokens, booleans, and an explicit allowlist of standard calculator operators.
- [x] Bound calculator source to 1 MiB, token count to 4096, token length to 128 bytes, and nested procedure depth to 32; honor context cancellation.
- [x] Reject unknown names/operators, strings, arrays, dictionaries, unbalanced braces, excessive nesting, and non-trivia tokens after the outer procedure.
- [x] Add tests for plain/FlateDecode programs, empty procedures, nested procedures/comments, unbalanced programs, unknown operators, trailing tokens, nesting/token-length/token-count limits, Range arity, unsupported filters, and cancellation.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: FUNCTIONTYPE 4 STREAM AND BOUNDED LEXICAL VALIDATION IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go 1.26 formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, isPDFCalculatorFunctionOperator, validatePDFCalculatorProgramContext, validatePDFType4CalculatorTintFunctionContext, and FunctionType 4 dispatch in validatePDFSeparationTintFunctionObjectContext. Tests: render/render_test.go, TestValidatePDFType4CalculatorTintFunction.
- **Boundary:** This is lexical/structural validation only; calculator stack semantics, operand counts, runtime execution, and output-value verification are not implemented. The accepted operator set is an explicit subset. Streams are restricted to direct /Length and either no filter or FlateDecode; DecodeParms and other filters are rejected. Calculator program and decoded stream data are each bounded to 1 MiB.
- **Next:** Add calculator stack-effect analysis for the accepted operator subset and verify that each reachable execution path leaves exactly the required output component count; then validate FunctionType 3 child-function input/output compatibility and begin DeviceN resource definitions.
