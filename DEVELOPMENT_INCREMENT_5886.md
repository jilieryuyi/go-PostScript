# Increment 5886 — validate real EPS SVG image placement transforms

## Change

- Extend the real `brand-parsinta.eps` SVG embedded-image regression beyond PNG payload decoding and dimensions.
- Parse every image element's six SVG affine coefficients and reject malformed, non-finite, or singular transforms. A valid embedded raster must also have a usable placement transform; nonzero pixels alone do not establish renderable SVG output.
- Keep the existing requirement that every image uses an embedded PNG data URI and that each decoded payload contains visible, non-uniform pixels.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```

The preceding root `debug.log` confirms Increment 5885's URI/payload test passed, but does not include this new affine-transform assertion.
