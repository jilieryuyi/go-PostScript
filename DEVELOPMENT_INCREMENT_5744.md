# Increment 5744: multi-pixel five-colorant 12-bit DeviceN row padding

## Finding

The verified five-colorant 12-bit cross-backend cases use one pixel per row. A one-pixel row contains 60 sample bits and is padded to eight bytes, but does not exercise the more general case where multiple pixels share a row and the row's final padding bits must be skipped before decoding the next row.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelRowsAcrossBackends` to the existing DeviceN 12-bit integration regression file.
- Use a three-pixel-wide, two-row ImageType 1 image. Each row contains 180 sample bits and occupies 23 bytes after four padding bits.
- Alternate red/green pixels between rows so accidental continuation across row padding changes observable pixel positions.
- Verify PNG and SVG embedded-PNG pixel positions, PDF DeviceRGB sample rows, and JPEG decoding/dimensions.

## Validation

**Status: TEST COMMITTED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelRowsAcrossBackends$' -count=1 -timeout=120s
```
