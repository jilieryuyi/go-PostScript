# Increment 1987 — Atomic failure behavior for aliased String putinterval views

## Scope
Exercise access failures when the String `putinterval` destination and source are overlapping views of the same backing bytes.

## Regression coverage
- ReadOnly destination view is rejected with destination-write error precedence.
- ExecuteOnly source view is rejected as unreadable.
- NoAccess source view is rejected as unreadable.
- Every failure preserves the complete operand stack and all backing bytes.
- Tests remain in `vm/vm_test.go`; no new test file or production change.

## Progress
- [x] Add the three VM-level access failure cases.
- [x] Assert stack and backing-byte failure atomicity.
- [x] Update plan, status, and log.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `a484cbcdc2e33b04c3c6789118527212eeae9217`.

## Validation note
Local Go validation was not executed in this workflow. CI must validate the exact test source commit; no passing result is claimed.
