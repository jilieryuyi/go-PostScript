# Increment 5920 — locate slow PNG header reads in EPS corpus coverage

## Findings from the latest root debug.log

- `go vet ./...` completed successfully.
- The full `go test ./... -timeout=300s` run failed.
- The focused `TestRenderEPSRepositoryCorpusOutlineIconPNGReferences` run reported `ok` after 509.763 seconds, so the earlier outline PNG rendering timeout was not reproduced as a test failure in this run. The outer shell still reported exit 1; the successful package result is recorded separately from that wrapper status.
- The full render package timed out in `TestEPSRepositoryCorpusPNGReferenceCoverage`. Its active stack was in `image/png.DecodeConfig` reading a PNG header, rather than in EPS rendering or stroke rasterization.
- The same full-suite log retains independent parser fixture-manifest mismatches and VM image/DeviceN assertion failures.

## Change

- Added a per-reference diagnostic immediately before PNG header decoding in `TestEPSRepositoryCorpusPNGReferenceCoverage`.
- The next verbose run can identify the exact PNG reference being opened when the test stalls.
- No rendering behavior, reference acceptance criteria, or timeout thresholds were changed.

## Validation

- The source change is committed on `main`.
- GitHub source editing cannot execute Go tests; no local test pass is claimed.
- Run the focused test with verbose output so the last reported PNG path is visible:

```sh
go test ./render -run '^TestEPSRepositoryCorpusPNGReferenceCoverage$' -count=1 -v -timeout=600s
```

## Next

- Inspect the last PNG path printed before any stall.
- Determine whether the delay is specific to a file, filesystem access, or the size of the corpus walk.
- Fix the measured cause without weakening same-name reference coverage.
- Continue treating parser-manifest and VM failures as separate work items; do not conflate them with this render-package timeout.
