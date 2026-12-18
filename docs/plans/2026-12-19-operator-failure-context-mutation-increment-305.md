# Increment 305 — Operator failure after context mutation

## Goal
Lock down Execute cleanup when a custom operator both mutates caller-owned stack state, replaces context stack pointers, and then returns an error.

## Audit
- Existing tests separately cover successful custom-operator stack-pointer replacement (rejected and restored), dictionary rollback after Execute errors, and preservation of completed operand effects.
- Missing combined regression: a failing custom operator mutates the original operand/dictionary stacks, replaces all three context stack pointers, and returns a sentinel error.
- Execute's defer restores the original stack identities and rolls back dictionary-stack entries on failure. Operand effects are intentionally not transactional; preserve completed mutations on the original operand stack.

## Scope
- Add one focused test to existing `vm/vm_test.go`; do not create a new test file.
- Capture original operand, dictionary, and execution stack pointers plus permanent dictionary metadata.
- In a custom operator, push a completed operand and temporary dictionary onto the original stacks, replace all context stack pointers, then return a sentinel error.
- Verify Execute wraps and preserves the sentinel error, restores original stack pointers and execution-stack attachment, rolls back dictionary entries to their entry snapshot, preserves the completed operand effect, and leaves permanent dictionary metadata unchanged.
- Verify the interpreter can be reused successfully after the failing call.
- No production change unless the regression exposes a defect.

## Checklist
- [x] Audit existing stack replacement and error rollback tests to avoid duplication.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestExecuteOperatorFailureRestoresContextAfterStackMutation` to existing `vm/vm_test.go`.
- [ ] Run gofmt and focused VM test if execution is available; otherwise mark unverified.
- [ ] Run `go test ./...` if execution is available; do not claim success without actual output.
- [x] Inspect GitHub Actions: Go CI run 50357533326 and Runner Diagnostic run 50357533278 both failed; jobs returned `steps: null`, log downloads returned HTTP 404 BlobNotFound, and no test output is available. CI failure is non-blocking.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test must distinguish stack identity restoration from transactional data rollback: context pointers and dictionary-stack entries are restored, while already completed operand-stack effects remain visible on the original stack.


## CI follow-up
- Go CI run 50357533326 and Runner Diagnostic run 50357533278 both concluded `failure`.
- Jobs 155350710639 and 155350710090 both returned `steps: null`; downloading either log returned HTTP 404 BlobNotFound.
- No test output is available and the failure cause remains unknown. CI failure does not block continued development.
- Local gofmt, focused VM test, and `go test ./...` remain unexecuted/unverified.
