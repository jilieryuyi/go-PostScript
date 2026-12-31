# Increment 5734: preserve the in-flight DeviceN image CTM

## Finding

The shared image decoder computes the image/device transforms before invoking DeviceN TintTransform callbacks. This is the correct snapshot boundary, but there was no direct regression proving a callback that changes the live graphics state's CTM cannot move later pixels of the image or alter its recorded image matrix.

## Change

- Add `TestDrawDeviceNImageBitsCallbackCannotChangeImageCTM`.
- The first pixel's TintTransform changes the live CTM to a one-pixel translation.
- Assert both pixels still render at their original locations, the recorded ImageOperation matrix remains identity, and the graphics state's CTM retains the callback's update for subsequent operations.
- No production change was necessary: the implementation already captures both transforms before invoking callbacks.

## Validation

The latest root `debug.log` confirms the five Increment 5732/5733 callback-isolation tests pass (`graphics 3.291s`, exit 0). The new CTM regression is not included in that run and remains pending local execution.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsCallbackCannotChangeImageCTM|TestDrawDeviceNImageBitsCallbackCannotChangeImageClip|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip|TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**
