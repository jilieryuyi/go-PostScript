# Increment 2498 — Correct shared EOF unread-eligibility expectation

## Cause
Increment 2496 added an assertion that expected `canUnread` to remain true after a shared endpoint returned a zero-byte EOF. The current Read contract intentionally revokes unread eligibility on a zero-byte read, including EOF. The test expectation was inconsistent with the implementation and the existing stale-byte prevention rule.

## Changes
- Correct the existing `TestReadWriteFileClearsSharedEOFAfterSuccessfulWrite` in `object/object_test.go`.
- Continue asserting nil and non-nil empty `WriteDiscardingUnread` calls preserve the observed shared EOF.
- Expect `canUnread=false` after the zero-byte EOF read and verify no pushback is created.
- Verify `UnreadByte` is rejected with the unavailable-byte error and EOF remains stable.
- Preserve the subsequent successful-write assertions proving a positive shared write reopens the EOF epoch.
- No production changes and no new test function, fixture, or test file.

## Acceptance
- [x] Correct the stale unread-eligibility expectation.
- [x] Retain empty-write EOF preservation checks.
- [x] Verify rejected UnreadByte does not mutate EOF/pushback state.
- [ ] Run focused test and full Go test suite locally.
- [x] Ignore CI results.

## Status
Test correction committed directly to `main`. Go execution remains pending; the connected GitHub interface has no local Go command runner.
