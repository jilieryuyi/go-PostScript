# Increment 5886 — validate real EPS SVG image placement transforms

## Change

- Extend the real `brand-parsinta.eps` SVG embedded-image regression beyond PNG payload decoding and dimensions.
- Parse every image element's six SVG affine coefficients and reject malformed, non-finite, or singular transforms. A valid embedded raster must also have a usable placement transform; nonzero pixels alone do not establish renderable SVG output.
- Keep the existing requirement that every image uses an embedded PNG data URI and that each decoded payload contains visible, non-uniform pixels.

## Validation

Verified by the root `debug.log` after this revision was pulled:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```

The log records the focused test passing in 2.566s (exit 0), including the Increment 5886 affine-transform assertion.
