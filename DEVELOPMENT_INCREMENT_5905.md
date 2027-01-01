# Increment 5905 — fractional two-axis and upscaling resampler coverage

## Change

- Added a non-square 3×2 to 2×3 case with fractional source coverage along both axes and exact expected grayscale samples.
- Added constant-plane upscaling coverage to verify that resampling does not introduce intensity changes.
- Added source and reference dimension-overflow rejection cases to verify validation occurs before allocation or indexing.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
