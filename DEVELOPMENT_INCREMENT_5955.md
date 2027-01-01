# Increment 5955 — exhaustively validate partial DeviceN JPEG coverage

## Goal

Extend the cross-backend partial DeviceN EPS regression so JPEG output is checked across its full raster, not only at three representative sample points.

## Coverage

- Inspect all 400 pixels of the 20×20 JPEG output.
- Require the first 10×10 region to remain red-dominant and the adjacent 10×10 region to remain green-dominant, allowing JPEG compression variation.
- Require every pixel in the lower 10×20 region to remain near-white, proving the incomplete next source row does not leak into the JPEG background.
- Retain the existing representative checks and exhaustive PNG, SVG, and PDF checks.

## Validation

**IMPLEMENTED / LOCAL VALIDATION PENDING.** The exhaustive JPEG pixel assertions are added to `TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends`. Run:

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```
