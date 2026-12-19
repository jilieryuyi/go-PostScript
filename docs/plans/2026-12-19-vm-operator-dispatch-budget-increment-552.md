# Increment 552 — operator dispatch execution-budget accounting

## Finding
Existing tests cover total execution budgets, exhaustion during control flow, and reuse after exhaustion. The two interpreter dispatch paths for operator objects and executable names do not yet have a paired assertion that each consumes exactly one budget unit.

## Change
- Add `TestInterpreterOperatorDispatchConsumesOneBudgetUnitPerDispatch` to `vm/vm_test.go`.
- Run one direct `OperatorKind` dispatch followed by one executable-name registry fallback.
- Verify exact-budget success and one-below exhaustion, callback count, steps, remaining budget, and execution-state cleanup.
- No production code changes and no new test file.

## Validation
- Remote repository readback and commit checks only.
- Local gofmt, `go test ./vm`, and `go test ./...` were not run through this GitHub connection.
- CI run status checked after commit.

## Checklist
- [x] Cover direct operator-object and executable-name dispatch accounting.
- [x] Cover exact and insufficient budget boundaries.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.