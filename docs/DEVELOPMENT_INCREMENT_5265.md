## Increment 5265 — validate PDF graphics, path, color, and compatibility operands

- [x] Validate fixed-arity graphics and path operators including cm, m, l, c, v, y, and re.
- [x] Validate line-cap and line-join enum operands, grayscale/RGB/CMYK component arity, and RGB/CMYK component ranges.
- [x] Validate dash-pattern arrays as numeric, nonnegative sequences and preserve cancellation while tokenizing them.
- [x] Validate resource-name operands for ri/gs/sh/Do and marked-content operand shapes for BMC/BDC/MP/DP.
- [x] Validate Type 3 d0/d1 numeric operand counts.
- [x] Implement BX/EX compatibility-section depth tracking and allow unknown bare-word extension operators inside a compatibility section without treating them as ordinary operands.
- [x] Add structural and PDF-builder regression cases for malformed graphics operands, dash arrays, color components, Type 3 operators, and compatibility sections.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go command has been executed; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext, validatePDFDashArrayOperandContext, allPDFNumberOperandsInRange, and isPDFBareWordToken; render/render_test.go, TestValidatePDFContentObjectNesting and TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Boundary:** This increment validates selected fixed-arity operators and compatibility delimiters; variable-arity color operators and the complete semantics of every graphics operator remain outside this pass.
- **Next:** Audit variable-arity color operators (SC/SCN/sc/scn), marked-content property dictionaries, and page-local resource resolution under compatibility sections.

