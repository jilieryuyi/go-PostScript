# Increment 5738: complete packed DeviceN interpolation coverage

## Finding

Partial ImageType 1 DeviceN images already verify interpolation after conversion into the alternate RGB pixels for RGB, Gray, and CMYK alternate spaces. The complete packed-image entry point lacked equivalent coverage.

## Change

- Add `TestDrawDeviceNImageBitsInterpolatesConvertedAlternatePixels` to `graphics/devicen_test.go`.
- Exercise RGB, Gray, and CMYK alternate spaces at both 8-bit and packed 12-bit sample depths while enlarging a two-pixel source to four device pixels.
- Verify interpolation uses converted opaque RGB source pixels, TintTransform runs once per source pixel, and the recorded ImageOperation retains its interpolation flag and RGB snapshot.
- No production change; this covers the complete-image entry point's existing shared conversion/interpolation path.

## Validation

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./graphics -run '^TestDrawDeviceNImageBitsInterpolatesConvertedAlternatePixels$' -count=1 -timeout=120s
```
