# Development Status

## Latest implementation increment — 3871 (2026-12-25)


- Implemented PostScript setdash graphics-state storage, phase, defensive copies, and gsave/grestore persistence.
- Registered VM setdash for literal/reference-backed arrays, integer/real dash lengths, numeric phase, operand preservation, and typecheck/rangecheck failures.
- Added raster dash splitting across flattened subpaths, odd-pattern repetition, phase wrapping, zero-length dash/gap handling, and closed-path seam continuity.
- Added SVG stroke-dasharray/stroke-dashoffset and PDF d serialization with backend validation.
- Added focused tests in existing graphics/state_test.go, vm/graphics_operator_test.go, and render/render_test.go.
- Known limitation: dash lengths currently operate on device-space flattened geometry; PLRM user-space scaling/nonuniform CTM semantics remain open.
- Runtime validation is pending. This environment can inspect and commit GitHub source but cannot execute gofmt or Go tests.
- Implemented PostScript `setlinejoin` values 0 (miter), 1 (round), and 2 (bevel) in graphics state.
- Added save/restore persistence and paint-operation capture for line joins.
- Added raster join geometry, including miter intersections, default miter-limit fallback to bevel, and bounded offscreen coordinate handling.
- Registered VM `setlinejoin` with integer-only type checks, range checks, and operand preservation on failure.
- Added SVG `stroke-linejoin` and PDF `j` serialization.
- Added tests in existing graphics, VM, and render test files.
- User reports `go test ./... -json -timeout=300s` passed on immediately preceding HEAD `b403a04`, which includes Increment 3869. This does not validate Increment 3870.
- The user first reported `undefined: object` in `operatorSetLineCap`; commit `656a3901` added the import. The user then reported the same unresolved identifier in both `operatorSetLineJoin` and `operatorSetLineCap`, even though GitHub main already contained that import. Defensive follow-up commit `055dd5c8` now uses an explicit `psobject` import alias and updates both `IntegerKind` references. The reported line numbers may correspond to a checkout older than `656a3901`.
- The import/alias fixes and Increment 3870 remain runtime-unvalidated. The user has not yet confirmed a test run after syncing commit 055dd5c8. This session has GitHub source access but no executable local Go checkout, so it cannot run `gofmt` or Go tests.
- PNG/JPEG/SVG/PDF remain PARTIAL overall. Dash patterns, fonts/text, images, and broader PS compatibility remain open. 100% Go statement coverage remains a non-blocking long-term goal.

## Next

1. Run git pull origin main, gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go render/pdf.go render/svg.go render/render_test.go, then run focused and full Go tests on the exact main revision.
2. Resolve any compile/test failures before adding further operators; confirm the earlier psobject alias fix is present in the synchronized checkout.
3. Complete transform-aware user-space dash lengths and phase before marking setdash conformant; then continue the text/font pipeline (findfont, scalefont, setfont, show, stringwidth).
4. Continue prioritizing end-to-end PS/EPS conversion; language and statement coverage are not feature gates.
