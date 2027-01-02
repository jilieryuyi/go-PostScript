# Increment 2030 — Dictionary copy successful stack-prefix preservation

## Scope
Strengthen the successful Dictionary `copy` operator contract: consuming source and destination and returning the destination must preserve all unrelated lower operands in their original order.

## Regression
- Extend the existing `TestDictionaryCopyAccessMergeAndAtomicity` in `vm/vm_test.go`.
- Push two distinct sentinel operands before source and destination.
- Execute a successful merge and compare the complete resulting stack to the exact expected sequence: both sentinels followed by the original destination object.
- Verify merged dictionary contents and destination object identity.
- No new test file; production changes only if the regression demonstrates a defect.

## Acceptance
- [x] Full operand stack assertion covers two distinct lower sentinels and the returned destination object after successful copy.
- [x] Asserted destination object identity, incoming source value, and retention of a destination-only entry.
- [x] Extended `TestDictionaryCopyAccessMergeAndAtomicity` in `vm/vm_test.go`; no new test file and no production change.
- [x] Added test block in gofmt style.
- [ ] Focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal result.

## Status
Regression expansion committed on `main` (`47344ed`). Runtime validation is unavailable in the current GitHub editing workflow; no test pass is claimed.
