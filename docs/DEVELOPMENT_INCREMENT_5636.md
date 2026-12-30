# Increment 5636 — cross-backend ImageType 1 interpolation parity

- Decode PNG and JPEG output and verify that /Interpolate true changes observable raster pixels.
- Decode the SVG embedded PNG resource and verify it is a non-uniform 2x2 source image; do not assume a particular decoded row orientation.
- Verify SVG's interpolation hint and PDF's /Interpolate dictionary for enabled and disabled cases.
- Local verification: `go test ./render -run '^TestRenderEPSImageType1InterpolateAcrossBackends$' -count=1 -timeout=120s` passed; root `debug.log` reports `render 1.724s`, exit 0.
- **Status: COMPLETED / VERIFIED.**
