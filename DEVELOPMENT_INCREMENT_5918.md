# Increment 5918 — verify same-name PNG reference coverage across the EPS corpus

## Change

- Add case-insensitive same-stem PNG reference indexing with duplicate-stem rejection.
- Add a repository-wide EPS/PNG pairing test that requires every EPS source to have a same-directory PNG reference, except one explicitly named legacy PostScript sample with no PNG counterpart.
- Validate the PNG signature/header through Go's PNG decoder and require positive dimensions for every paired reference.
- Pin the legacy exception by exact corpus-relative source path and require that it remains present, so newly missing references fail rather than silently expanding the allowlist.

## Validation

- **Implementation committed; focused local validation pending.**
- Focused command:

```sh
go test ./render -run '^(TestIndexEPSPNGReferences|TestEPSRepositoryCorpusPNGReferenceCoverage)$' -count=1 -timeout=180s
```
