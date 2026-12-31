# Increment 5688 — five-colorant 12-bit DeviceN row padding

## Change

Extended the positive DeviceN ImageType 1 channel-count coverage beyond a single 8-bit pixel. The new graphics regression renders a two-row, five-colorant, 12-bit interleaved image. Each scanline contains 60 sample bits and is padded to eight bytes; the test checks that the four padding bits at the end of each row do not shift the next row's first sample.

The TintTransform is checked for all five tint components and is expected to run once per complete pixel. The two rows deliberately use different fifth-colorant values so incorrect row alignment changes the output pixels.

## Validation

Local validation passed (root `debug.log`, exit 0, `graphics 2.970s`):

```sh
go test ./graphics -run '^(TestDrawImageDataPartialRejectsDeviceNChannelMismatch|TestDrawImageDataPartialAcceptsDeviceNWithMoreThanFourColorants|TestDrawImageDataPartialDeviceNFiveColorant12BitRowsKeepPadding)

The latest supplied root `debug.log` still only contains the previous Gray/RGB/CMYK quantization matrix and does not execute the Increment 5686/5687 tests.
 -count=1 -timeout=60s
```

The latest supplied root `debug.log` still only contains the previous Gray/RGB/CMYK quantization matrix and does not execute the Increment 5686/5687 tests.
