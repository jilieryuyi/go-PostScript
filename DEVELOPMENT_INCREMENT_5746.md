# Increment 5746: truncated multi-pixel DeviceN row across one-byte chunks

## Finding

Increment 5743 covers EOF in a later five-colorant 12-bit row, while Increment 5745 covers a complete three-pixel-wide image delivered one byte at a time. The combined case checks that a partial scanline ending across byte-sized DataSource chunks cannot damage a preceding complete scanline.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedTruncatedRowAcrossBackends`.
- The image is three pixels wide and two rows high. Its procedure-backed DataSource returns only 27 bytes, one byte per call: the complete 23-byte first row and four bytes of the second row.
- Verify PNG and SVG embedded-PNG pixels preserve the complete red/green/red row and leave the incomplete row transparent (accepting vertical row reversal).
- Verify PDF DeviceRGB bytes contain exactly the complete row and a blank discarded row, and JPEG remains decodable at the expected dimensions.

## Validation

**Status: TEST COMMITTED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedTruncatedRowAcrossBackends$' -count=1 -timeout=120s
```
