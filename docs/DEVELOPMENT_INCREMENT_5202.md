## Increment 5202 — make PDF trivia and direct stream-length parsing cancellable

- Added skipPDFTriviaContext while preserving skipPDFTrivia as a compatibility wrapper.
- Added parsePDFDirectLengthContext while preserving parsePDFDirectLength as a compatibility wrapper.
- Long PDF whitespace/comment runs, decimal length tokens, and adjacent dictionary name tokens now periodically check Context.
- Routed PDF resource validation's trivia skipping and direct stream-length parsing through Context-aware helpers. Cancellation is retained by the validator's deferred error path rather than being downgraded to malformed-PDF errors.
- Added TestPDFTriviaScannerHonorsCancellationInsideLongComment and TestPDFDirectLengthParserHonorsCancellationInsideComment, each using a deterministic cancellation Context and a 32 KiB comment.
- **Status: IMPLEMENTED WITH REGRESSION TESTS / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go; render/context_cancel_test.go.
- **Validation:** gofmt, focused tests, full go test, and go vet were not run in this environment.
