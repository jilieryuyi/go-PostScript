# Increment 1895 — Nested budget exhaustion restores caller execution stack

## Goal
Cover the interaction between nested independent-context execution budget exhaustion and restoration of a caller-owned ExecutionStack, including a subsequent call after the budget is already exhausted.

## Scope
- Outer and nested interpreters share an operator registry but use independent contexts.
- The nested context begins with a caller-owned ExecutionStack containing a sentinel.
- First nested Execute exhausts its one-step budget with pending work; a second Execute is rejected immediately because the budget remains exhausted.
- Verify the caller stack pointer and sentinel survive both paths, nested pending execution storage is cleared, and the outer interpreter continues independently.
- Reuse `vm/vm_test.go`; no production change unless a defect is exposed.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextBudgetExhaustionRestoresCallerExecutionStack`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
