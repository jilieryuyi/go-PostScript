# Increment 5761: third EPS/SVG corpus geometry fixture

## Previous validation

The latest root `debug.log` confirms checkout pulled `5481b32`. Both focused corpus tests passed:

- `TestRenderEPSRepositoryCorpusGridGoldenRatio`
- `TestRenderEPSRepositoryCorpusAdCircleSVGGeometry`

The command exited 0.

## New coverage

Added `TestRenderEPSRepositoryCorpusAdjustmentsHorizontalSVGGeometry` using:

- `eps/icons/filled/adjustments-horizontal.eps`
- `eps/icons/filled/adjustments-horizontal.svg`

The EPS BoundingBox is 22 22 158 158 (136 x 136 pt); the same-name SVG viewBox is 22 634 136 136. The test verifies the reference and freshly rendered SVG viewBox dimensions against the EPS page bounds, with 0.01 pt tolerance. As with the other geometry fixtures, viewBox origins are intentionally not compared.

The repository also contains same-name PNG and PDF artifacts for this source, but this increment deliberately adds only the SVG geometry assertion; it does not claim those artifacts have been compared.

## Validation status

The new test is committed but not yet run. Execute:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpus(AdjustmentsHorizontalSVGGeometry|AdCircleSVGGeometry|GridGoldenRatio)$' -count=1 -v -timeout=120s
```

Reference artifacts remain read-only.
