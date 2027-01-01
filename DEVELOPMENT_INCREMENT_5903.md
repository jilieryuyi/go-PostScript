# Increment 5903 — validate filled-icon PDF reference page content

## Change

- Strengthened `TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences`.
- Each same-name PDF reference must now contain a resolvable `/Contents` indirect object and a non-empty decoded page content stream before its MediaBox is used as a geometry reference.
- Existing EPS bounds containment and generated PDF page geometry/content assertions remain unchanged.

## Validation

Local validation is pending. Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences$' -count=1 -timeout=120s
```
