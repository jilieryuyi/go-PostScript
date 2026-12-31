# Increment 5798: explicitly track seven incomplete legacy SVG references

## Verified findings

The latest root `debug.log` shows the Increment 5797 corpus test failed while the 44 sampled EPS/PDF render cases passed. Of 7,823 same-name EPS/SVG pairs, 7,816 SVG documents validated and seven lacked an SVG root.

Direct inspection found six zero-byte SVG files and one file containing only an XML declaration:

- `icons/filled/square-rounded-chevrons-left.svg`
- `icons/outline/file-diff.svg`
- `icons/outline/math-greater.svg`
- `icons/outline/message-2-code.svg`
- `icons/outline/photo-sensor-3.svg`
- `icons/outline/refresh-off.svg`
- `ps-samples/00dingens__Postscript__Postscript-master__Optische1 Kopie.svg`

## Changes

- Added an explicit allowlist for exactly these seven known incomplete legacy references, with the expected validation error.
- The corpus test still rejects any unlisted invalid SVG, missing EPS/SVG pair, stale allowlist entry, or allowlisted file that unexpectedly becomes valid.
- Report valid SVG references and tracked incomplete placeholders separately.
- Added a unit test confirming an empty document is rejected for lacking an SVG root.

The seven source fixtures remain unchanged; this increment records their existing state rather than inventing replacement artwork.

## Validation

The corrected full-corpus scan and all helper tests are pending local execution.

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestIndexEPSSVGReferences|TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
