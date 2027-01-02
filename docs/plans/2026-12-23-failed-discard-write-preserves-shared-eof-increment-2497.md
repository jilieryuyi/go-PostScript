# Increment 2497 — Failed discard-unread writes preserve shared EOF

## Scope
Extend the existing shared ReadWrite EOF regression matrix to include failed `WriteDiscardingUnread` attempts.

## Changes
- Extend `TestReadWriteFileDoesNotClearSharedEOFWithoutSuccessfulWriteBytes` in `object/object_test.go`.
- Reuse the existing table and `sharedWriteCountStream` fixture.
- Add discard-unread cases for zero bytes with a writer error, zero-byte short write, and invalid writer count.
- Assert failed discard-unread attempts revoke `canUnread` as specified, while shared EOF remains observable through `BytesAvailable`, `Read`, and the internal EOF state.
- Retain the ordinary `Write` cases in the same table for direct semantic comparison.
- No production changes, new test functions, fixtures, or test files.

## Acceptance
- [x] Reuse the existing shared EOF failure matrix and fixture.
- [x] Cover all three failed-write result classes for both ordinary and discard-unread writes.
- [x] Assert discard-unread eligibility is revoked even when no valid bytes are committed.
- [x] Assert unsuccessful shared writes do not clear EOF.
- [ ] Run the focused regression, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results.

## Status
Regression matrix committed directly to `main`. Go execution remains pending because the connected GitHub repository interface does not provide a local Go command runner.
