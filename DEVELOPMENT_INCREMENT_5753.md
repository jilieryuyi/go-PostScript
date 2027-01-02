# Increment 5753: compare real EPS SVG path structure

## Validation evidence

The root `debug.log` was generated after the local checkout pulled `a6f1cca`. It records a successful focused run of `TestRenderEPSRepositoryCorpusGridGoldenRatio`:
- The test passed.
- The `go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s` command exited with code 0.

## Follow-up coverage

Extended the real `eps/icons/outline/grid-goldenratio.eps` integration regression:
- Read and parse the checked-in same-name SVG reference.
- Count SVG `path` elements throughout the XML tree, including nested groups and clip paths.
- Compare the generated SVG path-element count with the reference SVG path-element count.

This is a structural vector-content check, not a geometric/path-data equivalence test. It does not compare SVG path coordinates, PNG pixels, or PDF page content. The PNG dimension/visibility and SVG/PDF backend smoke checks remain in place; no reference artifact is modified.

## Validation status

The extension is committed but has not yet been executed. Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus testing rule

Continue prioritizing checked-in `/eps` `.es`/`.eps` sources and their same-name `.png`, `.svg`, and `.pdf` references for real rendering/conversion regressions. Reference files are comparison inputs only and must never be rewritten by tests.
