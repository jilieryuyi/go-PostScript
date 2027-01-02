# Increment 5747: complete multi-pixel five-colorant 12-bit DeviceN row padding

## Finding

Increment 5740 covers row padding in the complete graphics DeviceN ImageBits entry point, but uses a one-pixel-wide image. The parser/render path now has multi-pixel coverage; the direct complete-image graphics API should exercise the same odd-width five-colorant row stride.

## Change

- Add `TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsKeepPadding` to `graphics/devicen_test.go`.
- Use a three-pixel-wide, two-row image with five 12-bit colorants. Each row contains 180 sample bits and is independently padded to 23 bytes.
- Alternate the fifth colorant between full tint and zero to produce red/green/red and green/red/green rows.
- Verify the TintTransform receives five components once per pixel, the six rendered surface pixels are exact, and the ImageOperation snapshot preserves the same pixels.
- No production code change; this increment extends direct graphics API regression coverage.

## Validation

**Status: TEST COMMITTED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./graphics -run '^TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsKeepPadding$' -count=1 -timeout=120s
```
