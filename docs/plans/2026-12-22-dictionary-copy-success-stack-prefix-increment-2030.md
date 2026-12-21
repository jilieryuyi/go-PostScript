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
- [ ] Full operand stack preserved on successful dictionary copy.
- [ ] Destination identity and merge semantics retained.
- [ ] Existing grouped test file reused.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage, and hosted CI verified where available.

## Status
Plan created; regression expansion pending. Runtime validation is unavailable in the current GitHub editing workflow.
