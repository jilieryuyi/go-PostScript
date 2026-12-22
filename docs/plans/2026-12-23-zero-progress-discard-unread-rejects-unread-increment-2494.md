# Increment 2494 — Zero-progress discard-unread rejects stale UnreadByte

## Scope
Complete the shared ReadWrite File regression for a zero-progress `WriteDiscardingUnread` attempt when wrapper pushback and a deferred read error are already pending.

## Changes
- Extend the existing `TestFileWriteDiscardingUnreadZeroProgressRetryPreservesDeferredReadError` in `object/object_test.go`.
- Assert that a zero-progress write retains the queued pushback byte and original deferred read error while revoking `canUnread`.
- Exercise the public `UnreadByte()` method and require rejection without changing pushback or deferred-error state.
- Keep the existing retry and output-order checks; no production change, fixture, or new test file.

## Acceptance
- [x] Reuse the existing Object test and fixture.
- [x] Verify zero-progress write retains pushback and deferred read error.
- [x] Verify stale UnreadByte history is rejected through the public API.
- [x] Verify rejection is state-preserving.
- [ ] Run focused regression, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results.

## Status
Regression assertions committed directly to `main`; Go execution remains pending because the connected GitHub repository interface does not provide a local Go command runner.
