# Increment 5686 — DeviceN ImageType 1 channel arity validation

## Context

The latest root `debug.log` verifies Increment 5685: the DeviceN Gray fractional Decode regression, both RGB quantization matrices, and exhaustive DeviceN CMYK fractional Decode regression passed together (`graphics 3.056s`, exit 0).

## Change

The partial ImageType 1 entry point, `DrawImageDataPartialWithDecodeAndInterpolation`, previously allowed the ordinary 1/3/4-channel whitelist to admit a DeviceN image whose supplied channel count differed from the descriptor's Colorants count. The mismatch was only detected later, after tint conversion had started.

The entry point now enforces `channels == len(deviceN.Colorants)` whenever a DeviceN descriptor is supplied. Non-DeviceN images retain the 1/3/4-channel validation.

## Regression coverage

Added `TestDrawImageDataPartialRejectsDeviceNChannelMismatch` with:
- 3 image channels and 2 declared colorants.
- 1 image channel and 3 declared colorants.

Both cases require `ErrInvalidImageData`, no TintTransform invocation, and no recorded image operation.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialRejectsDeviceNChannelMismatch$' -count=1 -timeout=60s
```

## Commits

- Implementation: `ce28e742b6b2c602e76f0c4c31f325022dd31c06`
- Regression test: `18b386cae26323b0915c7a651b131394879d530a`
