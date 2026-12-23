# Increment 2705 — loop exit through deeper stopped scopes in repeat/forall

## Goal
Extend the `exit` regression matrix beyond twelve nested `stopped` scopes for the loop target. Exercise `exit` inside a loop body nested beneath stopped scopes, with repeat and forall continuations outside those scopes; verify only the nearest loop is exited and the enclosing repeat/forall continue.

## Checklist
- [x] Reuse the existing `TestExitInsideLoopAcrossTwelveStoppedScopesPreservesRepeatAndForall` fixture semantics.
- [x] Add table-driven depths 13, 16, and 32 to existing `vm/vm_test.go`; no new test file.
- [x] Verify loop body side effect before `exit` survives and work after `exit` in that loop iteration is discarded.
- [x] Verify all enclosing stopped scopes complete normally, return false, and run their sentinels in deterministic order.
- [x] Verify outer repeat runs both iterations and forall processes both values.
- [x] Assert exact operand sequence/depth and execution-stack/backing-slot/context-reference cleanup.
- [ ] Await user feedback for the new test run; do not repeat tests already confirmed by the user. Ignore CI.
- [x] Update development plan/status/log while preserving prior increment history.

## Constraints
- Work directly on `main`.
- Keep VM tests in the existing `vm/vm_test.go`.
- No production changes unless tests expose a concrete defect.
- Ignore all CI results.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%).
