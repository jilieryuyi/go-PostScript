# Increment 5941 — crop partial image snapshots for document backends

## Change

- Keep ImageOperation.Pixels limited to complete rows supplied by procedure-backed ImageType 1 sources.
- Preserve the original image-to-device matrix and interpolation flag. SVG and PDF now receive the actual available source rows rather than a full-height image containing transparent allocation padding.
- Extend the partial interpolation regression to inspect the embedded SVG PNG dimensions and PDF image resource height, while retaining the raster opacity/transparency assertions.

## Validation

- The latest root debug.log records the focused render test failing during package setup: render/render_test.go:41355 has a missing string-concatenation operator. The test body did not execute. Increment 5941 remains unverified; Increment 5942 fixes this compile blocker.
- **Implementation committed; local validation pending.** The GitHub editing environment cannot execute Go tests.
- Focused command:

```sh
go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1
```
