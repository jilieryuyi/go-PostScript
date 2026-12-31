# Development Increment 5722: Broaden Fractional DeviceN Decode Quantization Coverage

## Scope

Extend the exhaustive DeviceN image quantization checks to fractional Decode endpoint pairs beyond the existing 0.1/0.9 matrix.

## Change

Added `TestDeviceNImageDecodeQuantizationAcrossFractionalIntervals` in `graphics/state_test.go`. It exhausts every packed sample at 1-, 2-, 4-, 8-, and 12-bit depths for four fractional and reversed endpoint mappings (0.05→0.95, 0.15→0.85, 0.95→0.05, and 0.85→0.15).

The same exact-rational reference checks DeviceN Gray, RGB, and CMYK alternate conversions. CMYK uses C=M=Y=Decode(sample), K=0, so its expected RGB value is the inverse Decode mapping. The regression is intended to expose endpoint-specific rounding drift that a single fractional interval might miss.

## Validation

The new regression is committed but has not yet been run locally. The preceding `debug.log` result verifies only the DeviceN input/descriptor snapshot group, not this expanded quantization matrix.

**Next focused command:**

```sh
go test ./graphics -run '^TestDeviceNImageDecodeQuantizationAcrossFractionalIntervals$' -count=1 -timeout=120s
```
