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
- [x] Add Execute preflight for operand/dictionary stacks, dictionary entries, and permanent dictionary metadata; preserve core stack pointer identities on exit.
- [x] Add focused regressions to existing `vm/vm_test.go` for malformed-context rejection, custom-operator pointer replacement, pointer restoration, execution-stack cleanup, and interpreter reuse.
- [x] Inspect source/test diffs and workflow outcomes.
- [x] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. CI failures do not block further development.


## Implementation record
- Production commit: `a117b2985583584ff9038179dc7f5b71e5aa774c`.
- Test commits: `b0e5ca91770e4a309666eb7b844034d6c8eb01af` (test body), `96a9ab36c55e30ee97e2ef9a35686c2974260cf1` (diagnostic assertion cleanup).
- `Execute` now preflights OperandStack, DictionaryStack, dictionary entries, and permanent dictionary metadata before attaching the execution stack.
- Core OperandStack/DictionaryStack/ExecutionStack pointer identities are restored on every exit. If an operator replaces a core stack pointer, execution returns an integrity error; the check runs before subsequent work and in deferred cleanup for a final operator.
- Existing failure rollback of dictionary-stack entries is retained. Execution budget/step counters and operand contents are not reset.
- Added `TestExecutePreflightAndCoreStackPointerIntegrity` to existing `vm/vm_test.go`; no new test file.

## Validation record
- Source diffs inspected.
- gofmt and Go tests have not been executed; no passing result is claimed.
- Go CI and Runner Diagnostic workflows for both test commits completed with failure. Job summaries were empty; the root cause remains undetermined.
