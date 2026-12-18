# Increment 298 — Execute preflight and context pointer integrity

## Goal
Make Execute reject malformed contexts before touching execution state and prevent operators from permanently replacing the context's core stack pointers during a run.

## Audit
- Execute currently checks only the Interpreter, registry, execution stack, program pointer, and that the execution stack is empty.
- A malformed context with nil OperandStack or DictionaryStack can reach name lookup/operator dispatch and fail late or panic in downstream code.
- Execute restores Context.ExecutionStack, but it does not preserve the OperandStack/DictionaryStack pointer identities if a registered operator replaces them.
- On execution failure, dictionary entries are restored on the dictionary-stack object captured at entry, but Context.DictionaryStack itself could still point to a replacement object.

## Scope
- Preflight OperandStack, DictionaryStack entries, and permanent dictionary metadata before execution starts.
- Capture the three core stack pointers (operand, dictionary, execution) and restore their identities on every exit.
- If an operator replaces a core stack pointer, fail the execution with a clear integrity error; if it is the final operator, deferred integrity checking must still surface the error.
- Preserve current operand contents semantics and existing dictionary-entry rollback-on-error behavior; do not reset execution budget/steps between Execute calls.
- Add regression tests to existing `vm/vm_test.go` for malformed context rejection and custom operator pointer replacement.
- No new test file.

## Checklist
- [x] Audit Execute preflight and deferred cleanup.
- [x] Archive incremental plan before implementation.
- [ ] Add Execute context preflight and core stack pointer integrity restoration.
- [ ] Add focused regression tests to existing `vm/vm_test.go`.
- [ ] Inspect source/test diffs and workflow outcomes.
- [ ] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. CI failures do not block further development.
