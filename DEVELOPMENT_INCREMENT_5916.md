# Increment 5916 — compare real EPS SVG reference viewBox origin

## Change

- Extend `TestRenderBrandParsintaEPSSVGMatchesReference` to retain and compare the SVG `viewBox` minimum X and Y coordinates, in addition to viewport width/height and viewBox dimensions.
- This catches translated viewports that have identical dimensions but place the rendered artwork in a different coordinate region.
- Keep the same real fixture pair: `eps/icons/outline/brand-parsinta.eps` and `brand-parsinta.svg`.

## Validation

- **Implemented; local validation pending.**
- Focused command:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1 -timeout=120s
```
