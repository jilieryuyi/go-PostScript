# Increment 5915 — compare real EPS SVG output with its same-name reference

## Change

- Add `TestRenderBrandParsintaEPSSVGMatchesReference` for the real fixture `eps/icons/outline/brand-parsinta.eps` and paired `brand-parsinta.svg`.
- Render through the public `RenderSVG` API and parse both documents as XML.
- Require SVG namespace roots and non-empty drawable content in generated and reference documents.
- Compare width, height, and viewBox dimensions with a 0.01 tolerance. The comparison is semantic rather than byte-for-byte because SVG serializers may differ in formatting and grouping.

## Validation

- **Implemented; local validation pending.** The latest root `debug.log` (after syncing `a2139334f`) confirms the PNG and JPEG reference tests passed (`render 1.741s` and `1.375s`, exit 0), but does not contain the focused SVG test result.
- Focused command:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1 -timeout=120s
```
