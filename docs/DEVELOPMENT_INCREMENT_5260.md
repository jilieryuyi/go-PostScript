## Increment 5260 — validate numeric PDF text operands

- [x] Extend PDF text-operator structural validation to reject missing or nonnumeric operands for Tc, Tw, Tz, TL, Tr, and Ts.
- [x] Require two numeric operands for Td and TD, and six numeric operands for Tm.
- [x] Keep these operators restricted to BT/ET text objects.
- [x] Add table-driven negative regressions for missing operands, wrong operand types, and incomplete text matrices in the existing render test file.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** GitHub source editing cannot execute Go commands; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext; render/render_test.go, TestValidatePDFContentObjectNesting.
- **Boundary:** This increment validates numeric operand contracts for text-state and text-positioning operators. Text-string and TJ-array operands require a tokenizer representation that preserves composite operands and are not claimed as validated here.
- **Next:** Extend PDF content tokenization to preserve typed string/array operands, then validate Tj, TJ, single-quote, and double-quote operand contracts without mistaking string contents or array members for operators.

