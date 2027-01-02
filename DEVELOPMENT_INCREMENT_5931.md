# Increment 5931 — require actual drawing data in SVG corpus references

## Evidence

The latest local debug log confirms `TestRenderBrandParsintaEPSSVGMatchesReference` passes after the prior coordinate-origin comparison correction. The repository-wide SVG coverage test already checks every EPS/SVG pair, but its validator previously treated an empty `<path/>` or `<image/>` element as drawable artwork.

## Change

- Require non-empty path data for `path`.
- Require non-empty `href` for `image` and `use`.
- Require the corresponding geometry attributes for rect/circle/ellipse/line/polyline/polygon.
- Accept text as drawable only when it contains non-whitespace character data.
- Add focused negative tests for empty placeholders and a positive text-content test.
- Apply the stricter validator to all same-directory EPS/SVG reference pairs in the corpus.

## Validation

- Implementation committed; local validation pending.
- Run: `go test ./render -run '^(TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage)$' -count=1 -timeout=180s`.
