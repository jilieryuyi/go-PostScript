# Increment 5754: correct SVG corpus path comparison

## Previous run result

The root `debug.log` was generated after the local checkout pulled `f510e4a`. The focused real-EPS integration test ran and failed:
```
rendered SVG path count = 8; same-name reference SVG path count = 5
```
The command exited with code 1. This is a confirmed test failure, not a missing test result.

## Diagnosis and correction

The comparison counted every SVG `path`, including paths used only to define clipping geometry. The generated renderer output and the pstoedit reference represent clipping structures differently, so total XML path-element counts are not a valid comparison of painted vector content.

Updated the helper to count only `path` elements outside `clipPath` definitions. The regression now compares painted-path element counts and excludes clip geometry from the metric. This is still a coarse structural check; it does not establish path-coordinate or visual equivalence.

## Validation status

The correction is committed but has not yet been run. Execute:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Continue using real checked-in `/eps` sources and same-name `.png`, `.svg`, and `.pdf` references for rendering/conversion tests. Treat reference files as immutable comparison inputs.
