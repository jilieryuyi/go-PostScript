# Increment 5943 — correct partial image regression geometry

## Finding

- The latest root `debug.log` shows that the focused render package test now compiles and executes, but `TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque` fails its first complete-row pixel assertion: the pixel is transparent.
- The test's original ImageMatrix `[1 0 0 -2 0 4]` maps the available first source row away from the expected top output rows. This is a fixture-coordinate error, not evidence that the interpolation implementation failed.

## Change

- Change the test ImageMatrix to `[1 0 0 0.5 0 0]`. Its inverse maps the two-row source over the four output rows without reflection: the supplied first source row covers output rows 0–1, while the unavailable second row covers rows 2–3.
- Keep the existing raster opacity/transparency checks and SVG/PDF snapshot checks unchanged.

## Validation

- The fixture correction is committed, but the GitHub editing environment cannot execute Go tests. Re-run:

```sh
go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1
```
