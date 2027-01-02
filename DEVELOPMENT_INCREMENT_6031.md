# Increment 6031 — Compare real EPS SVG raster color channels

## Change

- Strengthened the Increment 6030 real `brand-parsinta.eps` SVG embedded-PNG comparison.
- Compare red, green, and blue sample planes independently after compositing premultiplied pixels over white and area-normalizing to the reference dimensions.
- Calculate mean absolute error across all three visible color channels, so chromatic shifts that preserve grayscale luminance cannot pass unnoticed.

## Validation

Local execution is pending:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1
```

The root `debug.log` records Increment 6005 only and does not validate this increment.
