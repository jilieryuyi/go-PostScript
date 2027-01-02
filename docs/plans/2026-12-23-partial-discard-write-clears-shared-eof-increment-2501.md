# Increment 2501 — Partial discard-unread writes clear shared EOF

## Scope
Extend the existing partial shared-write regression matrix to cover both ordinary writes and discard-unread writes.

## Changes
- Extend `TestReadWriteFilePartialSharedWriteClearsEOFAndPreservesWriteResult` in `object/object_test.go`.
- Run the existing positive partial-progress cases through both `Write` and `WriteDiscardingUnread`.
- Cover writer-error and implicit-short-write results for each API.
- Assert that one committed byte clears the previous shared EOF, unread eligibility remains revoked, the committed prefix is readable, and EOF is observed again after consumption.
- Reuse the existing fixture and test function; no production changes or new test files.

## Acceptance
- [x] Cover ordinary and discard-unread partial writes with writer error.
- [x] Cover ordinary and discard-unread short writes without writer error.
- [x] Verify positive progress clears shared EOF despite the returned write error.
- [x] Verify committed prefix readability and subsequent EOF.
- [x] Keep coverage in the existing consolidated Object test file.
- [ ] Run focused and full Go test suites locally.
- [x] Ignore CI results.

## Status
Regression coverage committed directly to `main`. Go execution remains pending because the connected GitHub interface does not provide a local Go command runner.
