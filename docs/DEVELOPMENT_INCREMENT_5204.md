## Increment 5204 — reduce PDF indirect-object cache overhead

- Replaced the per-validation map[int][]byte object-body cache with a direct-indexed [][]byte cache. PDF object numbers are already dense and bounded by the validated xref table, so the indexed representation avoids map hashing and per-entry bucket overhead when shared fonts, ToUnicode CMaps, images, and masks are revisited across pages.
- Added an explicit Context check at the start of every objectBody lookup, including cache hits, so cancellation is not bypassed by a warm shared-resource cache.
- Existing multipage/shared-resource regression coverage includes shared fonts, shared ToUnicode streams, shared images, soft masks, and page-local resource bindings.
- **Status: IMPLEMENTED; existing regression coverage identified; exact-revision Go validation pending.**
- **Code:** render/pdf.go.
- **Validation:** gofmt, focused tests, full go test, and go vet were not run in this environment.
