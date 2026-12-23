# Increment 2703 — stop unwinding beyond twelve stopped scopes in forall/repeat/loop nesting

## Goal
Extend the VM control-flow regression boundary beyond the twelve-scope cases. Verify that a `stop` raised by a `forall` procedure, nested inside `repeat` and an inner `loop`, is caught by the innermost `stopped` scope at depths greater than twelve, while the enclosing outer loop continuation remains intact.

## Checklist
- [ ] Inspect the existing stop/exit/stopped regression group in `vm/vm_test.go` and reuse its current fixtures and assertion conventions.
- [ ] Add table-driven depth cases (13, 16, and 32 nested `stopped` scopes) to the existing VM test file; do not create another test file.
- [ ] For each depth, assert the first forall item and pre-stop side effect survive, remaining forall iterations and inner loop/repeat continuations are discarded, and only the innermost stopped scope returns true.
- [ ] Assert all enclosing stopped scopes return false in deterministic order and the outer loop continuation executes exactly once.
- [ ] Assert complete operand order, empty execution stack, cleared execution backing slots, and nil context execution-stack reference.
- [ ] Run the focused VM tests and full `go test ./... -count=1 -v -timeout 300s`; use user-reported test feedback where supplied. Ignore all CI results.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` after implementation/verification, preserving the existing increment history.

## Constraints
- Work directly on `main`.
- Keep VM tests grouped in `vm/vm_test.go`; no additional test file.
- Avoid production changes unless the new regression demonstrates a concrete runtime defect.
- CI is explicitly excluded from validation and completion decisions.

## Status
Planned; no source or test changes in this increment yet.
