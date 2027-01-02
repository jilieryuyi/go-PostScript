# Increment 5792: fix JPEG corpus test import

## Finding

The root `debug.log` records the Increment 5791 focused test command failing during package setup:

```
render/eps_pdf_reference_test.go:5:2: package encoding/jpeg is not in std
```

## Fix

Changed the JPEG decoder import from the invalid `encoding/jpeg` path to Go's standard-library `image/jpeg` package. The production JPEG encoder was not implicated; the failed command did not execute any corpus cases.

## Validation

Validation remains pending after the import correction. Run:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
