## Increment 5351 — target the actual mixed-planar compile collision

- [x] Reinspect the full test source and identify that Increment 5350 renamed a similarly named PDF slice in an earlier test rather than the declaration reported by the compiler.
- [x] Restore the unrelated earlier assertion and rename the PDF expected sample slice only inside `TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends`.
- [ ] Run the focused mixed-planar cross-backend regression on this exact `main` revision.
- **Status: CORRECTED SOURCE PATCH PREPARED / LOCAL VALIDATION PENDING.**
- **Next focused command:** `go test ./render -run '^TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends$' -count=1 -timeout=60s`.
