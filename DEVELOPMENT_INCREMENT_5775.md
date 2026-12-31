# Increment 5775: discover and compare the complete filled-icon EPS/PNG corpus

## Changes

Replaced the manually maintained 30-item PNG fixture list with deterministic directory discovery in `eps/icons/filled`. The test enumerates EPS files, locates same-stem PNG references, and runs the existing decoded-image dimension and foreground-IoU comparison for every available pair. Missing references are logged as unavailable comparisons rather than treated as successful conversions. The test fails if no matching pair is present and reports the number of comparisons actually run.

The corpus currently contains 250 EPS files with matching PNG/SVG/PDF references (confirmed from the repository directory listing before this change). The new test therefore targets all 250 EPS/PNG pairs, not only the previous 30-item sample. SVG and PDF coverage are not changed by this increment.

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences$' -count=1 -v -timeout=120s
```

Each pair must have identical decoded dimensions and foreground IoU ≥ 0.70. Review every failing subtest; do not lower the threshold or skip a failure without documenting the rendering/reference discrepancy.
