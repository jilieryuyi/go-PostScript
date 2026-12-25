# Development Status

## Latest implementation increment — 3874 (2026-12-25)

- `graphics.DashPath` now detects native `PathSegmentCubic` commands and splits the original cubic curves rather than only splitting their flattened points.
- Cubic arc length is measured in user space by adaptive Simpson integration of the CTM-adjusted derivative. Dash boundaries are mapped back to curve parameters by bounded bisection and the curve is split with de Casteljau subdivision.
- Each resulting dash run retains its native cubic command and also carries flattened points for raster painting. SVG/PDF therefore serialize cubic `C/c` commands instead of polyline approximations.
- Added `TestDashPathPreservesAndSplitsNativeBezierSegments` and `TestCubicSubsegmentMatchesOriginalCurveInterval` in `graphics/state_test.go`, plus `TestVectorDashRunsPreserveBezierCommands` in `render/render_test.go`.
- Known limitation: arc length is numerical, not a symbolic closed form; parameter inversion uses bounded iterations. Near-singular CTMs retain the device-space fallback.
- Validation pending for Increment 3874. The user reported `go test ./... -json -timeout=300s` passed on Increment 3873 immediately before this change; that result does not validate Increment 3874.

## Recent implementation history

- **3873 — CTM-aware vector dash runs:** shared user-space dash splitting for Raster/SVG/PDF, with explicit vector runs and invalid-input validation. User-reported full-suite pass immediately before Increment 3874.
- **3872 — user-space raster dash metric:** inverse stroke-time CTM for raster dash lengths; tests cover nonuniform scaling, shear, and small uniform scale.
- **3871 — `setdash`:** graphics-state dash array/phase, save/restore, VM operator, raster splitting, and vector serialization.
- **3870 — `setlinejoin`:** miter/round/bevel joins, raster geometry, VM operator, SVG/PDF serialization.
- **3869 — `setlinecap`:** butt/round/square caps, bounded segment rasterization, VM operator, SVG/PDF serialization.
- **3868 — `eofill`:** even-odd raster fill and SVG/PDF preservation.

## Product status

- PS/EPS to PNG, JPEG, PDF, and SVG remains **PARTIAL** overall. Continue validating each output with integration tests and real rendered behavior.
- Remaining priorities include text/font rendering, image operators, singular CTM semantics, multi-page PS handling, and real-document compatibility.
- 100% Go statement coverage remains a continuous quality objective, not a feature-development gate.

## Next

1. Pull the latest main and run gofmt plus focused graphics/render tests and the full suite for Increment 3874.
2. Continue the text/font rendering pipeline, beginning with font lookup/scaling/selection and text-show/string-width operators.
3. Add end-to-end conversion fixtures for real PS/EPS documents and inspect rendered output quality.
