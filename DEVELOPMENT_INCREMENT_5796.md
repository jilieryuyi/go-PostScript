# Increment 5796: verify complete EPS/SVG reference coverage

## Verified baseline

The latest root `debug.log` checks out Increment 5795 and runs the bounded render corpus successfully. It reports 44 deterministic EPS/PDF samples across 11 directories, with 44 same-name SVG references. All sampled cases pass the generated SVG and reference SVG XML/drawable checks, along with raster, PNG, JPEG, and PDF checks.

The logged command omitted `TestIndexEPSSVGReferences`, so its dedicated unit subtests were not run, although the corpus test used the SVG index helper indirectly.

## Changes

- Added `TestEPSRepositoryCorpusSVGReferenceCoverage`.
- The test walks all files under `eps/`, groups EPS/SVG names by directory, uses the production test helper to index SVG references, and requires every EPS source to have a same-directory, same-stem SVG reference.
- Duplicate normalized SVG stems fail through the index helper; the test does not silently choose an arbitrary reference.
- This validates corpus-wide pairing without rendering every EPS file.

## Validation

The new full-corpus coverage test and the dedicated SVG index tests are pending local execution. The existing debug log predates these changes and does not validate them.

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
