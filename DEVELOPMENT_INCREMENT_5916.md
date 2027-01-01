# Increment 5916 — validate real EPS SVG reference viewBox origin

## Change

- Extend `TestRenderBrandParsintaEPSSVGMatchesReference` to parse and validate finite `viewBox` minimum X and Y coordinates, in addition to viewport width/height and viewBox dimensions.
- Do not compare raw viewBox origins across renderers: the real EPS and its pstoedit SVG reference use different vertical coordinate conventions (`0` versus `612`) while describing the same 180×180 viewport.
- Keep the same real fixture pair: `eps/icons/outline/brand-parsinta.eps` and `brand-parsinta.svg`.

## Validation

- **Corrected after local validation exposed an invalid assumption; focused validation pending.**
- Focused command:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1 -timeout=120s
```
