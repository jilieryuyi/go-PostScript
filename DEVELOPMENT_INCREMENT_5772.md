# Increment 5772: expand EPS-to-PDF geometry corpus to twenty-four filled icons

## Changes

Expanded `TestRenderEPSRepositoryCorpusPDFPageGeometry` from eighteen to twenty-four real same-name EPS/PDF pairs in `eps/icons/filled`. Added:

- `alert-square`
- `alert-triangle`
- `align-box-bottom-center`
- `align-box-bottom-left`
- `align-box-bottom-right`
- `analyze`

All six source EPS files and same-name PDF references were confirmed present in the repository. Each fixture uses the existing checks for reference PDF signature and positive MediaBox, generated PDF signature and nonempty page content stream, and generated page dimensions against EPS bounds (0.01 pt tolerance).

## Validation

**Status: VERIFIED BY LOCAL TEST.** The root `debug.log` fast-forwarded to `a83e047579720ef6246e41c6182f7122424ac401`, ran the focused command below, passed all twenty-four fixture subtests, and exited 0 (`ok github.com/jilieryuyi/go-PostScript/render 2.375s`).



```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This is structural and page-geometry coverage, not pixel-level equivalence.
