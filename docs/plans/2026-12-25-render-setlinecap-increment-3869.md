# Increment 3869 — PostScript stroke line caps

Date: 2026-12-25

## Scope

Implement the Level 1 PostScript `setlinecap` graphics-state parameter for the supported path stroke pipeline.

- 0: butt caps
- 1: round caps
- 2: square caps

## Implementation

- Persist line-cap state in `graphics.State`, `savedGraphicsState`, and `PaintOperation`.
- Rasterize each segment using bounded distance-to-segment tests with the selected endpoint extension; zero-length subpaths produce the corresponding round/square mark and remain invisible with butt caps.
- Clip finite segments against a small expanded device rectangle before converting coordinates to integer bounds.
- Register `setlinecap` in the VM. The operand must be an integer object in the range 0..2; invalid type/range errors leave the operand on the stack.
- Serialize the selected cap with SVG `stroke-linecap` and PDF `J`.

## Tests

- `graphics/state_test.go`: raster endpoint behavior for all three styles, degenerate one-point subpaths, operation snapshot, invalid values, and gsave/grestore.
- `vm/graphics_operator_test.go`: all styles, real-valued operands, out-of-range values, wrong types, and operand preservation.
- `render/render_test.go`: SVG and PDF serialization integration.

## Validation

The user reports `go test ./... -json -timeout=300s` passed on the immediately preceding main revision (HEAD `187e90e`). This does not validate Increment 3869.

This session can modify GitHub source files but has no executable Go checkout. Pending against the current revision:

- [ ] `gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go render/pdf.go render/svg.go render/render_test.go`
- [ ] `go test ./graphics ./vm ./render`
- [ ] `go test ./... -json -timeout=300s`

No current-revision test pass is claimed.

## Status

**IMPLEMENTED / VALIDATION PENDING.** Line joins, dash patterns, and full PLRM stroke conformance remain outside this increment.
