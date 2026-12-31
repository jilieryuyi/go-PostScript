# Increment 5771: expand EPS-to-PDF geometry corpus to eighteen filled icons

## Changes

Expanded `TestRenderEPSRepositoryCorpusPDFPageGeometry` from twelve to eighteen real same-name EPS/PDF pairs in `eps/icons/filled`. Added:

- `alarm`
- `album`
- `alert-circle`
- `alert-hexagon`
- `alert-octagon`
- `alert-square-rounded`

Each fixture checks the reference PDF signature and positive MediaBox, renders the EPS source, validates the generated PDF signature and nonempty page content stream, and compares generated MediaBox dimensions with EPS bounds (0.01 pt tolerance).

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This is structural and page-geometry coverage, not pixel-level equivalence.