# Increment 1890 — Nested independent-context budget exhaustion isolation

## Goal
Verify that an execution-budget failure in a nested interpreter using an independent context is isolated from the outer interpreter when the operator callback handles the nested error.

## Scope
- Reuse the same operator registry across two interpreters with distinct contexts.
- Give the nested context a one-step budget and schedule two objects so the nested Execute exhausts its budget.
- Have the outer callback handle the nested error and return success; verify outer execution proceeds.
- Check independent step accounting, bounded nested partial effects, cleared pending work, released guards, and restored context stack pointers.
- Reuse `vm/vm_test.go`; no production change unless a regression exposes a defect.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextBudgetExhaustionDoesNotAffectOuterExecute`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
