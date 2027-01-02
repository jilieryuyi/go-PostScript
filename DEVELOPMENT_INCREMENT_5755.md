# Increment 5755: compare real EPS raster coverage

## Validation evidence

The root `debug.log` was generated after the local checkout pulled `7e0c535`. The focused test `TestRenderEPSRepositoryCorpusGridGoldenRatio` passed and the Go command exited with code 0.

## New reference comparison

Extended the real `eps/icons/outline/grid-goldenratio.eps` test with a raster foreground intersection-over-union metric against the same-name PNG:
- Requires matching image dimensions (already checked).
- Treats dark, non-transparent pixels as foreground, ignoring transparent and white backgrounds.
- Requires foreground IoU of at least 0.70 to tolerate antialiasing and minor rasterization differences while rejecting substantial geometry displacement or missing content.

The existing non-empty output check and SVG painted-path structural comparison remain. This metric is a coarse visual regression signal, not exact pixel equality or color fidelity validation.

## Validation status

The new raster comparison has been committed but has not yet been executed. Run:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Prioritize real checked-in `/eps` `.es`/`.eps` sources and same-name `.png`, `.svg`, and `.pdf` references. Never rewrite the reference artifacts.
