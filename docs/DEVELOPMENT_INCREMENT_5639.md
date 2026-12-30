# Increment 5639 — DeviceN ImageType 1 interpolation parity

- Add a two-colorant DeviceN ImageType 1 EPS fixture with an explicit matching image ColorSpace descriptor and tint transform.
- Compare decoded PNG and JPEG pixels with /Interpolate disabled and enabled; require observable raster differences.
- Decode the SVG embedded PNG and verify source dimensions and sample variation.
- Verify the SVG interpolation hint and PDF /Interpolate dictionary are conditional on the flag.
- **Implementation committed; local validation pending.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1DeviceNInterpolateAcrossBackends$' -count=1 -timeout=120s`.
