# Increment 1563 — negative int64 dictionary-key boundary

## Goal
Complete the signed lower-bound counterpart to Increment 1562's positive int64/real dictionary-key boundary coverage.

## Scope
- Verify that the exact real value -2^63 aliases the minimum int64 dictionary key during VM dictionary copy.
- Verify that the next representable float below -2^63 remains a distinct real key and is not converted/aliased to int64.
- Assert merged entry counts and lookups through both key representations.
- Keep regression cases in the existing `vm/vm_test.go`; do not add a test file.
- No production change unless a regression demonstrates an implementation defect.

## Acceptance
- [x] Add exact negative 2^63 alias regression.
- [x] Add next-representable-below-boundary non-alias regression.
- [ ] Run focused VM tests and full Go test suite.
- [ ] Inspect hosted CI for the final source SHA and record its actual conclusion.

## Progress
- Test cases added to the existing consolidated VM test file.
- The current `equalIntegerAndReal` implementation admits exactly -2^63 and rejects values below it; this increment protects both sides of the lower boundary.
- Hosted validation is pending; no test-pass or CI-success claim is made.
