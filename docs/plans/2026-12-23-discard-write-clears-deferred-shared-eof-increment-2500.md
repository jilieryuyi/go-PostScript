# Increment 2500 — Discard-unread write clears deferred shared EOF and pushback

## Scope
Extend the existing shared ReadWrite pushback/deferred-EOF regression test to cover the `WriteDiscardingUnread` path.

## Changes
- Extend `TestReadWriteFilePreservesPushbackWhenSuccessfulWriteClearsDeferredEOF` in `object/object_test.go`.
- Start from a shared read returning data with deferred EOF, then queue that byte with `UnreadByte`.
- Commit one byte with `WriteDiscardingUnread`.
- Assert the queued pushback and deferred EOF metadata are discarded, and only the newly committed byte remains readable.
- Reuse the existing stream fixture and test function; no production changes or new test files.

## Acceptance
- [x] Cover successful discard-unread write with both pushback and deferred EOF pending.
- [x] Assert pushback, EOF, pending error, and pending-data-EOF state are cleared.
- [x] Assert only the newly committed byte is available/readable, followed by EOF.
- [x] Keep coverage in the existing consolidated Object test file.
- [ ] Run focused and full Go test suites locally.
- [x] Ignore CI results.

## Status
Regression coverage committed directly to `main`. Go execution remains pending because the connected GitHub interface does not provide a local Go command runner.
