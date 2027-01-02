# Increment 1892 — Nested operand-stack replacement rollback isolation

## Goal
Verify that a nested interpreter's OperandStack identity-integrity failure is rolled back locally and does not affect an outer interpreter with an independent context.

## Scope
- Two interpreters share an operator registry but use separate execution contexts.
- A nested operator installs a replacement OperandStack and returns; nested Execute should reject the identity change.
- The outer callback handles the nested error and allows the outer program to finish.
- Verify both original operand-stack identities, outer result, execution guards, execution stacks, and context execution-stack pointers.
- Reuse `vm/vm_test.go`; no production change unless a defect is exposed.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextOperandStackReplacementRollbackIsIsolated`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
