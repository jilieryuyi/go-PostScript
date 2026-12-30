# Increment 5637 — grayscale ImageType 1 interpolation parity

- Add a DeviceGray ImageType 1 EPS fixture covering /Interpolate false and true.
- Decode PNG and JPEG output and require actual raster-pixel differences between the two modes.
- Decode the SVG embedded PNG data URI; verify the resource remains 2x2 and contains at least two distinct grayscale samples.
- Verify the SVG interpolation hint and PDF /Interpolate true entry are conditional on the flag.
- **Implementation committed; local validation pending.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1GrayInterpolateAcrossBackends$' -count=1 -timeout=120s`.
