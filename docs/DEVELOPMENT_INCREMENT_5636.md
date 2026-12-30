# Increment 5636 — cross-backend ImageType 1 interpolation parity

- Decode JPEG output and require the /Interpolate true rendering hint to change scaled raster pixels, not merely produce a valid JPEG file.
- Decode the PNG data URI embedded by SVG and compare every pixel with the standalone PNG backend, ensuring SVG preserves the same interpolated raster content.
- Keep the existing PDF /Interpolate dictionary assertion for both enabled and disabled cases.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1InterpolateAcrossBackends$' -count=1 -timeout=120s`.
