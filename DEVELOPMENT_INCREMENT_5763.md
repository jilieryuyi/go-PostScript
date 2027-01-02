# Increment 5763: expand the shared EPS/SVG geometry fixture set

## Previous validation

The latest root `debug.log` confirms that checkout pulled `c900292`. The focused command passed and explicitly ran:

- `GridGoldenRatio`
- `AdCircleSVGGeometry/ad-circle`
- `AdCircleSVGGeometry/adjustments-horizontal`

Exit code was 0.

## Additional corpus fixtures

Added two further subtests to the existing `TestRenderEPSRepositoryCorpusAdCircleSVGGeometry` top-level test. They share `testRenderEPSRepositoryCorpusSVGGeometry`:

- `ad`: EPS BoundingBox 15 30 165 150 (150 x 120 pt); same-name SVG viewBox 15 642 150 120.
- `adjustments`: EPS BoundingBox 22 22 158 158 (136 x 136 pt); same-name SVG viewBox 22 634 136 136.

Both pairs have matching width and height, so they are suitable for the current page-geometry assertion. Each subtest validates the reference SVG and newly rendered SVG dimensions against the parsed EPS page bounds with 0.01 pt tolerance. Origins are not compared.

## Validation status

The two new subtests are committed but not yet run. Execute:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpus(AdCircleSVGGeometry|GridGoldenRatio)$' -count=1 -v -timeout=120s
```

The existing focused command now covers four SVG fixtures plus the grid-goldenratio integration test. No reference artifacts are modified.
