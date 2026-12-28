## Increment 5199 — make PDF object extent sorting cancellable

- Replaced the non-interruptible standard-library slice sort in PDF object extent validation with an in-place heapsort.
- The sorter preserves ascending physical-offset ordering, uses O(1) auxiliary memory, and checks Context cancellation periodically during heap construction and extraction.
- Promoted the PDF object extent record to package scope so the sorting primitive can be tested directly.
- Added TestPDFObjectExtentSortHonorsCancellation and TestPDFObjectExtentSortOrdersByPhysicalOffset.
- Duplicate physical offsets remain rejected by the existing validation stage; this change does not alter PDF acceptance rules or serialized output.
- **Status: IMPLEMENTED WITH REGRESSION TESTS / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go, sortPDFObjectExtentsContext; render/context_cancel_test.go, PDF object extent sorting tests.
- **Validation:** source and tests are committed. This environment did not execute gofmt, focused tests, go test ./... -json -timeout=300s, or go vet ./....
