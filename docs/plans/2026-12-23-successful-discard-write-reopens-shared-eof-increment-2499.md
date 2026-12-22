# Increment 2499 — Successful discard-unread write reopens shared EOF

## Scope
Extend the existing shared EOF recovery test to verify the successful `WriteDiscardingUnread` path, not only ordinary `Write`.

## Changes
- Extend `TestReadWriteFileClearsSharedEOFAfterSuccessfulWrite` in `object/object_test.go`.
- Reuse `sharedWriteCountStream` and the existing test function.
- Observe EOF on a shared ReadWrite endpoint, commit one byte through `WriteDiscardingUnread`, and assert the EOF epoch is reopened.
- Verify unread eligibility stays revoked, pending error is clear, `BytesAvailable` reports the appended byte, and subsequent reads return the byte then EOF.
- No production changes and no new test function, fixture, or test file.

## Acceptance
- [x] Cover successful positive-progress `WriteDiscardingUnread` after observed shared EOF.
- [x] Assert EOF is cleared only after the writer reports committed progress.
- [x] Assert appended data is readable and EOF is re-observed after consumption.
- [x] Keep coverage in the existing consolidated Object test file.
- [ ] Run focused and full Go test suites locally.
- [x] Ignore CI results.

## Status
Regression coverage committed directly to `main`. Go execution remains pending because the connected GitHub interface does not provide a local Go command runner.
