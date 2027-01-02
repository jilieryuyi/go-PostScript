# Increment 5800: make SVG placeholder checks line-ending independent

## Latest test result

The root `debug.log` from the previous revision reports:

- `TestEvenlySpacedEPSPDFSampleIndices`: passed.
- `TestIndexEPSSVGReferences` and `TestIndexEPSPDFReferences`: passed.
- `TestValidateEPSCorpusSVGReference`: all five subtests passed.
- `TestEPSRepositoryCorpusSVGReferenceCoverage`: failed because the XML-declaration-only known placeholder was read as CRLF on Windows but the allowlist expected LF.
- `TestRenderEPSRepositoryCorpusPDFPageGeometry`: all 44 deterministic EPS/PDF samples passed across 11 directories.

## Change

The allowlist now canonicalizes CRLF pairs to LF before comparing the XML-declaration-only placeholder against its exact expected repository content. The comparison remains strict: any content difference other than working-tree line-ending conversion still fails. The six zero-byte placeholders continue to require exact empty content.

## Validation

Pending local execution on this revision:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```

No pass is claimed for Increment 5800 until the new run confirms the complete 7,823-pair scan and the 44 geometry samples.
