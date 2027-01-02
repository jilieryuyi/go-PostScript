# Increment 5909 — cover fractional upscaling on both axes

## Change

- Added a non-uniform 2×2 grayscale source enlarged to 3×3, exercising fractional source-pixel footprints on both axes.
- Exact expected output `[0, 30, 60, 60, 105, 150, 120, 180, 240]` checks all nine output pixels, including intermediate blends and preserved corner values.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
