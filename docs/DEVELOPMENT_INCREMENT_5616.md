# Increment 5616 — reversed Decode for chunky 12-bit ImageType 1

- Added `TestRenderEPSImageType1ChunkyColorImage12BitReverseDecodeAcrossBackends`.
- Reuses the odd-width 3×2 packed 12-bit DeviceRGB ImageType 1 fixture and declares `/Decode [1 0 1 0 1 0]`, independently reversing the normalized range of all three components.
- Verifies decoded PNG/SVG pixels, JPEG channel averages, and exact PDF DeviceRGB samples through the shared cross-backend assertion.
- This is a test-only coverage increment; local validation is pending.
- Increment 5615's irregular procedure-chunk regression also remains pending local validation.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPSImageType1ChunkyColorImage12Bit(ProcedureChunksPreserveScanlinePadding|IgnoresScanlinePaddingBitsAcrossBackends|ReverseDecodeAcrossBackends)$' -count=1 -timeout=120s
```
