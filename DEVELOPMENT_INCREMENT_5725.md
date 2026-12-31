# Development Increment 5725: Sixteen-Colorant DeviceN Image Decode

## Validation reviewed

The latest root `debug.log` confirms the Increment 5723 independent fractional Decode-channel regression now passes locally (`graphics 3.254s`, exit 0) after the missing `fmt` import was fixed in Increment 5724.

## Change

Added `TestDrawImageDataPartialDeviceNDecodesAllSixteenColorantsInOrder`. It exercises the maximum supported 16-colorant DeviceN image descriptor at 1-, 2-, 4-, 8-, and 12-bit depths. Each channel has a distinct packed sample and distinct Decode interval; the TintTransform checks every decoded tint in declared colorant order.

This extends the two-colorant regression to the descriptor's upper supported boundary and checks packed channel offsets and per-component Decode mapping together.

## Validation

The new regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNDecodesAllSixteenColorantsInOrder$' -count=1 -timeout=120s
```
