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
- [ ] Both destination-write and source-read precedence cases preserve the complete stack prefix and copy operands.
- [ ] Destination entries remain unchanged when inspectable.
- [ ] Existing test file is reused.
- [ ] gofmt, focused/full tests, Race, Fuzz, Vet, coverage, and hosted CI verified where available.

## Status
Plan created; regression expansion pending. Runtime validation is not yet available in this GitHub editing workflow.
