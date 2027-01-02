## Increment 5350 — mixed planar JPEG assertion compile fix

- [x] Read the latest root `debug.log`: the focused mixed-source test fails during compilation because the PDF expected-byte slice redeclares the JPEG channel-average accumulator name `expectedRGB`.
- [x] Rename the PDF byte slice to `expectedRGBBytes`; keep the JPEG average-color assertions and exact PDF sample comparison intact.
- [ ] Run the focused cross-backend regression on the corrected `main` head.
- **Status: SOURCE FIX PREPARED / EXACT-REVISION VALIDATION PENDING.**
- **Next focused command:** `go test ./render -run '^TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends$' -count=1 -timeout=60s`.
