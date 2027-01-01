# Increment 5906 — verify exact-area resampler transpose symmetry

## Change

- Added a non-square 2×3 to 3×2 fractional resampling case that transposes the source and destination dimensions of the existing 3×2 to 2×3 fixture.
- Asserted the exact transposed grayscale samples. This catches accidental horizontal/vertical overlap interchange while keeping the test independent of implementation internals.

## Validation

The user-provided root `debug.log` confirms the focused resampler and real EPS PDF/PNG comparison command passed (`render 3.737s`, exit 0):

`go test ./render -run '^(TestAreaAverageGrayForReference|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)
 -count=1 -timeout=120s`
