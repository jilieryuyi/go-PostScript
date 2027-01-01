# Increment 5902 — verify filled-icon PDF reference page containment

## Change

- Strengthened the real filled-icon EPS/PDF corpus regression.
- For each same-name PDF reference, require its MediaBox width and height to be at least the EPS page bounds, allowing 0.01 pt numeric tolerance.
- Preserve the generated PDF's strict EPS MediaBox parity and non-empty page content checks.

## Validation

Local validation is pending. Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences$' -count=1 -timeout=120s
```
