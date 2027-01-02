# Increment 5795: pair real EPS samples with same-name SVG references

## Verified baseline

The latest repository-root `debug.log` contains a successful focused run for Increment 5794. It renders 44 deterministic same-name EPS/PDF samples across 11 directories and passes the existing raster visibility, PNG pixel-equality, JPEG error-bound, generated-SVG structure, and PDF page/content assertions. This baseline predates the changes in this increment.

A recursive Git tree inventory of `eps/` found 7,823 EPS files and 7,898 SVG files. All 7,823 EPS files have same-directory, same-stem SVG references.

## Changes

- Added case-insensitive same-stem SVG reference indexing, with duplicate normalized stems rejected.
- Added tests for case-insensitive extension/stem matching, duplicate detection, and ignoring non-SVG entries.
- Extended the existing bounded EPS/PDF corpus discovery to attach a same-name SVG reference when present, without changing the 44-sample cap or PDF pairing.
- For each selected fixture with an SVG reference, parse the reference XML and require an SVG-namespace root and at least one drawable element.
- Do not compare reference SVG viewBox dimensions directly to EPS page bounds: reference artwork may legitimately use translated or tightly cropped canvases.

## Validation

The new indexing and SVG-reference XML assertions are pending local execution. The preceding passing debug log does not validate this increment.

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
