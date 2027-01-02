# Increment 5638 — DeviceCMYK ImageType 1 interpolation parity

- Add a 2x2 DeviceCMYK ImageType 1 EPS fixture with distinct cyan, magenta, yellow, and black samples.
- Compare decoded PNG and JPEG pixels with /Interpolate disabled and enabled; require actual raster differences.
- Decode the SVG embedded PNG and verify its source dimensions and sample variation.
- Verify the SVG interpolation hint and PDF /Interpolate dictionary are conditional on the flag.
- **Implementation committed; local validation pending.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1CMYKInterpolateAcrossBackends$' -count=1 -timeout=120s`.
