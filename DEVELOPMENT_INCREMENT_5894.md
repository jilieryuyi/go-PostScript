# Increment 5894 — decoded PDF image pixels

## Change

- Extend the real `brand-parsinta.eps` PDF page-selection regression beyond object-graph checks: decode the referenced image XObject's Flate stream, validate its dimensions/sample count, and require multiple distinct pixel values.
- Reuse the repository's existing PDF page-resource helper and add a focused decoded-sample extractor for the actual referenced image object.

## Validation

Verified by the latest root debug.log: the focused test passed (render 2.772s, exit 0).

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85PDFPageSelectionMatchesEPSBounds$' -count=1 -timeout=120s
```
