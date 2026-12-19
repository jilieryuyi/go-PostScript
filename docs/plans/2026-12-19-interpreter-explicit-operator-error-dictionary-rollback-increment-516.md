# Increment 516 — Explicit operator error with dictionary rollback

## Goal
Verify that an operator's explicit returned error still causes caller-owned dictionary-stack entries to be restored when the operator has already popped a dictionary scope.

## Checklist
- [x] Inspect `OperatorRegistry.Execute` error propagation and `Interpreter.Execute` deferred rollback.
- [x] Add a focused regression test to the existing `vm/vm_test.go`.
- [x] Assert `errors.Is` preserves the operator error through VM wrapping.
- [x] Assert original stack pointers, dictionary snapshot, permanent dictionary metadata, execution-stack cleanup, and interpreter reuse.
- [x] Keep the test in the existing VM test file; no new test file.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome after the source commit.

## Implementation
- Added `TestExecuteOperatorErrorRollsBackDictionaryMutation` to `vm/vm_test.go`.
- The registered operator pops the current user dictionary and returns a sentinel error. The regression checks that the returned VM error wraps the sentinel and the deferred cleanup restores the dictionary snapshot.
- No production change was needed: the existing error-path rollback already handles this case.

## Validation
- Source commit: `3444dfae80cbc3f7e796de77d24710854b34a058`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: pending.
