# Increment 5758: compare SVG viewport geometry with EPS bounds

## Validation evidence

The root `debug.log` shows the checkout pulled `2c35e89`; the focused `TestRenderEPSRepositoryCorpusGridGoldenRatio` passed with exit code 0. This validates the corrected PDF MediaBox comparison against the source EPS page bounds.

## New SVG geometry comparison

Extended the same real EPS corpus test to parse the root SVG `viewBox` width and height for both the generated SVG and the same-name reference SVG. Both are checked against the source EPS page-bound width and height with a 0.01 point tolerance. The comparison deliberately ignores viewBox origin because SVG coordinate origins can differ while representing the same page extent.

The test continues to compare painted-path element counts while excluding clipPath definitions. These structural checks do not establish path-coordinate or visual equivalence.

## Validation status

The SVG viewBox comparison is committed but has not yet been executed. Run:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Use checked-in `/eps` source documents and same-name reference outputs as real regression fixtures. Verify that each reference's page geometry is actually comparable before using it as an oracle; never modify reference artifacts.
