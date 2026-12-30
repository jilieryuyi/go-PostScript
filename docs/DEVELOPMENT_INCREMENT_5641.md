# Increment 5641 — Separation procedure-backed ImageType 1 interpolation

- Add a second Separation ImageType 1 interpolation regression with a procedure-backed `/DataSource` returning the complete 2x2 sample payload.
- Compare decoded PNG and JPEG pixels with `/Interpolate` disabled and enabled; require observable raster differences.
- Verify SVG interpolation hints and PDF image dictionary interpolation metadata remain conditional on `/Interpolate`.
- The existing direct-string Separation regression remains unchanged.
- **Implementation committed; local validation pending.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1SeparationInterpolateProcedureSourceAcrossBackends$' -count=1 -timeout=120s`.
