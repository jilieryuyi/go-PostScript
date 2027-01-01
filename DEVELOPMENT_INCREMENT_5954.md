# Increment 5954 — exhaustively validate partial DeviceN raster coverage

## Goal

Strengthen the Increment 5953 EPS-to-PNG regression so it verifies the entire raster output rather than three representative samples.

## Coverage

- Check all 400 pixels of the 20×20 PNG output.
- Require the complete first source row to form two exact 10×10 opaque regions: red on the left and green on the right.
- Require every pixel in the second 10×10 output row to remain fully transparent, proving that the one-byte fragment of the next five-colorant row paints nowhere.
- Retain the existing JPEG sample checks and SVG/PDF source-pixel and soft-mask checks.

## Validation

**IMPLEMENTED / LOCAL VALIDATION PENDING.** The exhaustive pixel loop is added to `TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends`. Run:

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```
