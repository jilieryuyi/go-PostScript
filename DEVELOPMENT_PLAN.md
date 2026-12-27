## Increment 4982 — cap cumulative multi-page output

- [x] Add `render.Options.MaxPages` and the `render.ErrTooManyPages` sentinel; reject negative values during render-option preflight.
- [x] Enforce the selected-page ceiling before capturing raster snapshots, serializing SVG page payloads, or retaining PDF page records, including the final undelivered page.
- [x] Expose the same resource guard through CLI `-max-pages`; zero remains unlimited for backwards compatibility.
- [x] Add render and CLI regressions for PNG/JPEG/SVG/PDF pathways, exact-limit success, over-limit rejection, no premature PDF/output file creation, and negative values.
- [x] Document API and CLI behavior.
- [ ] Run `gofmt`, focused render/CLI tests, full `go test ./... -json -timeout=300s`, and `go vet ./...` on this exact revision.
- **Status: IMPLEMENTATION, REGRESSION TESTS, AND DOCUMENTATION COMMITTED / EXACT-REVISION VALIDATION PENDING.** User reported the full suite passed on the previous main revision; that result does not validate this increment.

