# Increment 5739: complete packed DeviceN invalid-input atomicity

## Finding

The complete packed DeviceN entry point validates sample-buffer size and Decode values before decoding, but these rejection paths lacked a focused regression proving they cannot invoke TintTransform or mutate the destination.

## Change

- Add `TestDrawDeviceNImageBitsInvalidInputIsAtomic` to `graphics/devicen_test.go`.
- Cover short and excess sample buffers at 8-bit and packed 12-bit depths, plus invalid Decode length and a non-finite Decode value.
- Assert the expected validation error, zero TintTransform calls, unchanged destination pixels, and no recorded ImageOperation.
- No production code change; this locks down the current validation-before-rendering contract.

## Validation

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./graphics -run '^TestDrawDeviceNImageBitsInvalidInputIsAtomic$' -count=1 -timeout=120s
```
