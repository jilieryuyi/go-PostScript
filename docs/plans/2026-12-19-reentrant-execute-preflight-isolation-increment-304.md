# Increment 304 — Reentrant Execute preflight isolation

## Goal
Protect an active interpreter execution from a custom operator attempting to call Execute recursively on the same Interpreter. The nested call must be rejected before it can attach, clear, or otherwise disturb the outer execution stack.

## Audit
- Execute explicitly rejects when `context.ExecutionStack == interpreter.ExecutionStack`, before installing cleanup defers.
- Existing preflight tests cover stale pending work and operator replacement of context stack pointers, but no regression exercises a nested Execute attempt from inside a registered operator while the outer program still has pending objects.
- This is a preflight isolation contract, not a request to support recursive interpreter execution.

## Scope
- Add `TestInterpreterRejectsReentrantExecuteWithoutDisturbingOuterWork` to existing `vm/vm_test.go`.
- Register a custom operator that attempts nested Execute on the same interpreter and catches the expected preflight error.
- While the nested call is rejected, assert the context still points to the outer execution stack and the outer program's pending object remains intact.
- Let the outer operator return successfully; verify the outer program continues in source order and both operand results are preserved.
- No production change unless the regression exposes a defect; no new test file.

## Checklist
- [x] Audit Execute reentrancy guard and existing preflight tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestInterpreterRejectsReentrantExecuteWithoutDisturbingOuterWork` to existing `vm/vm_test.go`; it verifies the nested preflight rejection, unchanged outer stack pointer/pending object, source-order completion, and cumulative step count.
- [ ] Run gofmt and focused VM test if execution is available; otherwise report as unverified.
- [ ] Run `go test ./...` if execution is available; do not claim success without actual output.
- [x] Inspect GitHub Actions: Go CI run 50357167451 and Runner Diagnostic run 50357167534 failed; both jobs returned `steps: null`, with no test output. CI failure does not block continued development.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test must prove nested Execute returns the exact active-stack rejection, leaves the outer context pointer and pending execution object untouched, and allows the outer Execute to finish with its original source-order operand effects.


## CI follow-up
- Go CI run 50357167451 and Runner Diagnostic run 50357167534 both concluded `failure`.
- Both job responses contained `steps: null`; no usable test output was returned. The failure root cause is unknown.
- Local gofmt, focused VM test, and `go test ./...` remain unexecuted/unverified.
