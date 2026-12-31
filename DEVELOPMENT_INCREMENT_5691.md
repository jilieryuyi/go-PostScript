# Increment 5691 — DeviceN image transform failure atomicity

## Change

Added a partial ImageType 1 regression with two five-colorant pixels. The TintTransform succeeds for the first pixel and returns a sentinel error for the second. The test verifies that the error preserves both `ErrInvalidDeviceNTintTransform` and the callback error, the original destination pixels remain unchanged, and no image operation is recorded.

This exercises the image-local pixel snapshot boundary: conversion must finish successfully before any destination compositing or operation registration occurs.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNTransformErrorIsAtomic$' -count=1 -timeout=60s
```

The latest supplied root `debug.log` reports the earlier three-test channel-count/12-bit row command passed (`graphics 2.947s`, exit 0). It did not run Increment 5690's before-first-row EOF test.
