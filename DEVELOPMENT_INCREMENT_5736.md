# Increment 5736: complete DeviceN transform failure atomicity

## Finding

The partial ImageType 1 DeviceN path already has regression coverage proving a TintTransform error on a later pixel leaves the destination unchanged and records no image operation. The complete packed-image entry point shares the decoder but lacked the matching direct test.

## Change

- Add `TestDrawDeviceNImageBitsTransformErrorIsAtomic` for Gray, RGB, and CMYK alternate spaces.
- Each case successfully transforms the first pixel and returns a sentinel error on the second.
- Assert both `ErrInvalidDeviceNTintTransform` and the original callback error remain discoverable with `errors.Is`.
- Assert the pre-existing destination pixels are unchanged and no ImageOperation is recorded.
- No production change is made; this locks the existing image-local conversion-before-compositing behavior.

## Validation

The latest root `debug.log` confirms the seven Increment 5734/5735 callback-isolation tests pass (`graphics 3.202s`, exit 0). The new complete-image transform-error test was added after that run and remains pending local execution.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsTransformErrorIsAtomic|TestDrawImageDataPartialDeviceNTransformErrorIsAtomic|TestDrawDeviceNImageBitsCallbackCannotChangeImageCTM|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageCTM|TestDrawDeviceNImageBitsCallbackCannotChangeImageClip|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip|TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**
