# Development Increment 5730: Snapshot DeviceN Descriptor Fields Across Image Callbacks

## Validation reviewed

The latest root `debug.log` still runs Increment 5728's tint-slice isolation test. It does not run Increment 5729's caller-input snapshot regression, which remains unverified locally.

## Change

Extended `TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs`. In addition to mutating the caller-owned sample bytes, Decode slice, and colorant names, the first TintTransform callback now changes the original descriptor's alternate from RGB to CMYK and replaces its TintTransform function pointer.

The test verifies that the second pixel continues using the cloned RGB descriptor and original callback, and that the replacement callback is never invoked. This directly protects both descriptor scalar metadata and callback identity across caller-side mutation.

## Validation

The focused regression has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs$' -count=1 -timeout=120s
```
