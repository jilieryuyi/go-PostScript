# Increment 6079 — PDF reference geometry validation

## Change

Extended `TestRenderPSamplesAllPDFReferenceContent` so every same-name PDF reference in the flat `eps/ps-samples` corpus must have a MediaBox whose width and height match the parsed EPS page bounds within 0.01 pt.

Increment 6078 already checks the generated PDF against the EPS bounds. This increment applies the same geometric requirement to the paired reference PDF, preventing a valid PDF header, positive dimensions, and non-empty content stream from passing when its page size is unrelated to the EPS source.

## Validation

Local validation is pending. The connected GitHub editing environment cannot execute Go tests.

```sh
go test ./render -run '^TestRenderPSamplesAllPDFReferenceContent$' -count=1 -timeout=180s
```
