## Increment 5264 — isolate PDF content-stream operator operands

- [x] Track operands from the immediately preceding operator boundary rather than indexing backward through the entire token stream.
- [x] Recognize the standard PDF content-stream operator vocabulary so graphics, path, color, marked-content, compatibility, and text operators delimit operand groups.
- [x] Require exact operand counts and types for Tc/Tw/Tz/TL/Ts/Tr, Td/TD, Tm, Tf, Tj/TJ, and the single-/double-quote text-show operators.
- [x] Reject text operands borrowed across operators and reject surplus operands on the targeted text operators.
- [x] Add direct structural-validator and PDF-builder regression cases for cross-operator operand reuse and surplus matrix operands.
- [x] Normalize the combined valid TJ fixture to the tokenizer's opaque typed-array representation.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... using Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go command has been executed; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext and isPDFContentOperatorToken; render/render_test.go, TestValidatePDFContentObjectNesting and TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Boundary:** This increment validates operand grouping for the text operators under active validation. It does not claim complete semantic validation of every PDF content operator's operand signature.
- **Next:** Review compatibility-section handling and full operator operand signatures, then continue serialized PDF resource/text integration and local Go 1.26 verification.

