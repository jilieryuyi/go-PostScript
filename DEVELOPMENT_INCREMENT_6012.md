# Increment 6012 — SVG dimension unit boundary coverage

- Extend out-of-range SVG shape dimension regressions to include unit-bearing values: `1e-9999px` and `1e9999pt`.
- Confirm non-numeric CSS `calc()` dimensions remain accepted.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** Go tests cannot be executed from the GitHub editing environment.
- **Focused command:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
