# Increment 2615 — persist unread revocation after pushback delivery

## Goal
Stop the six shared Flush invalid-Discard regressions from reappearing after Increment 2614 by making revocation of the last delivered pushback byte an explicit state, rather than relying only on `canUnread`.

## State transition
- `pendingUnreadRevoked`: queued pushback byte's inherited unread eligibility was revoked by invalid Buffered/Discard counts or positive Discard progress.
- When queued pushback is delivered, transfer that bit to `lastReadUnreadRevoked`.
- `UnreadByte` rejects if either `canUnread` is false or `lastReadUnreadRevoked` is true.
- A subsequent successful host read establishes a new last-read byte and clears `lastReadUnreadRevoked`.
- Ordinary Write invalidation does not set the revocation bit, preserving Increment 2613's fresh logical read position after queued pushback delivery.

## Checklist
- [x] Add persistent last-read revocation state.
- [x] Transfer queued revocation on pushback delivery.
- [x] Assert that fresh host reads clear the persistent revocation marker in the invalid-count, later-invalid, and alternating-discard recovery paths.
- [x] Guard UnreadByte with the persistent revocation state.
- [x] Clear revocation only when a new host byte is successfully read.
- [x] Keep related regressions in existing `object/object_test.go`; add explicit assertions that `lastReadUnreadRevoked` remains set after delivery in the invalid-count, later-invalid, and alternating-discard paths.
- [x] Update development plan and log.
- [ ] Run focused Object regressions and full `go test ./... -count=1 -v -timeout 300s` locally.
- [x] Ignore CI results.

## Status
Production change committed to `main`; static state-transition review complete. Runtime verification pending due to lack of a local Go execution environment in the connected GitHub tools.

**Completion:** implementation/static review complete; runtime verification pending (approximately 85% overall).

**Commit:** `a987f376a9ef7c55836895cd28a5edc59ac118a2`.


## Follow-up: revoke queued unread history on additional host transitions

- [x] When a coalesced host Read returns an invalid count after delivering pushback, mark the requeued byte's unread history revoked.
- [x] When a deferred non-EOF read error blocks Flush while pushback is queued, revoke the queued unread snapshot.
- [x] When Flush drain returns an invalid count, revoke queued unread history.
- [x] When a successful Flush drain advances host input while pushback is queued, invalidate the old host-read snapshot without revoking the queued byte's fresh logical read eligibility.
- [x] Add a regression test for deferred-error-blocked Flush and verify the queued byte remains readable but cannot resurrect stale UnreadByte eligibility.
- [ ] Run focused and full Go test suites locally; execution is not available in this environment.

- [x] Revoke the queued unread snapshot when an ordinary shared Write succeeds, including zero-progress writes; preserve the queued byte for delivery.
- [x] Revoke the queued unread snapshot immediately when `WriteDiscardingUnread` begins, including invalid/failed writer outcomes.
- [x] Extend the existing zero-progress/retry shared-write test to assert that pushback delivery cannot revive pre-write UnreadByte eligibility.

- [x] Assert the zero-progress shared-write retry case also leaves pushback readable but rejects stale UnreadByte after delivery.


## Follow-up: preserve fresh eligibility after valid Flush progress

- [x] Fix ordinary shared Write so it does not set `pendingUnreadRevoked`; consuming the retained pushback byte establishes a fresh logical read position.
- [x] Keep revocation for explicit discard-unread writes, invalid Discard/read counts, and deferred-error-blocked Flush paths where the host position cannot safely be treated as a fresh read.
- [x] Do not propagate the revocation marker on valid positive Discard or successful Flush drain progress; these invalidate the previous host snapshot, but queued pushback delivery itself is a new logical read.
- [x] Update the zero-progress shared-write retry regression to verify `UnreadByte` succeeds after the queued byte is consumed, and can be consumed again in order.
- [ ] Run the reported focused test and full Go suite locally.


## Follow-up: release revocation metadata on Close

- [x] Clear `pendingUnreadRevoked` and `lastReadUnreadRevoked` alongside the existing pushback, unread, and coalescing state when Close releases the endpoints.
- [x] Extend `TestFileCloseReleasesSharedPushbackState` in the existing object test file to seed and assert cleanup of all four pushback/unread transition markers.
- [ ] Run focused and full Go test suites locally.
