# Increment 5892 — respect full-page PDF reference geometry

## Change

- Correct the assumption that the same-name `brand-parsinta.pdf` has the same MediaBox as the cropped EPS page. The checked-in reference uses a full A4 page (595x842 pt), whereas the EPS and generated page-selection output use 180x180 pt.
- Keep the exact generated PDF to EPS bounds assertion and validate that the reference PDF page is large enough to contain those EPS dimensions.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85PDFPageSelectionMatchesEPSBounds$' -count=1 -timeout=120s
```
