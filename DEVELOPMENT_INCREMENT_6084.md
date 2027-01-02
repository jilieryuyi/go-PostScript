# Increment 6084 — fail incomplete PDF visual comparisons

## Change

- In `TestRenderPSamplesPDFVisualReferenceDiagnostics`, a raster comparison error for a selected same-name EPS/PDF pair with matching physical page dimensions now fails that sample with `t.Fatalf`.
- Previously the test only logged the comparison error and returned, allowing the overall diagnostic to pass despite not measuring that selected sample.
- The existing `comparePDFRasterPixels` helper already rejects mismatched raster dimensions and empty images; this change makes the integration test enforce those errors.
- The visual test continues to report RGBA mean absolute error and exact-pixel ratio without imposing an uncalibrated visual-equivalence threshold.

## Validation

Run:

```sh
go test ./render -run '^(TestComparePDFRasterPixels|TestRenderPSamplesPDFVisualReferenceDiagnostics)$' -count=1 -v -timeout=180s
```

The connected GitHub editing environment cannot execute Go tests. No local test pass is claimed.

## Context

- The only tracked root `debug.log` is an older Increment 6005 PNG test result and does not validate this increment.
- Earlier CI runs for commit `b131551` exposed separate VM race-suite failures involving planar `colorimage` continuation/stack restoration and DeviceN descriptor validation, followed by a 10-minute VM timeout. Those failures require a separate production-code investigation.
- The CI run associated with commit `6ed36ec` is pending and has not exposed job results.
