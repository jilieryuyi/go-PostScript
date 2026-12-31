# Increment 5799: pin exact contents of known incomplete SVG references

## Findings

The seven existing invalid same-name SVG references comprise six zero-byte files and one 38-byte XML-declaration-only file:

- `icons/filled/square-rounded-chevrons-left.svg`
- `icons/outline/file-diff.svg`
- `icons/outline/math-greater.svg`
- `icons/outline/message-2-code.svg`
- `icons/outline/photo-sensor-3.svg`
- `icons/outline/refresh-off.svg`
- `ps-samples/00dingens__Postscript__Postscript-master__Optische1 Kopie.svg`

## Change

The corpus allowlist now records the exact expected bytes and expected validation error for each path. A changed placeholder fails with a diagnostic showing the unexpected content; it cannot be silently accepted merely because it still lacks an SVG root.

## Validation

Pending local execution:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```

No test pass is claimed for this increment.
