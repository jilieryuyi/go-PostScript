# Increment 5687 — preserve arbitrary DeviceN channel counts in partial images

## Review

The Increment 5686 validation change intentionally differs from the generic image channel whitelist: DeviceN channel counts are descriptor-defined and must not be restricted to Gray/RGB/CMYK's 1/3/4-channel set.

Added a positive regression alongside the mismatch rejection cases. It submits a valid five-colorant DeviceN image through `DrawImageDataPartialWithDecodeAndInterpolation`, verifies the TintTransform receives all five tint values, checks the quantized alternate RGB pixel, and confirms one image operation is recorded.

This protects the valid multi-ink case while retaining the early mismatch rejection added in Increment 5686.

## Validation

Pending local execution of both focused regressions:

```sh
go test ./graphics -run '^(TestDrawImageDataPartialRejectsDeviceNChannelMismatch|TestDrawImageDataPartialAcceptsDeviceNWithMoreThanFourColorants)$' -count=1 -timeout=60s
```

Increment 5686's mismatch regression has not yet appeared in the supplied root `debug.log`; the previous log only reran the Gray/RGB/CMYK quantization matrix.
