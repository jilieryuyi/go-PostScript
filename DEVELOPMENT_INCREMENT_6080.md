# Increment 6080 — require complete EPS/PDF sample pairing

## Change

Strengthened `TestRenderPSamplesAllPDFReferenceContent` so every EPS source in the flat `eps/ps-samples` corpus must have a same-name PDF reference. Previously, an EPS file without a matching PDF was silently skipped as long as at least one pair remained, allowing reference-corpus coverage to shrink unnoticed.

The current remote corpus contains 18 EPS files and all 18 have same-name PDF references. Existing reference structure/content checks and generated PDF page-geometry/content checks remain unchanged.

## Validation

Local validation is pending. The connected GitHub editing environment cannot execute Go tests.

```sh
go test ./render -run '^TestRenderPSamplesAllPDFReferenceContent$' -count=1 -timeout=180s
```
