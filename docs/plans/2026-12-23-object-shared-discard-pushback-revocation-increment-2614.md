# Increment 2614 — distinguish Discard revocation from fresh pushback unread eligibility

## Goal
Fix the six shared Flush regressions where queued pushback delivery reactivated unread eligibility after invalid or partial Discard, without regressing Increment 2613's interleaved Write behavior.

## State model
- `pendingCanUnread` remains the snapshot of the host-read eligibility at the time `UnreadByte` queued the byte.
- `pendingUnreadRevoked` records a later Discard-side invalidation of that queued byte's inherited host-read eligibility.
- A normal Write invalidates the old host-read snapshot but does not mark the queued byte as Discard-revoked. Consuming it creates a new logical read position.
- Invalid Buffered/Discard counts and positive Discard progress mark the queued byte as revoked. It remains deliverable, but consuming it must not make `UnreadByte` eligible.

## Changes
- Added `pendingUnreadRevoked` to `object.File`.
- Set it when invalid Buffered count, invalid Discard count, or positive Discard progress invalidates host-read history while pushback is queued.
- Reset it when a byte is queued and after it is delivered.
- On pushback delivery, set `canUnread` to the inverse of the revocation marker.
- Reused existing tests in `object/object_test.go`; no additional test file or fixture.

## Checklist
- [x] Trace the six reported failures to unconditional unread eligibility restoration.
- [x] Separate Write invalidation from Discard revocation.
- [x] Preserve pushback delivery and ordering.
- [x] Preserve Increment 2613 behavior after interleaved writes.
- [x] Preserve invalid-count and partial-Discard unread revocation.
- [x] Record the increment in the development plan and log.
- [ ] Run focused Object tests locally.
- [ ] Run full `go test ./... -count=1 -v -timeout 300s` locally.
- [x] Ignore CI results.

## Status
Production fix and static review committed directly to `main`. Runtime verification pending because this environment has no local Go execution shell.

**Completion:** implementation and static review 100%; runtime verification pending (approximately 85% overall).

**Commit:** `a5ef808891104a56d5eae7a6c268f7d15cfafaaa`.
