# Increment 5885 — reject non-embedded SVG image resources in the real EPS regression

## Change

- Tighten the real `brand-parsinta.eps` SVG payload regression so every emitted `<image>` must use the renderer's embedded PNG data-URI representation.
- Previously, image elements with empty, external, or otherwise unsupported `href` values were skipped; the test could pass if a different image happened to contain a valid PNG payload.
- Fail immediately for any image element that does not carry a `data:image/png;base64,` URI, then continue decoding and validating every payload's PNG bytes, dimensions, visible pixels, and non-uniform content.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```

The inspected root `debug.log` only confirms the PDF page-selection Reader parity test; it does not validate the SVG payload regression. No pass is claimed.
