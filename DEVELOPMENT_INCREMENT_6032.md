# Increment 6032 — Validate real EPS SVG embedded-image placement

## Change

- Extended the real `brand-parsinta.eps` SVG reference regression to resolve SVG transform lists (`matrix`, `translate`, and `scale`) through nested elements.
- Compute the transformed bounds of the single embedded raster image in each document and require all four edges to match that SVG's own viewBox.
- This complements the existing RGB pixel comparison: matching PNG samples alone cannot detect an image translated, scaled, or positioned outside its intended viewport.

## Validation

Local execution is pending:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1
```

The checked-in root `debug.log` contains only an Increment 6005 run and does not validate this increment.
