# Increment 6081 — reject visually blank generated PDF content streams

## Change

- Added `pdfContentStreamHasPaintOperator` to the EPS/PDF reference test helpers.
- The scanner recognizes PDF path paint, text-showing, XObject, and shading operators while ignoring comments, literal strings, hex strings, and name operands.
- Added focused table coverage for positive paint operators and misleading non-paint content.
- Strengthened `TestRenderPSamplesAllPDFReferenceContent`: every generated PDF page content stream must now contain a recognized painting operator in addition to being non-empty and having valid EPS-derived page geometry.
- This is a structural sanity check, not a PDF raster comparison. The test does not claim visual equivalence with the same-name reference PDF.

## Validation

Local Go execution is not available through the connected GitHub editing session. No test pass is claimed.

Run the focused regression on the checkout containing this commit:

```sh
go test ./render -run '^(TestPDFContentStreamHasPaintOperator|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s
```

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
