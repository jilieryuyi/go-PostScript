# Increment 5804: isolate the previously failing real-EPS PNG sample

## Context

Increment 5803's SVG page-transform/viewport regressions are now verified by the latest root `debug.log` (focused Render test passes in 2.632s). The earlier filled-icon corpus run identified `time-duration-60.eps` as the only PNG conversion failure; Increment 5778 added the missing PostScript `rlineto` operator used by that sample's Cairo prolog.

## Next validation

Run only the previously failing same-stem EPS/PNG corpus subtest to determine whether the operator implementation resolves the actual conversion error:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences$/^time-duration-60$' -count=1 -v -timeout=120s
```

A passing result closes this specific regression only; it does not establish full 1,379-sample PNG corpus success or SVG visual equivalence. If it still fails, use the failure-stage diagnostic to fix the underlying renderer behavior before rerunning the complete corpus.

## Status

- [x] Increment 5803 SVG transform/viewport focused tests verified from local `debug.log`.
- [ ] Recheck the `time-duration-60` real-EPS PNG corpus subtest.
- [ ] After the focused sample passes, rerun the complete filled-icon PNG and SVG geometry corpus tests.
