# Increment 6082 — keep inline-image bytes out of PDF operator scans

- Extend the generated-PDF paint sanity scanner to recognize a valid inline-image block (BI / ID / EI) as a painting operation.
- Treat inline-image payload as opaque binary data. Bytes inside the payload that happen to spell path/text/XObject operators must not be interpreted as independent content-stream operators.
- Add focused cases for a valid inline image and an unterminated inline-image payload containing paint-looking bytes.
- Keep the scanner explicitly scoped as a structural smoke check; it is not a complete PDF content-stream parser and does not replace rendered-page comparison.

## Validation

Pending local execution:

```sh
go test ./render -run '^(TestPDFContentStreamHasPaintOperator|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s
```

The current editing connection cannot execute Go tests. The current root debug*.log was not available in the conversation or Library, so no passing result is claimed.

## Corpus and outputs

- Sources: every flat .eps file in eps/ps-samples.
- References: same-directory, case-insensitive same-stem .pdf files indexed by indexEPSPDFReferences; each reference is parsed for page geometry and a non-empty page content stream.
- Backend: EPS to generated PDF via RenderPDF.
- Comparison performed: generated PDF page geometry against parsed EPS bounds, plus generated page-content painting-operator smoke validation. This increment does not rasterize PDFs or claim pixel/visual equivalence with reference PDFs.
- Reference files remain unchanged; generated PDFs remain in test-managed memory buffers.

## Next

- Add actual rendered-page comparison only after confirming a deterministic PDF rasterizer/oracle is available in the supported local test environment.
