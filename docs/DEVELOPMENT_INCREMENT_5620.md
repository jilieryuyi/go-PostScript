# Increment 5620 — ImageType 1 interpolation pipeline

- Confirmed the packed procedure truncation regression and the related 12-bit ImageType 1 padding/Decode matrix passed in the latest root `debug.log` (render 7.243s, exit 0).
- Added an end-to-end ImageType 1 `/Interpolate false/true` regression using a scaled 2×2 DeviceRGB image.
- The test exercises PNG, JPEG, SVG, and PDF entry points; it verifies raster dimensions, valid JPEG output, embedded SVG PNG data, and the PDF image XObject's `/Interpolate true` entry only when requested.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Next focused command:** `go test ./render -run '^TestRenderEPSImageType1InterpolateAcrossBackends$' -count=1 -timeout=120s`.
