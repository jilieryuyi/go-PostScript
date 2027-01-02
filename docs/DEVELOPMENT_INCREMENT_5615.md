# Increment 5615 — chunked ImageType 1 chunky 12-bit padding

- Root `debug.log` confirms the Increment 5613 `colorimage` and Increment 5614 direct-string ImageType 1 odd-width 12-bit padding regressions both passed in `render` (2.352s, exit 0).
- Refactored the ImageType 1 padding fixture to share expected pixel generation and cross-backend assertions.
- Added `TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksPreserveScanlinePadding`, which feeds the same 28-byte, two-row packed image through an ImageType 1 procedure using irregular 1/4/2/5/3/1/2-byte chunks. Chunk boundaries split samples and cross scanline boundaries; each row retains its four unused low-order padding bits.
- Both ImageType 1 tests check decoded PNG/SVG pixels, JPEG RGB averages, and exact PDF DeviceRGB samples.
- The new procedure-backed regression is implemented but has not yet been run locally.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPSImageType1ChunkyColorImage12Bit(ProcedureChunksPreserveScanlinePadding|IgnoresScanlinePaddingBitsAcrossBackends)$' -count=1 -timeout=120s
```
