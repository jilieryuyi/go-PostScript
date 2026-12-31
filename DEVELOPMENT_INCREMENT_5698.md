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

## Increment 5698 — DeviceN alternate-space image interpolation

Added `TestDrawImageDataPartialDeviceNInterpolatesConvertedAlternatePixels`. The test stretches two source DeviceN pixels across four device pixels and verifies that interpolation blends their converted RGB alternate colors, while the stored image-operation snapshot retains the two un-interpolated converted source pixels and the interpolation metadata.

Validation command:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInterpolatesConvertedAlternatePixels$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms Increment 5697's output-buffer reuse test passed (`graphics 0.049s`, exit 0). Increment 5698 validation is pending.
