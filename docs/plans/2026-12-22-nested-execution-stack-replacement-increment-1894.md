# Increment 1894 — Nested execution-stack replacement rollback isolation

## Goal
Verify that nested Execute rejects replacement of its context ExecutionStack and restores the original attachment without affecting an outer interpreter with an independent context.

## Scope
- Two interpreters share one operator registry and use separate execution contexts.
- The nested operator installs a replacement ExecutionStack containing a sentinel object.
- Nested Execute must reject the replacement and restore the original context stack pointer.
- The outer callback handles the nested error and continues its own program.
- Reuse `vm/vm_test.go`; no production change unless a defect is exposed.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextExecutionStackReplacementRollbackIsIsolated`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
