# Increment 3874 — native cubic Bezier dash splitting

Date: 2026-12-25

## Motivation

Increment 3873 made vector dash runs transform-aware but generated those runs from flattened points. That discarded the native cubic commands already preserved by the graphics path model.

## Implementation

- Route subpaths with native `PathSegmentCubic` commands through a curve-aware dash splitter.
- Compute the user-space speed of a cubic derivative through the inverse linear CTM.
- Integrate speed using adaptive Simpson quadrature.
- Locate each dash boundary by bounded bisection over the cubic parameter.
- Split the cubic with de Casteljau subdivision and preserve the resulting `PathSegmentCubic` command in each run.
- Also flatten each split cubic into `Points` so raster painting continues to use its existing polyline geometry.
- Keep line-only paths on the existing line splitter.

## Tests

- `graphics/state_test.go`: `TestDashPathPreservesAndSplitsNativeBezierSegments` and `TestCubicSubsegmentMatchesOriginalCurveInterval`.
- `render/render_test.go`: `TestVectorDashRunsPreserveBezierCommands`, asserting SVG `C` and PDF `c` output for dashed curves.

## Known limitations

- Cubic arc length has no general elementary closed form; the implementation uses adaptive numerical integration and bounded bisection, so boundaries are accurate to a numerical tolerance rather than symbolically exact.
- Near-singular CTMs retain the device-space fallback.
- Existing raster stroke geometry still uses flattened points; only vector path serialization retains the split cubic segments.

## Validation

The user reported `go test ./... -json -timeout=300s` passed immediately before Increment 3874. Run after syncing:
```sh
gofmt -w graphics/state.go graphics/state_test.go render/render_test.go
go test ./graphics ./render
go test ./... -json -timeout=300s
```
Do not mark Increment 3874 tested until this exact revision passes.
