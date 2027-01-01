# Increment 5902 — verify filled-icon PDF reference page containment

## Change

- Strengthened the real filled-icon EPS/PDF corpus regression.
- For each same-name PDF reference, require its MediaBox width and height to be at least the EPS page bounds, allowing 0.01 pt numeric tolerance.
- Preserve the generated PDF's strict EPS MediaBox parity and non-empty page content checks.

## Validation

**Verified:** the repository-root `debug.log` records the focused command passing (`render 50.520s`, exit 0):

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences -timeout=120s
```

The passing run checks the real filled-icon EPS/PDF corpus, reference MediaBox containment within 0.01 pt, generated PDF page geometry against EPS bounds, and non-empty page content streams.
 -count=1 -timeout=120s
```

The passing run checks the real filled-icon EPS/PDF corpus, reference MediaBox containment within 0.01 pt, generated PDF page geometry against EPS bounds, and non-empty page content streams.
