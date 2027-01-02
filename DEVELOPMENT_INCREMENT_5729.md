# Development Increment 5729: Snapshot Caller Inputs Before DeviceN Image Callbacks

## Validation reviewed

The latest root `debug.log` confirms Increment 5728's callback-owned tint-slice isolation regression passed (`graphics 3.068s`, exit 0).

## Change

Added `TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs`. During the first pixel's TintTransform callback, the test mutates the caller's original packed sample bytes, Decode slice, and colorant-name slice. It verifies that the second pixel still uses the original input snapshot and that the callback mutations remain confined to the caller-owned values. This covers the defensive-copy boundary at the partial DeviceN image API, in addition to the per-pixel tint copy tested in Increment 5728.

## Validation

The regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs$' -count=1 -timeout=120s
```
