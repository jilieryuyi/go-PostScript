# Increment 5908 — cover fractional downsampling on both axes

## Change

- Added a non-square 5×3 to 3×2 grayscale case with non-uniform source samples.
- Both axes are downsampled by non-integer ratios; exact expected values `[41, 73, 105, 175, 206, 225]` check all six destination pixels.
- This complements the existing mixed-scale and two-axis upscaling coverage.

## Validation

Verified by the root `debug.log`: `TestAreaAverageGrayForReference` passed (`render 2.946s`, exit 0).
