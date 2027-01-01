# Increment 5915 — compare real EPS SVG output with its same-name reference

## Change

- Add `TestRenderBrandParsintaEPSSVGMatchesReference` for the real fixture `eps/icons/outline/brand-parsinta.eps` and paired `brand-parsinta.svg`.
- Render through the public `RenderSVG` API and parse both documents as XML.
- Require SVG namespace roots and non-empty drawable content in generated and reference documents.
- Compare width, height, and viewBox dimensions with a 0.01 tolerance. The comparison is semantic rather than byte-for-byte because SVG serializers may differ in formatting and grouping.

## Validation

- **Verified:** the latest root `debug.log` (after `git pull` reported already up to date) records `TestRenderBrandParsintaEPSSVGMatchesReference` passing (`render 1.088s`, exit 0). The test validates generated SVG namespace, drawable content, width/height, and viewBox dimensions against the same-name reference.
- Focused command:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1 -timeout=120s
```
