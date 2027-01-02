# Increment 1090 — BOS node-budget rollback on Resolver panic

## Goal
Verify that a caller-provided system-name Resolver panic cannot leak partially consumed BOS node budget or traversal-path marks when a root expansion fails.

## Findings
- Root expansion is transactional for the node counter; recursive path marks are restored with deferred cleanup.
- Resolver panics are normalized to `*ResolverPanicError` by `resolveSystemName`.
- Existing rollback tests cover malformed child payloads and node-budget exhaustion, but not a Resolver panic after an earlier sibling has already materialized.
- A focused direct materialization test can assert the complete failure contract and then reuse the restored state for a valid root.

## Incremental checklist
- [x] Inspect Resolver panic normalization and BOS root-transaction behavior.
- [x] Confirm missing case: Resolver panic after partial sibling expansion.
- [x] Archive this incremental plan before source/test changes.
- [x] Add a grouped regression test adjacent to existing BOS budget rollback tests in `parser/parser_test.go`.
- [x] Assert `*ResolverPanicError`, original panic value, exact node-budget rollback, and caller-owned path mark preservation.
- [x] Retry an independent valid root with the restored budget/path and assert successful materialization.
- [ ] Keep the change test-only; do not add another test file.
- [ ] Inspect Actions jobs/logs for the latest Go CI and Runner Diagnostic; distinguish queued infrastructure from code failures.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available; record only observed results.

## Validation state
- Go CI #3195 (run `50527765490`) is pending and currently has no jobs.
- Runner Diagnostic #2809 (run `50527765461`) is queued; validation job `155907155862` has no runner assignment or logs.
- Test commit: `e2d4e968380b8cf28637e25b2ccca1b3cdff0407`.
- Test commit: `e2d4e968380b8cf28637e25b2ccca1b3cdff0407`.
- No test execution result is available yet; this increment must not claim test success.
