# Increment 5889 — compare rendered SVG payload with the same-name PNG reference

## Change

- Extend the real `brand-parsinta.eps` SVG regression to decode `eps/icons/outline/brand-parsinta.png` and compare it directly with the PNG payload embedded in the freshly rendered SVG.
- Require identical raster dimensions and foreground IoU >= 0.70, in addition to the existing comparison with the same-name SVG reference.
- This validates image content across SVG and PNG reference formats rather than relying solely on the SVG reference container.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```
