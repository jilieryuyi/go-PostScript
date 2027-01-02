# Increment 3870 — PostScript stroke line joins

Date: 2026-12-25

## Scope

Implement the Level 1 PostScript `setlinejoin` graphics-state parameter:

- 0: miter
- 1: round
- 2: bevel

## Implementation

- Persist line join in graphics state, save/restore snapshots, and paint-operation records.
- Rasterize outer join wedges for bevel and miter joins; use a disk for round joins.
- Apply the default miter limit of 10 and fall back to bevel when the computed miter exceeds it. Bound offscreen join geometry before converting raster bounds to integers.
- Register `setlinejoin` in the VM with integer-only operand validation, range checks, and operand preservation on failure.
- Serialize SVG `stroke-linejoin` and PDF `j`.

## Tests

- `graphics/state_test.go`: miter/round/bevel raster geometry, operation snapshot, invalid values, and save/restore.
- `vm/graphics_operator_test.go`: legal values, real-valued operand, out-of-range operand, wrong type, and operand preservation.
- `render/render_test.go`: SVG and PDF serialization integration.

## Validation

The user reports `go test ./... -json -timeout=300s` passed on the immediately preceding main revision (HEAD `b403a04`), which includes Increment 3869. This does not validate Increment 3870.

This session has GitHub source access but no executable Go checkout. Pending against current main:

- [ ] `gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go render/pdf.go render/svg.go render/render_test.go`
- [ ] `go test ./graphics ./vm ./render`
- [ ] `go test ./... -json -timeout=300s`

No current-revision test pass is claimed.

## Status

**IMPLEMENTED / VALIDATION PENDING.** Acute-angle joins, configurable miter limits, dash patterns, and complete PLRM stroke conformance remain open.
