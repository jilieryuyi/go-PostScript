# Increment 2704 — exit unwinding beyond twelve stopped scopes in forall/repeat nesting

## Goal
Extend `exit` regression coverage beyond twelve nested `stopped` scopes. Exercise `exit` from a `forall` body nested inside `repeat`, verifying that it terminates the nearest forall while all enclosing stopped scopes complete normally and the outer repeat continues.

## Checklist
- [ ] Inspect the existing `TestExitInsideForallAcrossTwelveStoppedScopesPreservesOuterRepeat` fixture and retain its PostScript procedure/forall operand ordering.
- [ ] Add table-driven depth cases (13, 16, and 32 stopped scopes) to the existing `vm/vm_test.go`; do not add a test file.
- [ ] For each depth, verify forall processes only its first item, preserves the side effect before `exit`, and discards the remainder of that forall iteration.
- [ ] Verify every enclosing `stopped` returns false in the expected order, including its sentinel, and the outer repeat continuation executes exactly once per iteration.
- [ ] Assert complete operand order/depth, empty execution stack, cleared execution backing slots, and nil context execution-stack reference.
- [ ] Await user feedback for the focused/full Go test run; do not rerun a test command the user has already confirmed. Ignore CI results.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` while preserving increment history.

## Constraints
- Work directly on `main`.
- Keep VM regression tests in the existing `vm/vm_test.go`.
- Avoid production changes unless a regression demonstrates a concrete runtime defect.
- CI is explicitly excluded from validation and completion decisions.

## Status
Planned.
