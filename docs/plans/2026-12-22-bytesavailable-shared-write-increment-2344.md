# Increment 2344 — BytesAvailable across shared writes

## Goal
Verify availability queries follow bytes actually committed to a shared ReadWrite endpoint: unsuccessful zero-byte writes preserve terminal EOF, while partial writes that commit bytes reopen availability even when returning an error.

## Scope
- Extend existing shared zero-progress and partial-write regression tests in object/object_test.go.
- Assert BytesAvailable before and after writes, and through consuming the committed byte and observing EOF.
- No production change and no new test file.

## Acceptance
- [x] Audited BytesAvailable Len/Buffered logic and existing shared-write regressions.
- [x] Added BytesAvailable assertions before and after the zero-progress shared write.
- [x] Added BytesAvailable assertions after the committed partial write, after consuming its byte, and after observing EOF.
- [x] Static-reviewed both existing regression tests; no new test file.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Shared endpoint write tests already cover EOF preservation for zero-byte writes and EOF invalidation for committed partial writes.
- [x] BytesAvailable tests cover known Len and ordinary EOF, but do not combine the shared-write transitions with availability queries.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.
- Status: regression and static inspection complete; runtime verification pending (approximately 80%).
