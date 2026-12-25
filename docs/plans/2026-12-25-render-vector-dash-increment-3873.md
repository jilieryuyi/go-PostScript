# Increment 3873 — CTM-aware vector dash runs

Date: 2026-12-25

## Motivation

The graphics path is stored in device-space coordinates. Emitting the original PostScript dash array directly as SVG `stroke-dasharray` or PDF `d` therefore measures the pattern in the wrong metric under nonuniform CTMs.

## Implementation

- Preserve the stroke-time CTM in each `graphics.PaintOperation`.
- Extract the raster dash splitter into `graphics.DashPath(path, pattern, phase, ctm)` and reject invalid public pattern/phase inputs.
- Use the same helper in raster, SVG, and PDF output paths.
- SVG/PDF now receive explicit on-runs as independent subpaths, with line caps/joins applied by the normal stroke operation.
- Empty dash arrays continue to mean solid strokes; vector validation still rejects invalid/all-zero patterns.

## Tests

Updated/added in `render/render_test.go`:
- `TestVectorBackendsPreserveStrokeDash` now checks explicit runs and phase.
- `TestVectorDashRunsRespectNonUniformCTM` checks x2 horizontal scaling in SVG and PDF.
- `TestDashPathRejectsInvalidPatternsAndPhase` covers negative, non-finite, and all-zero helper inputs.

## Known limitations

- Explicit dashed vector runs use flattened `Subpath.Points`; Bezier curves are therefore approximated by the existing flattening tolerance rather than emitted as exact cubic segments.
- Singular or near-singular CTMs use the existing device-space fallback.
- General stroke width/CTM semantics are unchanged.

## Validation

The user reported `go test ./... -json -timeout=300s` passed on HEAD `dc2fd54b` immediately before this increment. Run after syncing:
```sh
gofmt -w graphics/state.go render/svg.go render/pdf.go render/render_test.go
go test ./graphics ./render
go test ./... -json -timeout=300s
```
Do not mark Increment 3873 tested until this exact revision passes.
