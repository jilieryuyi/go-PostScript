# Increment 5917 — reject non-finite generated SVG viewport geometry

## Change

- Strengthen the sampled real EPS corpus SVG backend validation to reject NaN and infinite viewport width/height values.
- Validate all four generated SVG viewBox values as finite, including the minimum X/Y origin, while retaining positive dimensions and viewport-to-viewBox size parity checks.
- Keep the deterministic same-name EPS/PDF corpus sampling and its existing real-fixture coverage.

## Validation

- **Implementation committed; focused local validation pending.**
- Focused command:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -timeout=180s
```
