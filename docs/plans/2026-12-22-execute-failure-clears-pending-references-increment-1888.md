# Increment 1888 — Execute failure clears pending references and permits reuse

## Goal
Verify that both returned operator errors and recovered operator panics release references held by pending execution work, and leave the interpreter reusable.

## Scope
- Add table-driven error/panic cases to the existing `vm/vm_test.go` execution tests.
- Queue a reference-bearing composite object behind an operator that fails before the pending object executes.
- Assert the execution stack and full backing capacity are cleared.
- Assert the reentrancy guard is released and a subsequent Execute succeeds.
- No production change unless a regression exposes a defect.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestExecuteFailureClearsPendingExecutionReferencesAndAllowsReuse`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Paired error/panic regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
