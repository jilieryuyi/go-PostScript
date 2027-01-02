# Increment 1092 — Shared BOS root budget accumulation and rollback contract

## Goal
Verify that repeated/shared BOS array expansions consume one aggregate node budget across roots, while a failed later root rolls back only its own partial consumption. Reconcile the existing cycle-closure boundary assertion with the established root-transaction rollback contract.

## Findings
- Parser preflight and materialization both share one node counter across declared top-level roots.
- Shared/cyclic BOS tests already verify independent expansion, depth-first Resolver order, and aggregate preflight exhaustion.
- `binaryObjectNodeWithResolverBudgetDepth` snapshots the entry budget and restores it on any root error.
- Existing `TestBinaryObjectCycleClosureConsumesExactMaterializationBudgetBoundary` currently expects the budget to remain at the maximum after a failed root, conflicting with the transaction rollback implementation and other rollback regression tests. For an initial value of max-1, the expected post-error value is max-1.
- A missing focused case is two separate root expansions of the same shared array: the first succeeds and consumes two nodes; the second exhausts the remaining one-node slot and must roll back to the post-first-root count.

## Incremental checklist
- [x] Inspect shared/cyclic reference coverage and budget transaction implementation.
- [x] Identify inconsistent cycle-closure rollback expectation.
- [x] Archive this plan before test changes.
- [x] Correct the cycle-closure failure assertion to expect the exact entry budget (max-1).
- [x] Add a grouped regression in `parser/parser_test.go` proving repeated shared-root expansion uses cumulative budget and later-root failure restores only that root's partial consumption.
- [x] Assert path marks are clean and the successful first root's budget consumption remains accounted for.
- [ ] Keep the increment test-only; no new test file or production changes unless evidence requires them.
- [ ] Inspect current Go CI and Runner Diagnostic runs for the new test commit.
- [ ] Run focused Parser tests and `go test ./...` only when a runner actually executes; do not claim unobserved passes.

## Validation state
- Previous Go CI #3196 (run `50527946674`) had no jobs at the last query.
- Runner Diagnostic #2810 (run `50527946625`) had validation job `155907734569` queued without logs.
- Test commit: `e6aa7f88cf45bb3699175dcb542ebb09c3b97e8b`.
- The test diff confirms both the new shared-root transaction case and the corrected cycle-closure expectation.
- Go CI #3197 (run `50528113251`) is pending and currently has no jobs.
- Runner Diagnostic #2811 (run `50528113225`) has validation job `155908241921` queued without logs.
- No local test execution evidence is available; no passing test result is claimed.
