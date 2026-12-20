# Increment 1345 — Parser CI stabilization and regression gate

Date: 2026-12-20
Branch: main
Base commit: f7dcdfcd544b38aac60e97cdaba62a77be89dd87

## Findings
- The latest source commit for the custom-depth source API is covered by Go CI run #3511 (run ID 50586257856, head SHA 99b76c0c28984ad7785d55076cdc74884296b3eb).
- At inspection time, run #3511 was pending and its single `test` job was queued; there were no runner logs or test results to evaluate.
- Runs #3504–#3510 were cancelled as newer commits superseded them under the workflow's cancel-in-progress concurrency policy. These are not test failures and must not be reported as passing.
- The latest main HEAD is a documentation-only commit after the #3511 tested source commit; the Go workflow is path-filtered to Go/module/workflow files.

## Checklist
- [x] Confirm main HEAD and the current CI run associated with the newest Parser API test source.
- [x] Distinguish cancelled superseded runs from actual failing test runs.
- [x] Confirm same-module tests remain grouped in `parser/parser_test.go`; no test file added.
- [ ] Wait for run #3511 to start and inspect all job steps and diagnostics.
- [ ] If CI reports a source or assertion regression, reproduce and fix it before adding further API surface.
- [ ] Require successful `go test ./...`, 100% Lexer/Parser statement coverage, race detector, fuzz jobs, and `go vet ./...` before marking validation complete.

## Next step
Hold further Parser API expansion until run #3511 produces actionable output. If the run remains queued, investigate runner allocation without churning commits or cancelling the only current validation run.
