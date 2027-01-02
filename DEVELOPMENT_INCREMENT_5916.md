# Increment 5916 — validate real EPS SVG reference viewBox origin

## Change

- Parse and validate finite `viewBox` minimum X and Y coordinates, in addition to viewport width/height and `viewBox` dimensions.
- Do not compare raw viewBox origins across renderers: the real EPS and its pstoedit SVG reference use different vertical coordinate conventions (`0` versus `612`) while describing the same 180×180 viewport.
- Keep the same real fixture pair: `eps/icons/outline/brand-parsinta.eps` and `brand-parsinta.svg`.

## Validation

- **Verified locally.** The focused test passed on the user's current checkout in 4.654s.
- Command:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1 -timeout=120s
```
