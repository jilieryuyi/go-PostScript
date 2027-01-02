# Increment 6014 — validate finite SVG line coordinates

- Tighten SVG reference validation so a `line` counts as drawable only when all four coordinates are present and contain no NaN, infinity, or floating-point overflow.
- Reuse the existing numeric-token validator to keep path, polyline, polygon, and line coordinate checks consistent.
- Add rejection cases for NaN, positive infinity, positive overflow, and negative overflow; retain valid signed and scientific-notation line coordinates.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
