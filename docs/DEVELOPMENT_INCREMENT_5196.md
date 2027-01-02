## Increment 5196 — bound cancellation latency in PDF resource validation

- Added Context checks inside the per-page font, ExtGState, and image resource loops, in both object-role discovery and page-dictionary consistency validation.
- Cancellation is now observed while processing large individual resource lists, not only at page boundaries and during serialized content-token scanning. This prevents one page with a very large resource dictionary from delaying cancellation until the next page.
- No serialization format, resource naming, object ordering, or validation acceptance rules were changed.
- Existing render cancellation regressions remain the behavioral baseline; a new resource-list-specific regression and exact-revision runtime validation are still pending.
- **Status: IMPLEMENTED / EXACT-REVISION GO VALIDATION PENDING.**
- **Code:** render/pdf.go, validatePDFResourceObjectTypesContext.
- **Validation:** GitHub source diff confirms nine cancellation checks were added across the resource loops. This environment did not execute gofmt, focused tests, go test ./... -json -timeout=300s, or go vet ./....
