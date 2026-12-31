# Increment 5735: preserve the partial DeviceN image CTM

## Finding

Increment 5734 verified that a complete DeviceN image retains its image/device transform when TintTransform changes the live graphics state's CTM. The procedure-backed partial ImageType 1 entry point uses the same decoder but lacked a direct regression for this invariant.

## Change

- Add `TestDrawImageDataPartialDeviceNCallbackCannotChangeImageCTM`.
- The first TintTransform callback translates the live CTM by one device unit.
- Verify both image pixels remain at their original positions, the ImageOperation retains the identity matrix, and the updated CTM remains active for subsequent operations.
- No production change is needed: the shared decoder captures the transforms before executing the callback.

## Validation

The latest root `debug.log` confirms the six focused Increment 5732/5733/5734 regressions pass (`graphics 3.774s`, exit 0). This new partial ImageType 1 CTM regression was added after that run and remains pending local execution.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsCallbackCannotChangeImageCTM|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageCTM|TestDrawDeviceNImageBitsCallbackCannotChangeImageClip|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip|TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**
