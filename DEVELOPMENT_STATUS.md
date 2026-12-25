# Development Status

## Latest implementation increment — 3870 (2026-12-25)

- Implemented PostScript `setlinejoin` values 0 (miter), 1 (round), and 2 (bevel) in graphics state.
- Added save/restore persistence and paint-operation capture for line joins.
- Added raster join geometry, including miter intersections, default miter-limit fallback to bevel, and bounded offscreen coordinate handling.
- Registered VM `setlinejoin` with integer-only type checks, range checks, and operand preservation on failure.
- Added SVG `stroke-linejoin` and PDF `j` serialization.
- Added tests in existing graphics, VM, and render test files.
- User reports `go test ./... -json -timeout=300s` passed on immediately preceding HEAD `b403a04`, which includes Increment 3869. This does not validate Increment 3870.
- Current revision runtime validation is pending. This session has GitHub source access but no executable local Go checkout, so it cannot run `gofmt` or Go tests.
- PNG/JPEG/SVG/PDF remain PARTIAL overall. Dash patterns, fonts/text, images, and broader PS compatibility remain open. 100% Go statement coverage remains a non-blocking long-term goal.

## Next

1. Run `gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go render/pdf.go render/svg.go render/render_test.go`.
2. Run `go test ./graphics ./vm ./render` and `go test ./... -json -timeout=300s` on the exact current `main` revision.
3. Implement `setdash` and dash-pattern raster/vector serialization, then continue the text/font pipeline (`findfont`, `scalefont`, `setfont`, `show`, `stringwidth`).
4. Continue prioritizing end-to-end PS/EPS conversion; language and statement coverage are not feature gates.
