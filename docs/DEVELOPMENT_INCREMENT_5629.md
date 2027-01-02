# Increment 5629 — clipping with interpolated images

- Read the latest root `debug.log`: the combined translated/reflected/rotated CTM and two-axis bilinear interpolation graphics regression passed (3.031s, exit 0).
- Added `TestDrawImageInterpolationHonorsClipPath` in `graphics/state_test.go`.
- The test clips a 4×1 destination to its two center pixels, draws an enlarged 2×1 grayscale image with interpolation enabled, and verifies that only the clipped pixels are painted with the expected blended values.
- It also verifies that the recorded image operation retains the clip geometry snapshot.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolation(HonorsClipPath|Respects(Rotated|Reflected|Translated)CTM|BlendsBothAxesAcrossScaledImage)$' -count=1`.
