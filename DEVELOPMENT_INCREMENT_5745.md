# Increment 5745: multi-pixel five-colorant 12-bit DeviceN with one-byte chunks

## Finding

Increment 5744 covers a three-pixel-wide, two-row five-colorant 12-bit DeviceN image whose 180-bit rows occupy 23 bytes each. Increment 5742 covers a one-pixel-wide image delivered one byte at a time. The combined boundary case was not yet covered: a multi-pixel row's packed samples and four row-padding bits may both be split across successive DataSource chunks.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends`.
- Reuse the 46-byte, three-pixel-wide, two-row fixture from Increment 5744, but return each byte as a separate procedure-backed DataSource string.
- Verify exact PNG and SVG embedded-PNG pixel patterns (allowing vertical row reversal), JPEG decoding and dimensions, and PDF DeviceRGB row bytes (also allowing vertical row reversal).

## Validation

**Status: TEST COMMITTED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends$' -count=1 -timeout=120s
```
