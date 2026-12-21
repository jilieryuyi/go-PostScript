# Increment 1891 — Nested independent-context dictionary rollback isolation

## Goal
Prove that dictionary-scope rollback after a nested Execute failure is confined to the nested interpreter's independent ExecutionContext.

## Scope
- Use two interpreters sharing one operator registry but owning separate execution contexts.
- In the nested interpreter, push a temporary dictionary scope and return a deliberate operator error.
- Handle the nested error in the outer callback and allow the outer program to continue.
- Compare both dictionary-stack entry slices with pre-execution snapshots and verify execution guards/stacks/context attachments and operand effects.
- Reuse `vm/vm_test.go`; no production change unless a defect is exposed.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextDictionaryScopeRollbackIsIsolated`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
