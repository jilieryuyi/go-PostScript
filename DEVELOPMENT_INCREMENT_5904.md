# Increment 5904 — exact area-weighted EPS PDF reference resampling

## Change

- Added `areaAverageGrayForReference`, which maps a source grayscale plane to the PNG reference dimensions using exact two-dimensional pixel-area overlap weights.
- Replaced integer-bucket averaging in `TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples`; fractional source-pixel coverage now contributes proportionally.
- Preserved transparent PNG compositing and the existing mean absolute grayscale error threshold.
- Added focused tests for identity mapping, fractional horizontal footprints, two-dimensional averaging, invalid dimensions, and incomplete source data.

## Validation

Local validation is pending. Run:

`go test ./render -run '^(TestAreaAverageGrayForReference|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1 -timeout=120s`
