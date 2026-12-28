## Increment 5261 — preserve and validate PDF text-show operands

- [x] Add an opt-in PDF content tokenizer mode that retains literal/hex strings, arrays, and dictionaries as opaque typed operands while keeping existing resource-token consumers unchanged.
- [x] Validate Tj and single-quote operators require a literal or hexadecimal string operand.
- [x] Validate TJ requires an array containing only strings and numeric kerning adjustments; reject names, nested arrays, and dictionaries.
- [x] Validate the double-quote operator requires two numeric operands followed by a string operand, in the specified order.
- [x] Add PDF builder regression cases for valid and malformed text-show operands.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** Remote source edits were made through GitHub; no local formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, pdfContentTokensModeContext, validatePDFContentObjectNestingContext, validatePDFTJArrayOperandContext; render/render_test.go, TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Compatibility:** Existing image/font/alpha resource validators retain the legacy token view. Typed operand tokens are used only by PDF structural/text validation.
- **Next:** Validate Tf font-name and size operands and strengthen numeric text-state operand handling, then run the complete Go 1.26 local verification suite.

