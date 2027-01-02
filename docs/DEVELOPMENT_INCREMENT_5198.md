## Increment 5198 — make PDF page-tree Kids parsing cancellable

- Added a Context-aware PDF page-tree /Kids parser while preserving the existing context-free helper as a compatibility wrapper.
- The parser checks cancellation while consuming large reference arrays, scanning long tokens, and skipping long comments; cancellation errors are propagated instead of being converted into generic malformed-PDF errors.
- Wired the PDF resource validator to use the Context-aware parser.
- Added TestPDFPageKidsParserCancelsDuringLargeReferenceArray with a deterministic cancellation Context and a large synthetic reference array.
- No page-tree grammar, accepted reference format, or serialized PDF output was intentionally changed.
- **Status: IMPLEMENTED WITH REGRESSION TEST / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go, parsePDFPageKidsArrayContext and validatePDFResourceObjectTypesContext; render/context_cancel_test.go, TestPDFPageKidsParserCancelsDuringLargeReferenceArray.
- **Validation:** source and test changes are committed. This environment did not execute gofmt, focused tests, go test ./... -json -timeout=300s, or go vet ./....
