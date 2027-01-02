# Increment 1903 — VM callback budget accounting consistency

## Goal
Audit VM execution-state consistency when an extension operator explicitly accounts for internal work and exhausts the shared execution budget during its callback.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Register an extension callback that preserves an operand result, performs explicit `ExecutionContext.Tick` calls, and reaches `ErrExecutionLimit`.
- Verify callback work remains charged monotonically, pending program work is discarded, completed operand work remains observable, temporary execution attachment is restored, and the guard is released.
- Extend the test budget and reuse the same interpreter to verify accounting resumes from the exact prior step count.

## Implementation
- [x] Added `TestExecutePreservesCallbackBudgetConsumptionAcrossExhaustionAndReuse`.
- [x] Covered callback-local work accounting, partial result preservation, pending execution cleanup, and same-interpreter reuse after a caller budget extension.
- [x] Reused existing `vm/vm_test.go`; no production code change or additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Initial test commit: `563d8e11ff5c5f868ccac6d31f16ca57579f6bdc`.
- Comparison correction commit: `e170dd187d76100517042fcea784947107060b6a`.
