# Development increment — mixed planar 12-bit procedure EOF combinations

Date: 2026-12-30

## Evidence

The supplied root `debug.log` confirms the prior ImageType 1 partial-row test passed in 3.434s and its red/green/blue procedure-position matrix passed in 0.498s; both commands exited 0.

## Change

Added `TestRenderEPSPlanarColorImage12BitMixedSourcesPartialRowEOFAcrossBackends` in `render/colorimage_planar_12bit_partial_row_test.go`. It covers all six non-empty masks of procedure-backed component planes. Procedure sources deliver a complete 12-bit scanline, a partial next scanline, and explicit EOF; string-backed planes still provide both rows.

Every combination checks PNG/SVG pixels and transparency, JPEG white-background compositing, PDF DeviceRGB samples, and PDF soft-mask samples. No production code changed because the supplied tests pass and this increment adds missing mixed-source EOF coverage.

## Validation

Pending local execution:

```sh
go test ./render -run '^(TestRenderEPSPlanarColorImage12BitMixedSourcesPartialRowEOFAcrossBackends|TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends)$' -count=1 -timeout=60s
```
