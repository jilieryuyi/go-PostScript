# Increment 5941 — crop partial image snapshots for document backends

## Change

- Keep ImageOperation.Pixels limited to complete rows supplied by procedure-backed ImageType 1 sources.
- Preserve the original image-to-device matrix and interpolation flag. SVG and PDF now receive the actual available source rows rather than a full-height image containing transparent allocation padding.
- Extend the partial interpolation regression to inspect the embedded SVG PNG dimensions and PDF image resource height, while retaining the raster opacity/transparency assertions.

## Validation

- The current root debug.log contains only checkout/pull output and ends with exit 1; it contains no Go test invocation or test result. Increment 5940 therefore remains locally unverified.
- **Implementation committed; local validation pending.** The GitHub editing environment cannot execute Go tests.
- Focused command:

```sh
go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1
```
