## Increment 5197 — bound cancellation latency in PDF object indexing

- Added periodic Context checks while constructing and indexing indirect-object extents, validating page-tree Kids entries, and scanning page-tree/resource dictionaries.
- Object-table and page-list loops now observe cancellation at bounded intervals; large dictionary scans check every 4096 byte positions.
- Added a deterministic regression using a Context that cancels on the second Err check, proving cancellation interrupts a large xref object-index loop rather than waiting for the loop to finish.
- No PDF syntax acceptance, xref ordering, resource naming, or serialized output behavior was intentionally changed.
- **Status: IMPLEMENTED WITH REGRESSION TEST / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go, validatePDFResourceObjectTypesContext; render/context_cancel_test.go, TestPDFResourceValidationCancelsDuringLargeObjectIndex.
- **Validation:** source changes and regression test are committed. This GitHub editing environment did not execute gofmt, focused tests, go test ./... -json -timeout=300s, or go vet ./....
