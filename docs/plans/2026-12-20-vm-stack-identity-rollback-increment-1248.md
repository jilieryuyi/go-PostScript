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
- [x] Add a table-driven regression for OperandStack, DictionaryStack, and ExecutionStack pointer replacement by an operator callback.
- [x] Assert Execute rejects each replacement, restores all original stack pointers, clears pending execution work, releases the guard, and allows a subsequent valid Execute.
- [x] Keep the regression in existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, full Go tests, race, and vet where execution is available.
- [x] Inspect Actions and commit status: no workflow run or combined status checks are visible for the test commit.
- [x] Incrementally update development plan, status, and this archive.

## Validation
- Test commit: `8fab845f0091ae149e241ce7ffe5180775e99e50` (`test(vm): verify context stack identity rollback`).
- No workflow run or combined status checks are visible for this commit.
- Local gofmt, focused VM tests, full tests, race, fuzz, and vet remain unverified; no pass is claimed.
