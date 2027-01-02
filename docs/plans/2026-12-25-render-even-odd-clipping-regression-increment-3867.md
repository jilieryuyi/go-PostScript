# Increment 3867 — render even-odd clipping regression

Date: 2026-12-25

## Goal

Protect PostScript `eoclip` semantics across the existing raster, SVG, and PDF rendering paths. This is a renderer integration regression, not a new operator implementation: the graphics state already records `ClipEvenOdd`, the VM already registers `eoclip`, and the vector serializers already distinguish nonzero and even-odd clipping.

## Change

- Extend the existing `render/render_test.go`; do not add a new test file.
- Use a compound clipping path with two same-direction nested contours. The even-odd rule must leave the inner contour as a hole.
- Verify SVG uses `clip-rule="evenodd"`.
- Verify PDF uses the `W* n` clipping operator sequence.
- Verify raster output paints the ring and leaves the hole transparent.

## Validation

- [ ] `gofmt -w render/render_test.go`
- [ ] `go test ./render`
- [ ] `go test ./... -json -timeout=300s`

The current session can read and write GitHub source files but has no executable repository checkout or shell-backed Go runner. These commands therefore remain pending; no independent test result is claimed. CI is not used as an acceptance gate.

## Status

**IMPLEMENTED / VALIDATION PENDING.** The test is committed in `render/render_test.go`. Conversion work remains higher priority than language-level or coverage completion.
