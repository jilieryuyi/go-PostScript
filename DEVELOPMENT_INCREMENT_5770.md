# Increment 5770: expand EPS-to-PDF geometry corpus to twelve filled icons

## Changes

Expanded `TestRenderEPSRepositoryCorpusPDFPageGeometry` from six to twelve real same-name EPS/PDF pairs in `eps/icons/filled`. Added:

- `affiliate`
- `air-balloon`
- `air-conditioning-disabled`
- `alarm-minus`
- `alarm-plus`
- `alarm-snooze`

Each fixture checks the reference PDF signature and positive MediaBox, renders the EPS source, validates the generated PDF signature and nonempty page content stream, and compares generated MediaBox dimensions with EPS bounds (0.01 pt tolerance).

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This is structural and page-geometry coverage, not pixel-level equivalence.