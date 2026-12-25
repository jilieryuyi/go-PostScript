# Development Status

## Latest implementation increment — 3872 (2026-12-25)

- Updated raster dash traversal to measure segment distance in the user space active when Stroke is executed. Each device-space path vector is mapped through a scale-normalized inverse linear CTM for dash progression, while generated dash endpoints remain in device space. The normalized determinant test preserves well-conditioned small uniform scales.
- Added regression tests for nonuniform x scaling, a sheared CTM, and a small but well-conditioned uniform CTM scale in the existing `graphics/state_test.go`.
- Preserved existing behavior for odd dash arrays, phase wrapping/restart per subpath, zero-length entries/gaps, and closed-path seam handling.
- Known limitation: singular or near-singular CTMs fall back to device-space dash lengths. SVG/PDF still serialize raw dash values against device-space path geometry; transform-aware vector dash output remains open.
- Validation pending for Increment 3872. The user reported `go test ./... -json -timeout=300s` passed on HEAD `bfca522e` immediately before this increment; do not extend that result to the new commits.
- The reported VM `undefined: object` issue is considered resolved for the tested checkout: the full-suite pass on `bfca522e` includes the explicit `psobject` alias fix.

## Recent implementation history

- **3871 — `setdash`:** graphics-state dash array/phase, save/restore, VM operator, raster dash splitting, SVG/PDF dash serialization, and grouped graphics/VM/render tests. User-reported full-suite pass on HEAD `bfca522e`.
- **3870 — `setlinejoin`:** miter/round/bevel joins, raster geometry, VM operator, SVG/PDF serialization, and grouped tests. Included in the later user-reported full-suite pass.
- **3869 — `setlinecap`:** butt/round/square caps, bounded segment rasterization, VM operator, SVG/PDF serialization, and grouped tests.
- **3868 — `eofill`:** even-odd raster fill and SVG/PDF preservation.

## Product status

- PS/EPS to PNG, JPEG, PDF, and SVG remains **PARTIAL** overall. Continue validating each output with integration tests and real rendered behavior, not merely successful writes.
- Highest-value open areas include transform-aware vector dash output, text/font rendering, image operators, multi-page PS handling, and broader real-document compatibility.
- 100% Go statement coverage remains a continuous quality objective, not a feature gate.

## Next

1. Pull the latest main and run gofmt plus focused graphics/VM/render tests and the full suite for Increment 3872.
2. Complete transform-aware dash representation in SVG/PDF so raster and vector backends agree under nonuniform CTMs.
3. Continue the text/font rendering pipeline and end-to-end PS/EPS conversion coverage.
