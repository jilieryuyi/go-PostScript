## Increment 5352 — limit the rename to the target test

- [x] Review the exact target function and the following function after Increment 5351.
- [x] Keep the PDF expected-byte slice named `expectedRGBBytes` only in the mixed string/procedure test; restore the next function's local `expectedRGB` references.
- [ ] Run the focused mixed-planar cross-backend regression on this exact `main` revision.
- **Status: PATCH SCOPE CORRECTED / RUNTIME VALIDATION PENDING.**
- **Next focused command:** `go test ./render -run '^TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends$' -count=1 -timeout=60s`.
