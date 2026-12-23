# Increment 2706 — repeat exit through deeper stopped scopes preserves outer loop

## Goal
Extend the repeat-targeting `exit` regression beyond twelve nested `stopped` scopes. Confirm that exiting the repeat discards its nested stopped continuations and repeat-body remainder while leaving the enclosing loop active until its subsequent `exit`.

## Checklist
- [x] Inspect and reuse the semantics of `TestExitTargetsRepeatAcrossTwelveStoppedScopesPreservesOuterLoop`.
- [x] Add table-driven depths 13, 16, and 32 to existing `vm/vm_test.go`; no new test file.
- [x] Assert the repeat's pre-exit side effect survives, while nested stopped sentinels and repeat-body remainder are skipped by the non-local exit.
- [x] Assert execution resumes after repeat exit and the later exit terminates the outer loop.
- [x] Assert exact operand order/depth and execution-stack/backing-slot/context-reference cleanup.
- [x] Update development plan/status/log while preserving prior increment history.
- [ ] Await user feedback for the new test run; no local test execution. Ignore CI.

## Constraints
- Work directly on `main`.
- Keep VM tests in the existing `vm/vm_test.go`.
- No production changes unless tests expose a concrete defect.
- Ignore all CI results.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%).
