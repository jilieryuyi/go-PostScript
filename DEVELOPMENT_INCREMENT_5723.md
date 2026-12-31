# Development Increment 5723: Independent DeviceN Fractional Decode Channels

## Scope

Extend fractional Decode quantization coverage from a single DeviceN colorant to multiple independently decoded colorants feeding one TintTransform.

## Change

Added `TestDrawImageDataPartialDeviceNQuantizesIndependentFractionalDecodeChannels` in `graphics/devicen_test.go`. The test exhausts every packed sample at 1-, 2-, 4-, 8-, and 12-bit depths with two colorants, each using a different fractional Decode pair (one forward and one reversed).

The TintTransform maps both decoded tints into separate RGB channels and their arithmetic mean into blue. Expected pixels are calculated with integer rational arithmetic, checking that channel-specific Decode interpolation and final RGB half-step quantization remain consistent across all supported sample depths.

## Validation

The preceding Increment 5722 fractional Decode matrix passed locally (`graphics 0.071s`, exit 0) according to the latest root `debug.log`.

This new multi-colorant regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNQuantizesIndependentFractionalDecodeChannels$' -count=1 -timeout=120s
```
