# Increment 5806: verify the previously failing real-EPS PNG sample

## Evidence reviewed

The repository-root `debug.log` records the following command:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences$/^time-duration-60$' -count=1 -v -timeout=120s
```

The `time-duration-60` subtest passed in 0.04s. The `render` package passed in 2.721s and exited 0. The test enumerated 1,379 same-name EPS/PNG pairs in `eps/icons/filled`, but the subtest filter selected only `time-duration-60`; the other pairs were not rendered by this invocation.

## Status

- [x] Verify the previously failing `time-duration-60.eps` PNG conversion.
- [x] Record the exact scope of the filtered test; do not overstate corpus coverage.
- [ ] Run the complete filled-icon PNG comparison and SVG geometry comparison.
- [ ] Diagnose and fix any remaining real-corpus rendering failures.

## Next focused command

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=300s
```
