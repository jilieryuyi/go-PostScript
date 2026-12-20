# Increment 1275 — VM control-scope and execution-budget semantics

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 race/full-suite diagnostics report independent VM failures in stopped/stop unwinding, loop/repeat execution-budget side effects, execution-stack marker removal, and dictionary-scope restoration.
- The current implementation stores a scope marker below the reversed procedure body. `stop` removes the nearest stopped marker and all pending execution work above it, but it does not restore the operand stack. The existing `TestStoppedCatchesStopAndReturnsFalseOnNormalCompletion` additionally expects the operand stack to be empty after a procedure that has already executed an integer literal; that expectation must be checked against PostScript `stopped`/unwinding semantics before changing runtime behavior.
- Budget failures show a mismatch between expected and actual Tick accounting. `executeOperator` guarantees at least one step per operator; marker completion and ordinary object dispatch also tick. Establish the intended unit-of-work contract before adjusting the runtime or its tests.
- CI #3421 has no `WARNING: DATA RACE` lines in the captured log; the Race job failed because tests failed, not because a data race was demonstrated.
- Lexer/Parser/Object failures are tracked separately in Increment 1273/1274; VM work must not be mixed into those fixes.

## Tasks
- [x] Archive this plan before VM source/test changes.
- [x] Compared `stopped` and `stop` behavior with the PostScript Language Reference: `stop` unwinds execution stack only; operand and dictionary stacks are preserved. Corrected the contradictory operand-stack assertion in Increment 1285.
- [ ] Trace exact Tick accounting for loop/repeat/stopped and define a consistent budget contract.
- [x] Audited marker removal and nested-scope cleanup against existing tests; regressions remain grouped in `vm/vm_test.go`.
- [ ] Investigate dictionary-scope restoration and transaction rollback failures independently of control markers.
- [ ] Implement only evidence-backed corrections; do not weaken integrity checks or rewrite tests merely to pass.
- [ ] Run focused VM tests, full tests, Race, coverage, Fuzz, and Vet; record actual results.

## Dependency
- CI #3422 (run `50571221778`, source commit `df2e175`) remains queued. Do not change VM source until it completes so the BOS/Parser corrective validation is not cancelled or obscured.

## Validation
- Evidence from CI #3421 diagnostic artifact `go-ci-diagnostics-3421.zip`.
- VM tests failed; no actual data-race warning was present in the Race log.
- No local Go test execution claimed.
