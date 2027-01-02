# Increment 5621 — verify interpolation changes raster samples

- Local validation from the latest root `debug.log` confirms Increment 5620 passes across PNG, JPEG, SVG, and PDF entry points (3.108s, exit 0).
- Strengthened `TestRenderEPSImageType1InterpolateAcrossBackends`: it now captures every decoded PNG pixel for both `/Interpolate false` and `/Interpolate true` and requires the two raster results to differ.
- This checks actual raster interpolation behavior, rather than merely successful encoding and PDF dictionary metadata.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1InterpolateAcrossBackends$' -count=1 -timeout=120s`.
