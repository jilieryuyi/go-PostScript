# Increment 2708 — deep for exit preserves repeat and forall

## Goal
Extend the existing twelve-stopped-scope regression for `exit` targeting a nested `for`, ensuring all enclosing `stopped` scopes complete normally and outer `repeat`/`forall` continuations remain live at depths beyond twelve.

## Checklist
- [x] Inspect and reuse `TestExitInsideForAcrossTwelveStoppedScopesPreservesRepeatAndForall` semantics.
- [x] Add table-driven depths 13, 16, and 32 to existing `vm/vm_test.go`; no new test file.
- [x] Verify the `for` exits after its first iteration, then every enclosing stopped scope produces its false result and sentinel.
- [x] Verify both repeat iterations and both forall values continue, with exact operand order/depth.
- [x] Verify execution-stack/backing-slot/context-reference cleanup.
- [x] Update development plan/status/log and mark Increment 2707 verified from user feedback.
- [ ] Await user feedback for the new test run; no local test execution. Ignore CI.

## Constraints
- Work directly on `main`; keep related VM tests in the existing test file.
- No production changes unless tests expose a concrete defect.
- Ignore all CI results.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%).
