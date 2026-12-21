# Increment 1918 — Restore execution budget and random state after panic

## Goal
Verify panic cleanup restores the execution budget, cumulative step counter, and PRNG state when an extension callback tampers with all three protected values.

## Coverage
- [x] Establish a nonzero cumulative step count before entering the failing Execute call.
- [x] Mutate budget, erase prior steps, and corrupt PRNG state in one callback before panic.
- [x] Verify budget, step count, remaining budget, and random state return to their Execute-entry values.
- [x] Verify execution resources and guard are released.
- [x] Verify the interpreter can be reused successfully.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production logic change: not required; the existing deferred Execute transaction restores these protected values.
- Validation: pending; no local test execution is claimed.
- Test commit: `039f187d2dd0a57eeed46c79885342296422fdac`.
