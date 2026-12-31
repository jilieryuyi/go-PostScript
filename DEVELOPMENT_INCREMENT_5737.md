# Increment 5737: complete DeviceN invalid transform output atomicity

## Finding

Partial ImageType 1 DeviceN already rejects malformed TintTransform outputs atomically across RGB, Gray, and CMYK alternates. The complete packed-image API did not have matching coverage.

## Change

- Add `TestDrawDeviceNImageBitsInvalidTransformOutputIsAtomic`, mirroring the partial-image invalid-output matrix.
- Cover wrong component counts, NaN/infinite values, and values below zero or above one for RGB, Gray, and CMYK alternate spaces.
- Verify `ErrInvalidDeviceNTintTransform`, unchanged pre-existing destination pixels, and no ImageOperation for every malformed result.
- No production code change; the test protects the existing validation and conversion boundary.

## Validation

The latest root `debug.log` confirms the focused Increment 5736/5737 validation command passed (`graphics 3.353s`, exit 0), including this complete-image invalid-output regression and its partial-image counterpart.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsInvalidTransformOutputIsAtomic|TestDrawDeviceNImageBitsTransformErrorIsAtomic|TestDrawImageDataPartialDeviceNInvalidTransformOutputIsAtomic|TestDrawImageDataPartialDeviceNTransformErrorIsAtomic)$' -count=1 -timeout=120s
```

**Status: VERIFIED.**
