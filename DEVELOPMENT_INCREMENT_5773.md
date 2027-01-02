# Increment 5773: expand EPS-to-PDF geometry corpus to thirty filled icons

## Changes

Expanded `TestRenderEPSRepositoryCorpusPDFPageGeometry` from twenty-four to thirty real same-name EPS/PDF pairs in `eps/icons/filled`. Added:

- `aperture`
- `app-window`
- `apple`
- `apps`
- `archive`
- `arrow-autofit-content`

All six source EPS files and same-name PDF references were confirmed present. Each fixture reuses the existing checks for reference PDF signature and positive MediaBox, generated PDF signature and nonempty page content stream, and generated page dimensions against EPS bounds (0.01 pt tolerance).

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This is structural and page-geometry coverage, not pixel-level equivalence.
