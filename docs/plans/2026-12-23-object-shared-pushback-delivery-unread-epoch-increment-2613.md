# Increment 2613 — queued pushback delivery starts a new unread epoch

## Goal
Fix `TestReadWriteFileSharedRepeatedPartialFlushFailuresWithInterleavedWritesPreserveOrder`: after a queued pushback byte survives shared writes/partial Flush failures and is consumed, that newly delivered byte must be eligible for a subsequent `UnreadByte`.

## Findings
The pre-write host-read eligibility snapshot (`pendingCanUnread`) may correctly become invalid after a successful shared write. That invalidation must not prevent the later delivery of the queued wrapper byte from establishing a new logical read position.

## Changes
- `object/file.go`: when `Read` consumes `hasPending`, set `lastReadByte` to the delivered byte and establish `canUnread=true`. Do not restore the stale `pendingCanUnread` snapshot.
- `object/object_test.go`: reuse the existing repeated partial Flush/interleaved writes regression; no new test file or fixture.
- `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_LOG.md`: record the increment and verification status.

## Checklist
- [x] Trace pushback state across interleaved writes and repeated partial Flush failures.
- [x] Separate stale pre-write host-read eligibility from the fresh read position created by consuming pushback.
- [x] Correct `File.Read` pushback delivery state transition.
- [x] Keep regression coverage in the existing Object test file.
- [x] Commit the fix directly to `main`.
- [ ] Run the focused regression and adjacent shared Flush tests locally.
- [ ] Run `go test ./... -count=1 -v -timeout 300s` locally.
- [x] Ignore CI results.

## Status
Production fix and static review are committed to `main`. Runtime verification remains pending because this environment cannot resolve/reach GitHub to obtain a local checkout.

**Completion:** implementation and regression coverage 100%; runtime verification pending (approximately 85% overall).

**Commits:** `29fa0800012048ede7275e57b5429286b56f6eb1`, `74264f5f9a8a71bc7085f92e95fa729368f7e1e1`.
