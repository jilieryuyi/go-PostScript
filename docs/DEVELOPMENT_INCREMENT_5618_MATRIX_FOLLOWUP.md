# Increment 5618 fixture follow-up

The first fixture correction still failed because the ImageMatrix is the inverse image transform, not a scale-by-image-dimensions rectangle. Existing ImageType 1 fixtures consistently use a unit pixel transform `[1 0 0 -1 0 height]`, including images wider than one pixel.

Corrected the packed procedure truncation fixture to use `[1 0 0 -1 0 2]`. The prior `[width 0 0 -2 0 2]` incorrectly scaled the image coordinates and left the sampled image outside the expected visible region.

This remains a test-fixture-only change. The corrected focused test has not yet been rerun.

```sh
go test ./render -run '^TestRenderEPS(PackedProcedureImageTruncationAcrossBackends|ImageType1ChunkyColorImage12Bit(ProcedureChunksPreserveScanlinePadding|IgnoresScanlinePaddingBitsAcrossBackends|ReverseDecodeAcrossBackends|ProcedureChunksReverseDecodeAcrossBackends|FractionalDecodeAcrossBackends))$' -count=1 -timeout=120s
```
