# Increment 1900 — Nested budget exhaustion isolation

## Goal
Verify that budget exhaustion in the deepest nested interpreter is propagated to its immediate callback without consuming or corrupting the budgets and results of enclosing interpreters.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Create outer and middle contexts with available budget and an inner context with a one-step budget.
- Let the inner execution complete one operand push and then exhaust its budget on pending work.
- Handle the inner `ErrExecutionLimit` in the middle callback and allow both enclosing executions to complete.
- Verify partial inner results remain local, enclosing results and budgets remain independent, all guards and execution-stack attachments are restored, and exhausted-budget retry is side-effect-free.

## Implementation
- [x] Added `TestExecuteNestedBudgetExhaustionIsolatedAcrossThreeContexts`.
- [x] Reused existing VM test file; no production code change or additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Source commit: `79160dcda3213236c1a338af98ea8f12604705c8`.
