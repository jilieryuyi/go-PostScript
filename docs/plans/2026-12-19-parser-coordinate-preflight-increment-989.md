# Increment 989 — Repair Parser source-coordinate validation and preflight-state regressions

- [x] Download and inspect the `go-ci-diagnostics` artifact from Go CI #3040.
- [x] Confirm `go test ./...` and Parser coverage collection fail across multiple packages; Parser coverage log records 30 top-level failing tests and a panic in `TestMixedCompositeBOSDepthBoundary`.
- [x] Confirm the Race step reports test failures but contains no `WARNING: DATA RACE` marker; do not classify it as a proven data race.
- [x] Fix the source-coordinate CRLF exception: permit exactly one byte with zero column movement only between adjacent token spans; do not permit generic offset/column `+1` mismatches or apply the exception within one token span.
- [x] Align whole-stream preflight tests with its state contract: malformed atom payload and malformed EOF framing are rejected before the real parser cursor advances.
- [x] Correct the empty homogeneous-array fixture to provide consistent byte offsets for its line/column positions.
- [ ] Inspect and fix remaining Parser failures in BOS graph expansion, type-3/type-6 resolver materialization, and binary character payload fixtures.
- [ ] Remove the `TestMixedCompositeBOSDepthBoundary` panic and ensure it reports assertion failures instead of indexing an empty AST.
- [ ] Run the next CI result and verify the targeted Parser failures are resolved; inspect the diagnostic artifact.
- [ ] Update status/log with actual CI results and continue toward Parser statement coverage.

## Diagnostic findings from Go CI #3040

- Workflow commit: ea29eaa00d24830dcb7e386870258f9d2936dbae; Go CI Run 50504957088.
- Formatting passed. `go test ./...` failed in lexer, object, parser, and vm packages.
- Parser coverage command failed; its coverage profile had only the `mode: set` header.
- Race step failed because the same package tests failed; the captured race log contained no `WARNING: DATA RACE` marker.
- All three configured fuzz steps and `go vet` passed.
- Diagnostic artifact: `go-ci-diagnostics` (artifact ID 17315709175).

## Implementation

- `parser/parser.go`: `validateOffsetCoordinateDelta` now receives an explicit `allowCRLFBoundary` flag. Same-token span validation disallows the exception; adjacent token boundary validation allows only `(offsetDelta=1, columnDelta=0)`.
- `parser/parser_test.go`: update cursor expectations for whole-stream preflight failures to remain at zero, and correct the empty homogeneous-array source span offsets.
- Code commit: 1926759f930bd7e0a7883475c097c946ca3dc5a8.
- Test commit: 0c80d68e9964045c7ec9cc381f700441654f3ab5.

## Validation

- The prior CI #3040 artifact provides the baseline evidence above.
- The new CI run triggered by the Parser changes is pending; no test pass is claimed.