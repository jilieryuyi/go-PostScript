# Increment 5918 — verify same-name PNG reference coverage across the EPS corpus

## Change

- Add case-insensitive same-stem PNG reference indexing with duplicate-stem rejection.
- Add a repository-wide EPS/PNG pairing test that requires every EPS source to have a same-directory PNG reference, except one explicitly named legacy PostScript sample with no PNG counterpart.
- Validate the PNG signature/header through Go's PNG decoder and require positive dimensions for every paired reference.
- Pin the legacy exception by exact corpus-relative source path and require that it remains present, so newly missing references fail rather than silently expanding the allowlist.

## Validation

- **Verified by the user locally.** Both focused tests passed; the repository-wide PNG reference coverage test completed in 133.276s.
- Commands executed:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry

```sh
go test ./render -run '^(TestIndexEPSPNGReferences|TestEPSRepositoryCorpusPNGReferenceCoverage)$' -count=1 -timeout=180s
```
 -count=1 -timeout=180s
go test ./render -run '^(TestIndexEPSPNGReferences|TestEPSRepositoryCorpusPNGReferenceCoverage)

```sh
go test ./render -run '^(TestIndexEPSPNGReferences|TestEPSRepositoryCorpusPNGReferenceCoverage)$' -count=1 -timeout=180s
```
 -count=1 -timeout=180s
```

- Results: `ok github.com/jilieryuyi/go-PostScript/render 12.732s` for the PDF corpus geometry check and `ok github.com/jilieryuyi/go-PostScript/render 133.276s` for PNG indexing and full corpus reference coverage.

- Focused command:

```sh
go test ./render -run '^(TestIndexEPSPNGReferences|TestEPSRepositoryCorpusPNGReferenceCoverage)$' -count=1 -timeout=180s
```
