# Increment 5769: validate emitted PDF page content streams

## Changes

Strengthened `TestRenderEPSRepositoryCorpusPDFPageGeometry` for all six real filled-icon EPS/PDF pairs. Instead of only checking that the generated PDF contains the `/Contents` token, the test now parses the page's indirect content-object reference, extracts its stream using the existing PDF test helper, and rejects an empty or whitespace-only stream.

This is a structural check that ensures the renderer emitted page content bytes. It does not establish visual equivalence with the reference PDF.

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```