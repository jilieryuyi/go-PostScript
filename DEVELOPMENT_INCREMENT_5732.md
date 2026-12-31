# Increment 5732: snapshot complete DeviceN image inputs before TintTransform callbacks

## Finding

The complete DeviceN image entry point, `DrawDeviceNImageBitsWithDecodeAndInterpolation`, cloned and validated the descriptor before decoding, but passed the caller-owned sample-data and Decode slices into the shared decoder unchanged. A TintTransform callback can close over either slice and mutate it while the image is being decoded. Later pixels could then observe changed source samples or Decode intervals.

The partial ImageType 1 entry point already snapshots these inputs before invoking caller code. The complete-image entry point must provide the same isolation guarantee.

## Change

- Added `TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs`, a two-pixel regression that mutates both caller-owned buffers from the first TintTransform callback.
- Snapshot the packed sample bytes and Decode values after descriptor validation and before entering the shared decoder.
- Keep the descriptor clone and validation behavior unchanged.

## Validation

The latest root `debug.log` runs the five focused callback-isolation regressions (including `TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs`) and passes (`graphics 3.291s`, exit 0). The complete-image input snapshot fix is therefore locally verified.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: IMPLEMENTED AND LOCALLY VERIFIED.**
