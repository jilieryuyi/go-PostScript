## Increment 5354 — ImageType 1 planar DeviceRGB data sources

- [x] Extend ImageType 1 dictionary parsing with the optional `/MultipleDataSources` boolean.
- [x] Accept a three-element DeviceRGB `/DataSource` array with independently byte-aligned string and procedure sources.
- [x] Reuse the existing bounded execution-stack image continuation and planar interleaver for procedure sources.
- [x] Preserve ImageType 1 `/Decode` and `/Interpolate` through the planar path.
- [x] Add a 12-bit EPS regression checking PNG/SVG pixels, JPEG channel averages, and exact PDF RGB samples.
- [ ] Run `go test ./render -run '^TestRenderEPSImageType1MultipleDataSourcesAcrossBackends$' -count=1 -timeout=60s` on this exact revision.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Scope:** Currently limited to DeviceRGB and exactly three string/procedure component sources. Other color spaces and component counts remain unsupported.
