# Increment 5696 — DeviceN image Decode tint mapping

## Change

Added `TestDrawImageDataPartialDeviceNDecodeMapsAndClampsTintValues`. It verifies that per-component image Decode endpoints are applied to packed samples before the DeviceN TintTransform, including reversed endpoints and values outside the normalized tint range.

The test checks the exact normalized tint values delivered for two pixels, confirms out-of-range values are clipped to [0, 1], and verifies the resulting image operation retains `Interpolate=true`.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNDecodeMapsAndClampsTintValues$' -count=1 -timeout=60s
```

The latest supplied `debug.log` confirms Increment 5695's Gray/CMYK partial-row test passed (`graphics 2.467s`, exit 0). It also confirms Increment 5694's callback-failure atomicity test passed. No claim is made here that this new Decode test has run.
