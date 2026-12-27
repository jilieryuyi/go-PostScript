## Increment 4983 — cap cumulative encoded output bytes

- [x] Add `render.Options.MaxOutputBytes` and `render.ErrOutputTooLarge`; reject negative limits during option validation.
- [x] Enforce cumulative byte budgets for single-page PNG/JPEG/SVG/PDF writer APIs, multi-page PNG/JPEG/SVG collection APIs, and callback-based PNG/JPEG/SVG page delivery.
- [x] Check the complete serialized PDF size before writing it; preserve the existing context-aware output writer and short-write behavior.
- [x] Expose `-max-output-bytes` in the CLI and reject negative values during preflight.
- [x] Add regressions for all four backends, cumulative multi-page output, negative values, and CLI no-install behavior after limit rejection.
- [x] Document the API, CLI, partial-writer behavior, and the current PDF serialization memory limitation.
- [ ] Run `gofmt`, focused render/CLI tests, full `go test ./... -json -timeout=300s`, and `go vet ./...` on this exact revision.
- **Status: IMPLEMENTATION, REGRESSION TESTS, AND DOCUMENTATION COMMITTED / EXACT-REVISION VALIDATION PENDING.** User-reported full-suite success applies to the preceding revision only.

## Increment 4982 — cap cumulative multi-page output

- [x] Add `render.Options.MaxPages` and the `render.ErrTooManyPages` sentinel; reject negative values during render-option preflight.
- [x] Enforce the selected-page ceiling before capturing raster snapshots, serializing SVG page payloads, or retaining PDF page records, including the final undelivered page.
- [x] Expose the same resource guard through CLI `-max-pages`; zero remains unlimited for backwards compatibility.
- [x] Add render and CLI regressions for PNG/JPEG/SVG/PDF pathways, exact-limit success, over-limit rejection, no premature PDF/output file creation, and negative values.
- [x] Document API and CLI behavior.
- [ ] Run `gofmt`, focused render/CLI tests, full `go test ./... -json -timeout=300s`, and `go vet ./...` on this exact revision.
- **Status: IMPLEMENTATION, REGRESSION TESTS, AND DOCUMENTATION COMMITTED / EXACT-REVISION VALIDATION PENDING.** User reported the full suite passed on the previous main revision; that result does not validate this increment.

