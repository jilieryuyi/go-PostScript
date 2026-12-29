# Increment 5371 — 12-bit planar ImageType 1 partial-row EOF

## Increment — 12-bit planar ImageType 1 partial-row EOF

- [x] Verify the latest root `debug.log` reports `TestImageDictionarySupportsTwelveBitSamples` passing on the current main checkout (vm 0.752s, exit 0).
- [x] Add an EPS regression for 12-bit DeviceRGB `/MultipleDataSources true` with independently byte-aligned component planes and a procedure-backed green plane.
- [x] Exercise EOF after a complete first scanline plus a partial second scanline.
- [x] Verify PNG/SVG alpha and RGB values, JPEG white-background compositing, PDF RGB samples, and PDF soft-mask samples.
- [ ] Run the focused cross-backend regression on the user's local Go 1.26 checkout.
- **Status: TEST ADDED / LOCAL VALIDATION PENDING.**
- **Next:** `go test ./render -run '^TestRenderEPSImageType1MultipleDataSources12BitPartialRowEOFAcrossBackends$' -count=1 -timeout=60s`.
