# Increment 5790: lossless PNG corpus pixel validation

## Change

Extended `TestRenderEPSRepositoryCorpusPDFPageGeometry` in `render/eps_pdf_reference_test.go`. For each deterministic real EPS/PDF corpus sample, the test now compares every decoded PNG RGBA pixel against the in-memory raster surface after checking the encoded image dimensions. Pixel coordinates are translated between the source surface bounds and the PNG decoder's zero-based bounds.

This makes the PNG corpus check validate lossless pixel content, not merely a successful encode/decode and matching dimensions. It reuses the existing 44-sample, 11-directory bounded corpus and does not alter production rendering behavior.

## Validation

The available root `debug.log` contains a successful Increment 5788 run (44/44 sampled EPS/PDF cases), but predates the Increment 5789 PNG encoder assertions and this Increment 5790 pixel comparison. Neither change is considered verified by that older log.

Run:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```

No local execution result is claimed in this GitHub editing session.
