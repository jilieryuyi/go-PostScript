## Increment 5203 — exercise cancellation during PDF resource comparisons

- Added TestPDFBytesEqualHonorsCancellationAfterProgress using a 256 KiB resource comparison and deterministic cancellation at the next chunk boundary.
- Added TestPDFFlateSampleComparisonHonorsCancellationDuringRead using a real zlib-compressed sample payload; cancellation is injected through the Context-aware reader while decoded bytes are being consumed.
- These tests protect the cancellation behavior used by large ToUnicode CMap payload comparisons and image Flate sample validation without changing the production decoding format or resource semantics.
- **Status: IMPLEMENTED WITH REGRESSION TESTS / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/context_cancel_test.go.
- **Validation:** gofmt, focused tests, full go test, and go vet were not run in this environment.
