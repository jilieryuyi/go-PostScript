# Increment 5956 — broaden deterministic EPS/PDF corpus sampling

## Goal

Increase real-document coverage in the bounded cross-backend PDF page-geometry regression without turning it into an unbounded full-corpus render test.

## Changes

- Raise the deterministic per-directory EPS/PDF sample limit in `TestRenderEPSRepositoryCorpusPDFPageGeometry` from four to five.
- Preserve sorted directory/candidate ordering and evenly spaced selection, so every directory with same-name EPS/PDF pairs remains represented.
- Each selected real EPS continues through raster, PNG, JPEG, SVG, and PDF validation, including lossless PNG pixel comparison, bounded JPEG error, SVG drawable/viewport validation, and generated PDF page/content checks.
- Reference files remain read-only.

## Validation

**IMPLEMENTED / LOCAL VALIDATION PENDING.** Run the focused corpus regression:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=180s
```
