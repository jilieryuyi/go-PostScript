# Increment 2707 — for exit through deeper stopped scopes

## Goal
Extend the `for`-targeting `exit` regression beyond twelve nested `stopped` scopes. Verify the current `for` value and pre-exit side effect survive, remaining iterations and nested continuations are discarded, and execution resumes after the `for`.

## Checklist
- [x] Inspect and reuse the semantics of `TestExitCrossesTwelveNestedStoppedScopesToFor`.
- [x] Add table-driven depths 13, 16, and 32 to existing `vm/vm_test.go`; no new test file.
- [x] Assert the current loop value and side effect before `exit` survive; post-exit body work and remaining iterations are skipped.
- [x] Assert nested stopped sentinels do not run because the non-local exit crosses the scopes.
- [x] Assert execution resumes after `for`, with exact operand order/depth and execution-stack/backing-slot/context-reference cleanup.
- [x] Update development plan/status/log while preserving prior increment history.
- [ ] Await user feedback for the new test run; no local test execution. Ignore CI.

## Constraints
- Work directly on `main`.
- Keep VM tests in the existing `vm/vm_test.go`.
- No production changes unless tests expose a concrete defect.
- Ignore all CI results.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%).
