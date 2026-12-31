# Increment 5732: snapshot complete DeviceN image inputs before TintTransform callbacks

## Finding

The complete DeviceN image entry point, `DrawDeviceNImageBitsWithDecodeAndInterpolation`, cloned and validated the descriptor before decoding, but passed the caller-owned sample-data and Decode slices into the shared decoder unchanged. A TintTransform callback can close over either slice and mutate it while the image is being decoded. Later pixels could then observe changed source samples or Decode intervals.

The partial ImageType 1 entry point already snapshots these inputs before invoking caller code. The complete-image entry point must provide the same isolation guarantee.

## Change

- Added `TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs`, a two-pixel regression that mutates both caller-owned buffers from the first TintTransform callback.
- Snapshot the packed sample bytes and Decode values after descriptor validation and before entering the shared decoder.
- Keep the descriptor clone and validation behavior unchanged.

## Validation

The latest root `debug.log` was reviewed after the complete-image fix was committed. It runs only the two partial-image callback regressions; both pass (`graphics 3.312s`, exit 0). It does not include `TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs`.

The complete-image regression and source fix remain committed but locally unverified.

**Focused command:**

```sh
go test ./graphics -run '^(TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs|TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace)$' -count=1 -timeout=120s
```

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**
