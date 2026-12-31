# Increment 5756: compare real EPS PDF page geometry

## Validation evidence

The root `debug.log` shows that the checkout pulled `1b8a53d` and the focused real-EPS integration test passed with exit code 0. This validates the raster foreground IoU threshold added in increment 5755.

## New PDF reference comparison

Extended `TestRenderEPSRepositoryCorpusGridGoldenRatio` to read the same-name PDF reference instead of merely checking that the file exists. Both the reference and rendered PDF must have a PDF signature and a readable first `/MediaBox`. The test compares page width and height with a tolerance of 0.01 PostScript points.

This is a page-geometry check only. It does not establish PDF content-stream, vector-path, font, color, or visual equivalence. The lightweight parser intentionally reads the first visible MediaBox array and is scoped to the checked-in corpus fixture.

## Validation status

The PDF page-size comparison is committed but has not yet been executed. Run:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Continue prioritizing real checked-in `/eps` `.es`/`.eps` sources and same-name `.png`, `.svg`, and `.pdf` references. Reference artifacts remain immutable.
