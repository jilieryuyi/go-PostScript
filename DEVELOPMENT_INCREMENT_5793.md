# Increment 5793: fix PNG corpus test import

## Finding

The root `debug.log` from the focused test run after Increment 5792 reports:

```
render/eps_pdf_reference_test.go:6:2: package encoding/png is not in std
```

The command fails during package setup and does not execute tests.

## Fix

Changed the PNG decoder import from the invalid `encoding/png` path to the Go standard-library `image/png` package. The JPEG decoder import was already corrected to `image/jpeg` in Increment 5792.

## Validation

No corpus cases or encoder round trips ran in the failed invocation. Validation remains pending after the PNG import correction.

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
