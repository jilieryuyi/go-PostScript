# Increment 5791: JPEG output validation on real EPS corpus

## Change

Extended `TestRenderEPSRepositoryCorpusPDFPageGeometry` in `render/eps_pdf_reference_test.go` to exercise `RenderJPEG` for each of the existing deterministic real EPS/PDF samples.

For each sample, the test decodes the generated JPEG, checks that its dimensions match the raster surface, and compares RGB channels against the raster after compositing transparent pixels over the API's default opaque-white background. Since JPEG is lossy and uses chroma subsampling, the test uses a bounded mean RGB channel error (18 levels on an 8-bit channel) rather than exact pixel equality.

This complements the lossless PNG comparison from Increment 5790. It validates the actual JPEG encoder/decoder path against real PostScript content without treating JPEG as a lossless format.

## Validation

The repository's current root `debug.log` reflects an older checkout and is not evidence for this new JPEG assertion. No local execution result is available in this editing session, so validation remains pending.

Run:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
