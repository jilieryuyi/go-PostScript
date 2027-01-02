# Increment 5891 — compare EPS page-selection PDF geometry with the same-name PDF

## Change

- Extend the `brand-parsinta.eps` page-selection PDF regression to read `brand-parsinta.pdf`, validate its PDF signature and MediaBox, and compare its physical page dimensions with the generated page-selection PDF.
- The generated PDF is still independently checked against the source EPS page bounds with a 0.01 pt tolerance.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85PDFPageSelectionMatchesEPSBounds$' -count=1 -timeout=120s
```
