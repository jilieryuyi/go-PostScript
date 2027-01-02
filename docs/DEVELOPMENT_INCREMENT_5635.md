# Increment 5635 — premultiplied-alpha interpolation with non-zero image bounds

- Added `TestInterpolateImageSamplePreservesPremultipliedAlphaForNonZeroBounds` to the existing `graphics/state_test.go` suite.
- Uses an RGBA image whose rectangle starts at (7, 11), with a transparent first sample and an opaque blue second sample.
- Samples at the midpoint and asserts the premultiplied result is `{B: 128, A: 128}`, guarding against transparent-color fringes and accidental dependence on a zero-origin image rectangle.
- This is a focused regression for the shared bilinear sampler; production behavior is unchanged.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestInterpolateImageSamplePreservesPremultipliedAlphaForNonZeroBounds$' -count=1`.
