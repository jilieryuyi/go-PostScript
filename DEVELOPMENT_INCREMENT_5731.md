# Development Increment 5731: Isolate In-Flight DeviceN Images from Graphics-State Color-Space Changes

## Validation reviewed

The latest root `debug.log` still executes Increment 5728's tint-slice isolation test. It does not execute the Increment 5729/5730 caller-input and descriptor snapshot regression; that validation remains pending.

## Change

Added `TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace`. The first pixel's TintTransform selects a replacement DeviceN color space on the same graphics state by calling the public `SetDeviceNColorSpace` method.

The regression verifies the replacement descriptor becomes the graphics state's current color space, while the already-running two-pixel image continues to use the descriptor and TintTransform captured when the image call began. The second pixel must retain the expected original RGB output.

This protects reentrant callback behavior across the boundary between immutable per-image input and mutable graphics-state selection.

## Validation

The focused regression has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace$' -count=1 -timeout=120s
```
