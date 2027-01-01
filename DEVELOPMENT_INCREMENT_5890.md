# Increment 5890 — compare SVG and PNG references across raster resolutions

## Change

- Added `rasterForegroundIoUResampled`, which maps two non-empty images to the smaller raster grid and compares foreground coverage at corresponding pixel centers.
- Use normalized comparison for the rendered SVG's embedded 750x750 raster versus the 360x360 same-name PNG page reference.
- Preserve exact size and foreground parity checks for the rendered SVG payload versus the same-name SVG's embedded payload.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```
