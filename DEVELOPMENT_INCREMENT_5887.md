# Increment 5887 — verify EPS SVG raster placement against the page viewport

## Change

- Extend the real `brand-parsinta.eps` SVG regression to transform all four corners of every embedded image using its affine matrix.
- Compare the union of transformed raster bounds with the generated SVG viewBox. This rejects valid-looking image payloads and invertible matrices that place the raster off-page, clip it unintentionally, or scale it to the wrong physical size.
- Retain data URI, PNG decoding, intrinsic dimensions, finite coefficients, nonsingular transform, and visible non-uniform pixel checks.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```

