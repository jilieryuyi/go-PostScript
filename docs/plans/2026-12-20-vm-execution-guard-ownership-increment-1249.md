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
- [x] After guard admission, reject a context whose executionGuard is not the captured interpreter guard, before stack validation or program dispatch.
- [x] Add a focused regression proving no operator runs, no operand is pushed, the stale guard is released, and restoring the original guard permits reuse.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [x] Inspect Actions and commit status: no workflow run and no combined status checks are visible for final test commit `b5667a4a9a8a2dff3b29a7078189351c4f1529c3`.
- [x] Incrementally update development plan, status, and this archive.

## Validation
- Source commit: `05022c8ca8f5cee048c35fddfe5ae334244926b4` (`fix(vm): validate context guard ownership before execution`).
- Regression test commit: `b5667a4a9a8a2dff3b29a7078189351c4f1529c3` (`test(vm): cover execution guard ownership admission`).
- No workflow run or combined status checks are visible for the final test commit.
- Local gofmt, focused VM tests, full tests, race, fuzz, and vet remain unverified; no pass is claimed.
