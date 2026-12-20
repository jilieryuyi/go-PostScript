# Increment 1248 — Execution-context stack identity rollback

Date: 2026-12-20
Branch: `main`

## Evidence
- `Interpreter.Execute` snapshots operand, dictionary, and execution stack identities before dispatching registered operators.
- `executeOperator` detects callback replacement of these stack pointers and returns an interpreter-configuration integrity error; deferred cleanup is responsible for restoring the original pointers and clearing pending execution objects.
- Existing VM tests already cover full-context replacement, dictionary-scope rollback, and panic recovery, but a compact direct regression should assert pointer restoration for each exposed stack field and successful interpreter reuse.
- Keep tests consolidated in `vm/vm_test.go`; do not add a new test file.

## Tasks
- [x] Archive the incremental plan before source/test changes.
- [ ] Add a table-driven regression for OperandStack, DictionaryStack, and ExecutionStack pointer replacement by an operator callback.
- [ ] Assert Execute rejects each replacement, restores all original stack pointers, clears pending execution work, and allows a subsequent valid Execute.
- [ ] Keep the regression in existing `vm/vm_test.go`.
- [ ] Run gofmt, focused VM tests, full Go tests, race, and vet where execution is available.
- [ ] Inspect Actions runs and job-level results; distinguish queued/cancelled from executed tests.
- [ ] Incrementally update development plan, status, and this archive.

## Validation
- No local test execution result is assumed at planning time.
