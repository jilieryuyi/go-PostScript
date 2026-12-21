# Increment 1920 — Nested Execute commit isolation

## Goal
Verify that a successful inner Execute is an independent transaction: its PRNG state and result remain committed even when the enclosing operator later fails and causes the outer Execute to roll back.

## Coverage
- [x] Run an inner Execute successfully from an outer operator callback.
- [x] Verify the inner `rand` state and result remain committed after the outer callback returns an error.
- [x] Verify the outer context rolls back its own random state and does not retain operands.
- [x] Verify both execution guards/stacks are released and the inner interpreter continues from its committed PRNG state.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production code change: none; this increment specifies and tests nested transaction isolation.
- Validation: pending; no local test execution is claimed.
- Test commit: `ddcbdea2950c29955c829c40b0b14723866fd2c5`.
