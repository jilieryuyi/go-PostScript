# Increment 5619 — fractional Decode for chunky 12-bit ImageType 1

- Added `TestRenderEPSImageType1ChunkyColorImage12BitFractionalDecodeAcrossBackends`.
- Exercises three distinct, fractional, non-symmetric Decode intervals: `[0.125 0.875]`, `[0.2 0.7]`, and `[0.05 0.95]`.
- Expected channel values are calculated from the original packed 12-bit samples using the renderer's half-away quantization behavior, rather than from already-quantized 8-bit fixture pixels.
- Reuses the existing PNG/SVG pixel and PDF sample assertions plus JPEG channel-average assertion.
- The new test is implemented but not locally validated.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPSImageType1ChunkyColorImage12Bit(FractionalDecodeAcrossBackends|ReverseDecodeAcrossBackends|ProcedureChunksReverseDecodeAcrossBackends)$' -count=1 -timeout=120s
```
