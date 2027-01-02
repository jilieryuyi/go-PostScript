# Increment 5955 — exhaustively validate partial DeviceN JPEG coverage

## Goal

Extend the cross-backend partial DeviceN EPS regression so JPEG output is checked across its full raster, not only at three representative sample points.

## Coverage

- Inspect all 400 pixels of the 20×20 JPEG output.
- Require the first 10×10 region to remain red-dominant and the adjacent 10×10 region to remain green-dominant, allowing JPEG compression variation.
- Require every pixel in the lower 10×20 region to remain near-white, proving the incomplete next source row does not leak into the JPEG background.
- Retain the existing representative checks and exhaustive PNG, SVG, and PDF checks.

## Validation

**VERIFIED.** The latest repository-root `debug.log` records `go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```
 -count=1 -timeout=120s` passing after syncing commit `939ab207282ca9eacf9713dd35fe9c2543f06d83` (`render 2.447s`, exit 0). All 400 JPEG pixels satisfy the red-dominant, green-dominant, or near-white region constraints; the same run also passes the exhaustive PNG and SVG/PDF checks.

Run:

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```
