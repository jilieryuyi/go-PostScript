# Increment 5640 — Separation ImageType 1 interpolation parity

- Add a 2x2 Separation ImageType 1 EPS fixture with a one-component tint sample stream and a tint transform to DeviceRGB.
- Compare decoded PNG and JPEG pixels with /Interpolate disabled and enabled; require observable raster differences.
- Decode the SVG embedded PNG and verify source dimensions and sample variation.
- Verify the SVG interpolation hint and PDF /Interpolate dictionary are conditional on the flag.
- **Implementation committed; local validation pending.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1SeparationInterpolateAcrossBackends$' -count=1 -timeout=120s`.
