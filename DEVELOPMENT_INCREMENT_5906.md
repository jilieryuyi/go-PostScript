# Increment 5906 — verify exact-area resampler transpose symmetry

## Change

- Added a non-square 2×3 to 3×2 fractional resampling case that transposes the source and destination dimensions of the existing 3×2 to 2×3 fixture.
- Asserted the exact transposed grayscale samples. This catches accidental horizontal/vertical overlap interchange while keeping the test independent of implementation internals.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
