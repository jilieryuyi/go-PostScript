## Increment 5262 — validate PDF font-selection operands

- [x] Require Tf to occur inside a BT/ET text object with a PDF resource-name operand followed by a numeric font-size operand.
- [x] Reject missing font names, numeric names, missing sizes, and nonnumeric sizes during serialized content validation.
- [x] Preserve the existing page-local font-resource lookup, so syntactically valid Tf operands must still resolve to a font actually present on that page.
- [x] Add direct structural-validator cases for valid and malformed Tf operands and update typed text-operand fixtures to match the validator contract.
- [x] Preserve context cancellation errors while validating TJ array contents instead of collapsing cancellation into ErrInvalidOptions.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** GitHub source editing cannot execute Go commands; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext and validatePDFTJArrayOperandContext; render/render_test.go, TestValidatePDFContentObjectNesting and TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Compatibility:** Font-size operands remain numeric rather than constrained to positive values; page-local resource validation continues to enforce actual font existence.
- **Next:** Audit and test text operand arity for the remaining PDF text operators, then continue resource-validation integration and local Go 1.26 verification.

