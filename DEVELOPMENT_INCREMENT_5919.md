# Increment 5919 — identify the EPS corpus sample that stalls raster rendering

## Findings from the latest root debug.log

- The log records `go vet ./...` exiting successfully.
- The subsequent `go test ./... -timeout=300s` did not pass.
- The outline-icon EPS-to-PNG reference comparison exceeded the five-minute test timeout. Its active goroutine was in `graphics.State.Stroke` while rendering through `RenderPNG`.
- The timeout stack did not identify the current EPS filename, so it was not sufficient evidence to safely change stroke rasterization.
- The same full-suite run also reported independent parser fixture-manifest mismatches and VM image/DeviceN assertion failures. These remain separate issues and are not represented as fixed by this increment.

## Change

- Added a per-subtest log line to `TestRenderEPSRepositoryCorpusOutlineIconPNGReferences` immediately before each real EPS render.
- The next timeout/failure output will identify the exact corpus-relative EPS file being rendered, allowing a targeted reproduction before changing graphics production code.
- No rendering semantics or test acceptance thresholds were changed.

## Validation

- The source edit is committed on `main`.
- GitHub source editing cannot execute Go tests; no local test pass is claimed.
- Run the focused test below and inspect the root `debug*.log` output for the last reported source path:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconPNGReferences$' -count=1 -timeout=600s
```

## Next

- Reproduce the identified EPS file in isolation.
- Determine whether the long runtime comes from pathological path complexity, oversized raster bounds, or stroke/clip work amplification.
- Fix the concrete cause and add a bounded regression; do not alter stroke geometry based only on the timeout stack.
