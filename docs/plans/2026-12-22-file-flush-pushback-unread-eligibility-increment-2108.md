# Increment 2108 — Reconcile File Flush pushback unread eligibility

## Scope
Align existing object.File Flush failure regressions with the Increment 2106 contract: queuing a byte with UnreadByte preserves the last-read byte's unread eligibility, while hasPending prevents a second pushback until the queued byte is consumed.

## Findings
- Reviewed the current main implementation of File.Read, UnreadByte, Write, Flush, and Close.
- Found three stale assertions in the existing object/object_test.go Flush failure cases. They expected canUnread=false immediately after UnreadByte even though no intervening non-empty write, read failure, or successful Flush invalidated eligibility.
- The affected paths cover input-drain failure and shared output Flush failures (including publish-then-error). The separate shared deferred-reader-error path intentionally clears canUnread on Flush failure and retains its false assertion.
- Existing TestFileUnreadByteRequiresReadBetweenUnreadCalls already covers repeated pushback after the queued byte is consumed; no duplicate test or new test file was needed.

## Changes
- [x] Updated three stale assertions to require canUnread=true while hasPending remains true.
- [x] Clarified assertion messages to distinguish queued pushback from unread eligibility.
- [x] Kept all tests in object/object_test.go.
- [x] Committed directly to main: 97304c24911f3ddf72e6730993ba380e8fc7ee0e.
- [x] Follow-up correction commit 2ebd4650f85553bcd39e92a0a4f2a62d476517cf retains the intentional `canUnread=false` behavior for the separate shared deferred-reader-error Flush path.
- [ ] Run focused object tests and full Go suite when a runnable local checkout is available.

## Validation
- Source-level review confirms UnreadByte preserves canUnread and hasPending rejects a second UnreadByte while the byte is queued.
- Write invalidates eligibility for non-empty writes; successful Flush clears pushback and eligibility; Close clears all wrapper state.
- Runtime tests and gofmt were not executed in this environment. Hosted CI results are intentionally ignored per user instruction.

## Status
Implemented; runtime validation pending. Next: continue File Read/Flush recovery-state audit using complete failure diagnostics, keeping tests consolidated in object/object_test.go.
