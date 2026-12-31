# Increment 5760: add a second real EPS/SVG geometry fixture

## Previous validation

The latest root `debug.log` confirms that the checkout pulled `f93a892` and the focused `TestRenderEPSRepositoryCorpusGridGoldenRatio` test passed (exit code 0). This validates the compile fix and the existing grid-goldenratio fixture.

## New coverage

Added `TestRenderEPSRepositoryCorpusAdCircleSVGGeometry` using the checked-in pair:

- `eps/icons/filled/ad-circle.eps`
- `eps/icons/filled/ad-circle.svg`

The fixture's EPS BoundingBox is 150 x 150 pt and the same-name SVG viewBox is 150 x 150 units. The test checks that the reference SVG geometry agrees with the source EPS page bounds, renders the EPS through `RenderSVG`, and checks the generated SVG viewBox against those same source bounds with a 0.01 pt tolerance. It intentionally compares dimensions, not viewBox origins or path-by-path visual equivalence.

## Validation status

The new test is committed but has not yet been run. Execute:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpus(AdCircleSVGGeometry|GridGoldenRatio)$' -count=1 -v -timeout=120s
```

The reference SVG is read-only. Continue preferring real `/eps` corpus fixtures whose same-name reference geometry is demonstrably suitable for the metric under test.
