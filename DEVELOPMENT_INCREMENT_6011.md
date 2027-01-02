# Increment 6011 — reject out-of-range SVG shape dimensions

- Tighten `validateEPSCorpusSVGReference` so numeric shape dimensions that overflow to infinity or underflow to zero do not count as drawable geometry.
- Preserve acceptance of non-numeric CSS length expressions such as `calc()`.
- Add negative regression cases for `1e-9999` and `1e9999` shape dimensions.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** The GitHub editing environment cannot execute Go tests.
- **Focused command:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
