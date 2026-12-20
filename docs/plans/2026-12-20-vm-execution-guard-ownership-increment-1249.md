# Increment 1249 — Execution guard ownership validation

Date: 2026-12-20
Branch: `main`

## Evidence
- `NewInterpreter` captures `context.executionGuard` as `Interpreter.executionGuard`.
- `Execute` currently admits execution using the interpreter's captured guard and validates `context.executionGuard` only after operator callbacks.
- If the context guard is replaced between interpreter construction and Execute, the interpreter can enter using a stale guard without rejecting the inconsistent context. This undermines the context-owned mutual-exclusion invariant, especially when another interpreter is constructed from the changed context.
- Existing tests cover guard mutation during callbacks and cross-interpreter re-entry; this increment adds the missing pre-dispatch admission check.

## Tasks
- [x] Archive the plan before source/test changes.
- [ ] After guard admission, reject a context whose executionGuard is not the captured interpreter guard, before stack validation or program dispatch.
- [ ] Add a focused regression proving no operator runs, no operand is pushed, the stale guard is released, and restoring the original guard permits reuse.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [ ] Inspect Actions and commit status, recording queued/cancelled/no-run distinctly from executed test results.
- [ ] Incrementally update development plan, status, and this archive.

## Validation
- No local test execution result is assumed at planning time.
