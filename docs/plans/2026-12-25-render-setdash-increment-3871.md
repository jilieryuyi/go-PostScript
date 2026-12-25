# Increment 3871 — PostScript setdash

Date: 2026-12-25

## Scope

Implement the useful setdash rendering slice across graphics state, VM dispatch, raster output, SVG, and PDF without claiming full PLRM conformance.

## Changes

- graphics.State stores a copied dash array and phase; Dash returns a detached copy.
- gsave/grestore snapshots preserve dash settings.
- PaintOperation captures dash parameters for vector backends.
- VM setdash reads literal/reference-backed arrays, accepts integer and real values, checks operand types and ranges, and retains operands on failure.
- Raster strokes are split into continuous painted runs. Odd-length patterns are doubled, phase wraps modulo total pattern length and restarts for each subpath, zero-length gaps do not create false caps, and closed-path seam runs are rejoined.
- SVG emits stroke-dasharray and stroke-dashoffset; PDF emits the d dash operator.

## Tests added

- graphics/state_test.go: phase and negative phase, visible gaps, state save/restore, empty patterns, invalid lengths/phases, odd patterns, closed paths, and zero-length gaps.
- vm/graphics_operator_test.go: valid arrays, real values, empty pattern, wrong operand types, negative lengths, all-zero patterns, and operand preservation.
- render/render_test.go: SVG/PDF dash array and phase serialization.

## Known limitations

- The current path representation stores device-space flattened points. Dash distances are presently interpreted against device-space segment lengths. Correct user-space distances under scaling and nonuniform CTMs require transform-aware dash traversal.
- The existing renderer has a single-page conversion scope and does not yet cover all stroke-related operators.
- Implementation and tests are committed but not runtime-validated in this environment.

## Validation

Pending:
```sh
gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go render/pdf.go render/svg.go render/render_test.go
go test ./graphics ./vm ./render
go test ./... -json -timeout=300s
```

Do not mark tested/conformant until these commands pass on the exact revision.
