# Increment 5697 — DeviceN TintTransform output buffer reuse

## Change

Added `TestDrawImageDataPartialDeviceNReusedTransformOutputDoesNotAliasPixels`. The callback deliberately returns the same RGB output slice for successive pixels and overwrites it on each call.

The test verifies that both the rendered surface and the recorded image-operation snapshot preserve each pixel's own converted color after the callback reuses its backing array. This guards against retaining callback-owned mutable output in image storage.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNReusedTransformOutputDoesNotAliasPixels$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms Increment 5696's Decode/tint-mapping test passed (`graphics 3.104s`, exit 0). No claim is made that this new output-buffer reuse test has run.
