# Increment 5908 — cover fractional downsampling on both axes

## Change

- Added a non-square 4×3 to 2×2 grayscale case with non-uniform source samples.
- The vertical destination footprints are fractional while both axes are downsampled; exact expected values `[55, 115, 210, 165]` check all four destination pixels.
- This complements the existing mixed-scale and two-axis upscaling coverage.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
