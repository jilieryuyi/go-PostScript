# Increment 5797: validate SVG reference XML across the complete EPS corpus

## Verified baseline

The latest root `debug.log` confirms Increment 5796's complete focused command passed. It reports 7,823 same-directory EPS/SVG pairs across 11 directories, plus 44 deterministic EPS/PDF/SVG rendering samples passing raster, PNG, JPEG, SVG, and PDF assertions.

## Changes

- Added `validateEPSCorpusSVGReference` to parse SVG XML and require an SVG namespace root and at least one drawable element.
- Added focused tests for valid SVG, malformed XML, non-SVG roots, and SVG documents with no drawable artwork.
- Extended `TestEPSRepositoryCorpusSVGReferenceCoverage` to read and validate every matched SVG reference, not merely compare filenames.
- The corpus validation now checks all 7,823 SVG references without rendering all EPS sources.

## Validation

The new helper tests and full-corpus XML validation are pending local execution. The previous debug log predates this increment and does not validate the new assertions.

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
