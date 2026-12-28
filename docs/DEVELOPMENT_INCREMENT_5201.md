## Increment 5201 — make PDF dictionary token scans cancellable

- Added shared Context checkpoints to the PDF resource validator's dictionary scanners.
- Long literal strings, comments, hex strings, dictionary-key scans, and syntax-position scans now periodically observe cancellation rather than relying only on outer validation-stage checks.
- Added bounded 64 KiB windows for locating the `stream` keyword, preserving a five-byte overlap so tokens crossing a window boundary are not missed.
- Added TestPDFDictionaryCommentScanHonorsCancellation. The fixture expands the catalog dictionary with a 64 KiB PDF comment, updates object offsets and classic xref entries, then verifies that cancellation propagates from the dictionary scan.
- The validator's deferred error handling preserves the original Context error instead of converting cancellation into ErrInvalidOptions.
- **Status: IMPLEMENTED WITH REGRESSION TEST / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go; render/context_cancel_test.go.
- **Validation:** gofmt, focused tests, full go test, and go vet were not run in this environment. Execute them locally before treating this increment as verified.
