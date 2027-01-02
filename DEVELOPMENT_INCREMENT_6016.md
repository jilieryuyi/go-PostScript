# Increment 6016 — validate SVG polyline and polygon coordinate pairs

- Reviewed the only root debug log. It is stale: it records Increment 6005's 27 filled-EPS PNG comparisons passing in 3.465s, and contains no runs for Increments 6006–6015.
- Tightened SVG `polyline` and `polygon` reference validation. A point list must contain at least two complete coordinate pairs, an even number of finite numeric values, and only valid comma/whitespace separators.
- Reject odd coordinate counts, one-point lists, malformed separators, and floating-point overflow. Existing finite point-list samples remain valid.
- This change affects only corpus-reference validation, not rendering.
- **Local validation pending:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
