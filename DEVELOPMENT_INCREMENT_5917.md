# Increment 5917 — reject non-finite generated SVG viewport geometry

## Change

- Strengthen the sampled real EPS corpus SVG backend validation to reject NaN and infinite viewport width/height values.
- Validate all four generated SVG viewBox values as finite, including the minimum X/Y origin, while retaining positive dimensions and viewport-to-viewBox size parity checks.
- Keep the deterministic same-name EPS/PDF corpus sampling and its existing real-fixture coverage.

## Validation

- **Verified by the user locally.** The focused corpus geometry test passed in 10.405s.
- Command executed:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry -count=1 -timeout=180s
```

- Result: `ok github.com/jilieryuyi/go-PostScript/render 10.405s`.
- The separate `TestRenderBrandParsintaEPSSVGMatchesReference` check also passed in 1.226s during the same run; it is supplementary and does not replace the corpus geometry test.

- Focused command:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -timeout=180s
```
 -count=1 -timeout=180s
```
 -count=1 -timeout=180s
```

- Result: `ok github.com/jilieryuyi/go-PostScript/render 10.405s`.
- The separate `TestRenderBrandParsintaEPSSVGMatchesReference` check also passed in 1.226s during the same run; it is supplementary and does not replace the corpus geometry test.

- Focused command:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -timeout=180s
```
