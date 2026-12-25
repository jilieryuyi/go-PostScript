# Development Status

## Latest implementation increment — 3873 (2026-12-25)

- Added `StrokeCTM` to immutable graphics paint-operation snapshots.
- Extracted the shared CTM-aware dash splitter as `graphics.DashPath`; raster and vector backends now use the same user-space distance metric and phase restart per subpath. The exported helper rejects negative/non-finite patterns, all-zero patterns, and non-finite phases.
- SVG and PDF now emit explicit dash runs in transformed device-space geometry rather than serializing the original dash array against already transformed paths.
- Updated existing render tests to assert explicit dash-run geometry and added nonuniform CTM integration coverage for both SVG and PDF. Added graphics-level invalid-input tests for the exported helper.
- Known limitation: dashed vector paths use flattened points, so Bezier dash boundaries are approximated by the path flattener. Singular/near-singular CTMs fall back to device-space dash lengths. This does not change stroke-width or general CTM semantics.
- Validation pending for Increment 3873. The user reported `go test ./... -json -timeout=300s` passed on HEAD `dc2fd54b` immediately before this increment; that result validates Increment 3872 only.

## Recent implementation history

- **3872 — user-space raster dash metric:** raster dash lengths now use the inverse stroke-time CTM; tests cover nonuniform scaling, shear, and small uniform scale. User-reported full-suite pass on HEAD `dc2fd54b`.
- **3871 — `setdash`:** graphics-state dash array/phase, save/restore, VM operator, raster splitting, and vector serialization.
- **3870 — `setlinejoin`:** miter/round/bevel joins, raster geometry, VM operator, SVG/PDF serialization.
- **3869 — `setlinecap`:** butt/round/square caps, bounded segment rasterization, VM operator, SVG/PDF serialization.
- **3868 — `eofill`:** even-odd raster fill and SVG/PDF preservation.
- The earlier VM `undefined: object` compile issue is resolved in the user-tested checkout: the full-suite pass on HEAD `bfca522e` included the explicit `psobject` alias fix.

## Product status

- PS/EPS to PNG, JPEG, PDF, and SVG remains **PARTIAL** overall. Continue validating each output with integration tests and real rendered behavior, not merely successful writes.
- Remaining priorities include exact dashed Bezier handling, singular CTM semantics, text/font rendering, image operators, multi-page PS handling, and real-document compatibility.
- 100% Go statement coverage remains a continuous quality objective, not a feature gate.

## Next

1. Pull the latest main and run gofmt plus focused graphics/render tests and the full suite for Increment 3873.
2. Improve dashed Bezier output to preserve cubic geometry while locating dash boundaries along the curve.
3. Continue the text/font rendering pipeline and end-to-end PS/EPS conversion coverage.
