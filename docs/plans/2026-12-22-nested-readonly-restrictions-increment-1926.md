# Increment 1926 — Nested errors preserve shared composite read-only restrictions

## Goal
Verify that monotonic `readonly` access changes to shared arrays, strings, and dictionaries survive a nested `Execute` error without preventing reads or allowing writes.

## Coverage
- [x] Inner execution applies `readonly` to shared array, string, and dictionary instances before returning a sentinel error.
- [x] Outer execution catches the nested error and verifies all three aliases retain `ReadOnly` access.
- [x] Reads through the shared aliases remain available.
- [x] Writes through each shared alias are rejected after the nested failure.
- [x] Both interpreters release execution guards and clear execution stacks.
- [x] Reused existing `vm/vm_test.go`; no additional test file and no production code change.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression implementation: 100%.
- Production implementation: not required; composite access restrictions are monotonic shared-object state.
- Validation: pending; no local Go execution is claimed.
