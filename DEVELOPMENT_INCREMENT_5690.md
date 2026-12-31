# Increment 5690 — DeviceN EOF before the first complete row

## Change

Added a five-colorant, 12-bit ImageType 1 regression where the source contains one byte, less than the eight bytes required for the first complete scanline. It verifies that no TintTransform is invoked, the destination and recorded image snapshot remain transparent, and the operation is still recorded.

This covers the zero-complete-row branch separately from Increment 5689's two-complete-rows-plus-partial-row case.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^(TestDrawImageDataPartialDeviceNFiveColorant12BitBeforeFirstRowEOF|TestDrawImageDataPartialDeviceNFiveColorant12BitRowsKeepPadding)$' -count=1 -timeout=60s
```

The latest supplied root `debug.log` reports the Increment 5689 three-test command passed (`graphics 2.900s`, exit 0).
