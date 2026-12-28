## Increment 5263 — tighten PDF text rendering mode validation

- [x] Enforce the PDF text rendering mode (Tr) integer domain: values must be integers from 0 through 7 inclusive.
- [x] Keep Tc/Tw/Tz/TL/Ts numeric validation separate from Tr's stricter integer/range contract.
- [x] Add structural validator cases for Tr's upper bound, negative values, values above the range, and fractional values.
- [x] Add PDF builder integration cases for out-of-range and fractional Tr values.
- [x] Correct the combined valid text-operator fixture so the double-quote operator receives exactly its two numeric operands followed by the string operand.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go command has been executed in this environment; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext and validPDFIntegerTokenInRange; render/render_test.go, TestValidatePDFContentObjectNesting and TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Compatibility:** This validates the PDF-specified Tr domain without imposing additional positivity restrictions on font size or other numeric text-state values.
- **Next:** Continue reviewing content-stream operand boundaries and PDF text-state/resource interactions, then perform full local Go 1.26 verification when a Go execution environment is available.

