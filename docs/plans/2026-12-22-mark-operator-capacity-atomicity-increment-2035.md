# Increment 2035 — mark operator capacity and failure atomicity

## Scope
Close the remaining stack-capacity and failure-atomicity checks for the PostScript `mark`, `counttomark`, and `cleartomark` operators.

## Work
- Verify `mark` returns `ErrStackOverflow` without changing an already-full operand stack.
- Verify `counttomark` returns `ErrStackOverflow` without consuming the nearest mark or values when no result slot is available.
- Verify `cleartomark` without a matching mark leaves unrelated operands unchanged.
- Keep all cases grouped in the existing `vm/vm_test.go`; do not add a test file.
- No production change unless a concrete implementation defect is demonstrated.

## Acceptance / progress
- [x] Added full-capacity `mark` regression and exact stack snapshot assertion.
- [x] Added full-capacity `counttomark` regression and exact stack snapshot assertion.
- [x] Added missing-mark `cleartomark` regression and exact stack snapshot assertion.
- [x] Reused `vm/vm_test.go`; no new test file or production change.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record terminal hosted CI result for the final source SHA.

## Status
Implementation committed directly to `main` in commit `c409570ab8643fc2174ff0c24bba718e0e37c172`. Runtime validation has not been executed in this workflow; no test pass is claimed. Existing queued CI runs remain independent and must be reconciled when they start/finish.
