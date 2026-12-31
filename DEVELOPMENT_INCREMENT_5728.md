# Development Increment 5728: Isolate DeviceN Image Tint Callback Inputs

## Validation reviewed

The latest root `debug.log` confirms Increment 5727's repeated-`None` 16-channel image regression passed (`graphics 3.110s`, exit 0).

## Change

Added `TestDrawImageDataPartialDeviceNTintTransformCannotMutateSubsequentImagePixels`. The test decodes a two-pixel, two-colorant DeviceN image and deliberately mutates the tint slice supplied to TintTransform for each pixel. It verifies the callback sees the original decoded values for both pixels and that both output pixels remain correct. This protects the decoder's reusable per-pixel tint buffer from callback-owned mutation.

## Validation

The regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNTintTransformCannotMutateSubsequentImagePixels$' -count=1 -timeout=120s
```
