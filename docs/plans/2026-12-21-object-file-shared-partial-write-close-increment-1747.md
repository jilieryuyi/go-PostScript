# Increment 1747 — shared partial-write Close commits accepted prefix

## Goal
Verify Close on a shared ReadWrite endpoint commits the accepted prefix of a partial write before closing the resource, while preserving the write error and maintaining terminal/idempotent close behavior.

## Tasks
- [ ] Extend the existing sharedFlushAppendStream test helper with opt-in partial-write behavior; defaults must preserve existing tests.
- [ ] Add a regression in TestFileCloseFlushesOutputBeforeClosingResource.
- [ ] Assert partial Write returns the accepted count and configured writer error.
- [ ] Assert Close flushes the accepted prefix before underlying Close and closes exactly once.
- [ ] Assert the unwritten suffix is not published and Read/Write after Close are rejected.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and remediate evidenced failures.

## Constraints
- Directly on main; keep tests in object/object_test.go.
- Reuse sharedFlushAppendStream; no new test file.
- Avoid production changes unless the regression exposes a defect.

## Acceptance
Close publishes only bytes accepted by the partial Write, invokes endpoint Close once after Flush, and leaves File terminally closed even though Write reported an error.
