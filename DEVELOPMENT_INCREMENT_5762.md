# Increment 5762: ensure the third SVG fixture runs in the existing focused command

## Latest test log

The root `debug.log` shows `git pull` was already up to date and the command executed only:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpus(AdCircleSVGGeometry|GridGoldenRatio)$' -count=1 -v -timeout=120s
```

Both named tests passed, but that command did not include the separate `AdjustmentsHorizontalSVGGeometry` test added in increment 5761. Its result therefore remained unknown.

## Test organization change

To prevent the existing focused command from silently skipping the third fixture, moved the adjustments-horizontal fixture under `TestRenderEPSRepositoryCorpusAdCircleSVGGeometry` as a named subtest. Both fixtures now share `testRenderEPSRepositoryCorpusSVGGeometry`, which checks the same-name reference viewBox and generated SVG viewBox against the EPS page bounds.

The top-level test name remains matched by the already-used focused regular expression. This is a test-discovery correction, not a claim that the previously omitted fixture passed.

## Validation status

The refactor is committed but has not been run. Use the same focused command already present in the debug log:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpus(AdCircleSVGGeometry|GridGoldenRatio)$' -count=1 -v -timeout=120s
```

The output should now include both `AdCircleSVGGeometry/ad-circle` and `AdCircleSVGGeometry/adjustments-horizontal`.
