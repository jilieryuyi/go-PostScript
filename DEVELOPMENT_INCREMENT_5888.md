# Increment 5888 — compare SVG embedded raster with the same-name SVG reference

## Change

- Decode the embedded PNG from the rendered `brand-parsinta.eps` SVG and from the same-name `brand-parsinta.svg` reference.
- Require equal decoded dimensions and foreground intersection-over-union of at least 0.70.
- Preserve the existing strict data URI, PNG decoding, finite/nonsingular affine transform, transformed image-corner viewport coverage, and visible/non-uniform pixel assertions.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```
