# Increment 2495 — Empty discard-unread writes preserve queued state and deferred errors

## Scope
Strengthen the shared ReadWrite File regression for zero-length `WriteDiscardingUnread` calls when both wrapper pushback and a deferred reader error are pending.

## Changes
- Extend the existing `TestFileWriteDiscardingUnreadEmptyWritePreservesUnreadEligibility` in `object/object_test.go`.
- Use the existing `sharedWriteCountStream` fixture to produce data and a deferred read error together.
- Queue the returned byte with `UnreadByte()`, then exercise both nil and non-nil empty slices.
- Assert each empty write preserves pushback, `canUnread`, and the original deferred error.
- Verify duplicate `UnreadByte()` is rejected by the existing-pushback guard without changing state, then read the pushed-back byte and receive the original deferred error in order.
- No production change, new test function, fixture, or test file.

## Acceptance
- [x] Reuse the existing Object test and fixture.
- [x] Cover nil and empty non-nil writes with queued pushback and deferred read error.
- [x] Verify rejected duplicate unread is state-preserving.
- [x] Verify pushback byte precedes delivery of the deferred read error.
- [ ] Run the focused regression, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results.

## Status
Regression assertions committed directly to `main`. Go execution remains pending because the connected GitHub repository interface does not provide a local Go command runner.
