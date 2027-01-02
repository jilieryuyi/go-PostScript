# Increment 5628 — two-axis bilinear image sampling

- Read the latest root `debug.log`: the EPS ImageType 1 cross-backend interpolation test passed (0.112s), and the focused VM interpolation tests passed (0.054s), both with exit code 0.
- The log does not contain the graphics CTM test command requested for Increment 5627. The translated, reflected, and rotated CTM tests therefore remain locally unverified.
- Added `TestDrawImageInterpolationBlendsBothAxesAcrossScaledImage` in `graphics/state_test.go`.
- The regression scales a 2×2 grayscale image to 4×4 with distinct corner values and asserts all 16 output samples. This verifies horizontal and vertical bilinear blending together through the full drawing path, rather than testing only the interpolation helper.
- The expected intermediate values are rounded according to the renderer's bilinear sampler.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^Test(DrawImageInterpolationRespects(Rotated|Reflected|Translated)CTM|DrawImageInterpolationBlendsBothAxesAcrossScaledImage)$' -count=1`.
