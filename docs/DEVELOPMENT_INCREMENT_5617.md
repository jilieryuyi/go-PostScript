# Increment 5617 — Decode across chunky ImageType 1 procedure chunks

- Added `TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksReverseDecodeAcrossBackends`.
- Reuses the 3×2 odd-width, 12-bit DeviceRGB fixture and irregular procedure chunk partition from Increment 5615.
- Applies `/Decode [1 0 1 0 1 0]` while the source is delivered through an execution-stack continuation. This checks that the Decode array remains attached to the image while chunks split packed samples and scanline boundaries.
- Verifies PNG/SVG decoded pixels, JPEG RGB averages, and exact PDF DeviceRGB samples.
- Root `debug.log` confirms Increment 5615's procedure-chunk test passed (0.107s, exit 0). Increment 5616's direct-string reverse-Decode test is not present in that log and remains pending.
- Increment 5617 is implemented but not yet locally validated.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPSImageType1ChunkyColorImage12Bit(ProcedureChunksPreserveScanlinePadding|IgnoresScanlinePaddingBitsAcrossBackends|ReverseDecodeAcrossBackends|ProcedureChunksReverseDecodeAcrossBackends)$' -count=1 -timeout=120s
```
