# Increment 6013 — extend SVG shape dimension range coverage

- Extend the SVG corpus validator's range-error regressions beyond rectangle dimensions.
- Cover overflow and underflow with percentage and font-relative units, plus circle and ellipse dimensions.
- Exercise the shared positive-length validation path for every supported shape dimension category.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** The GitHub editing environment cannot execute Go tests.
- **Focused command:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
