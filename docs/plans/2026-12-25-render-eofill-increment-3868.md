# Increment 3868 — PostScript even-odd fill across rendering backends

Date: 2026-12-25

## Goal

Implement the commonly used PostScript `eofill` operator consistently in the raster, SVG, and PDF renderers. The existing `fill` operator retains nonzero winding semantics.

## Implementation

- Add a fill rule to immutable `graphics.PaintOperation` snapshots.
- Share the existing scanline fill pipeline and select either nonzero winding or even-odd crossing parity.
- Register `eofill` in the VM graphics operator set.
- Emit SVG `fill-rule="evenodd"` and PDF `f*` for even-odd fills.
- Keep ordinary fills serialized as SVG `nonzero` and PDF `f`.

## Regression coverage

- Graphics unit test: two same-direction nested contours paint the ring but leave the inner region transparent; the recorded paint operation retains the even-odd rule.
- End-to-end PS/EPS test: execute `eofill` through the VM and assert raster pixels, SVG fill rule, and PDF fill operator.

## Validation

The user reported `go test ./... -json -timeout=300s` passed on the immediately preceding main revision (HEAD `0087510e`). That result does not cover this increment.

This session has GitHub source-file access but no executable Go checkout. The following commands remain pending for the new revision:

- [ ] `gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go render/pdf.go render/svg.go render/render_test.go`
- [ ] `go test ./graphics ./vm ./render`
- [ ] `go test ./... -json -timeout=300s`

No pass is claimed for Increment 3868 until those commands are run.

## Status

**IMPLEMENTED / VALIDATION PENDING.** PNG/JPEG raster rendering and SVG/PDF vector serialization now include the even-odd fill semantics for the supported path subset. All four output formats remain PARTIAL overall.
