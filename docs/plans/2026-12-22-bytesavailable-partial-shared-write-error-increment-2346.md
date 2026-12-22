# Increment 2346 — BytesAvailable after partial shared write error

## Goal
Verify a shared ReadWrite endpoint reports only bytes actually committed by a partial write that also returns an error, and that the write error does not hide those readable bytes.

## Scope
- Extend sharedDualAvailabilityBuffer with configurable partial-write/error behavior.
- Add a focused regression in object/object_test.go for EOF, partial write plus error, availability, consumption, and subsequent EOF.
- No production change and no new test file.

## Acceptance
- [x] Audited shared File.write state transitions and BytesAvailable error handling.
- [x] Added partial-write-with-error coverage using the shared Len/Buffered helper.
- [x] Static-reviewed helper and assertions; all tests remain in object/object_test.go.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Existing partial-write tests validate BytesAvailable for a successful committed byte with an error, but use a different bytes.Buffer helper exposing Len only.
- [x] Increment 2345 validates Len/Buffered source selection only for successful writes; the combined partial-error plus dual-availability path is not directly covered.
- [ ] Run focused tests and package/full Go tests locally when a Go shell is available; CI ignored.
- Status: regression and static inspection complete; runtime verification pending (approximately 80%).
