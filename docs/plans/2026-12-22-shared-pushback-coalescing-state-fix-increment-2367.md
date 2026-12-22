# Increment 2367 — Shared Pushback Coalescing State Fix

## Failure
`TestReadWriteFileSharedPushbackCoalescingSurvivesTransientEmptyRead` failed because `coalescePending` remained true after the subsequent ordinary Read had consumed the appended bytes.

## Root cause
The pushback Read path correctly retained coalescing permission after an underlying `0, nil` result. However, the ordinary Read path did not retire that permission after later progress or an error/EOF result.

## Change
In `object/file.go`, clear `coalescePending` on an ordinary underlying Read when `n > 0` or `err != nil`. Preserve it for `0, nil`, allowing the caller to retry without losing the pending coalescing window.

## Acceptance
- [x] Existing regression continues to assert that coalescing survives transient no-progress.
- [x] After appended bytes are read, coalescing is cleared and endpoint data is exhausted.
- [x] No new test file; existing object/object_test.go test retained.
- [ ] Focused and full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Production commit: `82a07605ea26034229cafc0411e3cb0097e6794e`.

Estimated completion: 80% (fix and static review complete; runtime validation pending).
