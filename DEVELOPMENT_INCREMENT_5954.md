# Increment 5954 — exhaustively validate partial DeviceN raster coverage

## Goal

Strengthen the Increment 5953 EPS-to-PNG regression so it verifies the entire raster output rather than three representative samples.

## Coverage

- Check all 400 pixels of the 20×20 PNG output.
- Require the complete first source row to form two exact 10×10 opaque regions: red on the left and green on the right.
- Require every pixel in the second 10×10 output row to remain fully transparent, proving that the one-byte fragment of the next five-colorant row paints nowhere.
- Retain the existing JPEG sample checks and SVG/PDF source-pixel and soft-mask checks.

## Validation

**VERIFIED.** The latest repository-root `debug.log` records the focused test passing after syncing commit `993bb6b43ba778e5ecf751de482603088f1f0706` (`render 3.050s`, exit 0). The run includes the exhaustive 400-pixel PNG check, alongside the existing JPEG, SVG, and PDF assertions.

Run:

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```
