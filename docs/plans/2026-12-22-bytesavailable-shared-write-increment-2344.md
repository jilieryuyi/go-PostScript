# Increment 2344 — BytesAvailable across shared writes

## Goal
Verify availability queries follow bytes actually committed to a shared ReadWrite endpoint: unsuccessful zero-byte writes preserve terminal EOF, while partial writes that commit bytes reopen availability even when returning an error.

## Scope
- Extend existing shared zero-progress and partial-write regression tests in object/object_test.go.
- Assert BytesAvailable before and after writes, and through consuming the committed byte and observing EOF.
- No production change and no new test file.

## Acceptance
- [x] Audited BytesAvailable Len/Buffered logic and existing shared-write regressions.
- [ ] Add availability assertions to existing zero-progress write test.
- [ ] Add availability assertions to existing partial-write-with-error test.
- [ ] Static-review both paths and update development records.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Shared endpoint write tests already cover EOF preservation for zero-byte writes and EOF invalidation for committed partial writes.
- [x] BytesAvailable tests cover known Len and ordinary EOF, but do not combine the shared-write transitions with availability queries.
- Status: targeted coverage gap identified; implementation pending.
