# Increment 5733: snapshot image clipping before DeviceN callbacks

## Finding

The image decoder computed its transform before invoking TintTransform, but cloned the active clip stack only after all pixels had been transformed. It also consulted the live graphics-state clip stack while painting. A TintTransform callback can call public clipping operations such as `InitClip`, causing an in-flight image to be painted with a different clip from the one active when the image operation began.

## Change

- Capture a deep copy of the current clip stack before the first TintTransform callback.
- Use that same snapshot both in the recorded ImageOperation and for raster clip tests.
- Keep the ordinary `clipContains` method backed by a shared path-based helper.
- Add `TestDrawDeviceNImageBitsCallbackCannotChangeImageClip` for the complete-data entry point and `TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip` for the partial ImageType 1 entry point. In both cases the first pixel's callback resets the current clip, while the in-flight image must still paint only inside the original one-pixel clip.

## Validation

The latest supplied root `debug.log` validates the preceding partial DeviceN callback-isolation pair only (`graphics 3.312s`, exit 0). It does not run Increment 5732's complete-image input snapshot regression or either clip-snapshot regression. All three remain pending local execution.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsCallbackCannotChangeImageClip|TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip|TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**
