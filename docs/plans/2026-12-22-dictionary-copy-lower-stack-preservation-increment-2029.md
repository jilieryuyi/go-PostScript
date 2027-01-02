# Increment 2029 — Dictionary copy lower-stack preservation

## Scope
Strengthen the VM dictionary-copy access-precedence regression so failure atomicity is verified with unrelated operands below the source/destination pair, not merely with the two copy operands.

## Changes
- Extend the existing `TestDictionaryCopyAccessPrecedenceOverSourceAndCapacityErrors` in `vm/vm_test.go`.
- Push a distinct sentinel operand before source and destination in each precedence case.
- Assert the complete stack (including the sentinel) is unchanged after access rejection.
- Keep destination entry snapshot checks for the capacity case; retain destination access precedence coverage.
- Do not create a new test file or change production code unless the regression exposes a defect.

## Acceptance
- [x] Both destination-write and source-read precedence cases now include a lower unrelated sentinel; the complete stack snapshot is compared after rejection.
- [x] Destination entries remain unchanged in the readable full-capacity case; ReadOnly destination remains uninspectable through Entries by contract.
- [x] Reused `TestDictionaryCopyAccessPrecedenceOverSourceAndCapacityErrors` in `vm/vm_test.go`; no new test file and no production change.
- [x] Rewrote the touched test function in gofmt style.
- [ ] Focused/full tests, Race, Fuzz, Vet, coverage, and hosted CI terminal results.

## Status
Regression expansion committed on `main` (`9e4b53c`, formatting follow-up `24624c2`). Runtime validation is not yet available in this GitHub editing workflow; no test pass is claimed.
