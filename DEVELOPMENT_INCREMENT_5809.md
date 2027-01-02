# Increment 5809: validate outline-icon PNG and SVG conversion corpus

## Scope

The `eps/icons/outline` directory contains 5,750 same-name EPS, PNG, SVG, and PDF files.

## Implementation

- Added `TestRenderEPSRepositoryCorpusOutlineIconPNGReferences`, which renders each EPS to PNG and compares decoded dimensions and foreground overlap with its same-name PNG reference.
- Added `TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences`, which renders each EPS to SVG and checks generated page dimensions and non-empty vector paths alongside validation of its same-name SVG reference.
- These tests fail if an EPS is missing its same-name PNG or SVG, because the repository inventory confirms complete pairing.

## Validation

The latest root `debug.log` verifies Increment 5808 on its changed revision. The focused SVG page transform/viewport test passed in 2.890s with exit code 0.

The new Increment 5809 corpus groups have not yet been run. No pass is claimed.

Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=600s
```
