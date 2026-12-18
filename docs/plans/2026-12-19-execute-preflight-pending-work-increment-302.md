# Increment 302 — Preserve pending execution work on Execute preflight rejection

## Goal
Pin the Execute preflight contract when the interpreter execution stack is already non-empty: reject the call without clearing caller-owned pending work or attaching/replacing the context execution stack, then allow reuse after the caller explicitly clears the pending work.

## Audit
- `Interpreter.Execute` validates that its execution stack is empty before installing deferred cleanup.
- This ordering intentionally distinguishes preflight rejection from an execution attempt: pending caller work must not be silently discarded.
- Existing tests cover execution-stack capacity, cleanup after scheduling/runtime failures, and context pointer restoration, but no focused regression was found for a pre-populated execution stack rejected before execution starts.

## Scope
- Add one focused regression to existing `vm/vm_test.go`.
- Seed the interpreter execution stack with a sentinel object before calling Execute.
- Assert Execute rejects the call, the exact pending object and stack contents remain unchanged, and the context's prior execution-stack pointer is preserved.
- Explicitly clear the sentinel as the caller, then execute a normal program and verify interpreter reuse.
- No production change unless the regression exposes a defect; no new test file.

## Checklist
- [x] Audit Execute preflight ordering and existing execution-stack cleanup coverage.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestExecutePreflightPreservesPendingExecutionWork` to existing `vm/vm_test.go`.
- [ ] Run gofmt and focused VM test if execution is available; otherwise report as unverified.
- [ ] Run `go test ./...` if execution is available; do not claim success without actual output.
- [x] Inspect GitHub Actions; no push run was returned for the test commit at inspection time. CI absence/failure does not block continued development.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The regression must verify object identity/value preservation, stack depth, unchanged context execution-stack pointer, and successful subsequent execution after explicit caller cleanup. Do not conflate a preflight rejection with a started execution, whose deferred cleanup is intentionally different.
