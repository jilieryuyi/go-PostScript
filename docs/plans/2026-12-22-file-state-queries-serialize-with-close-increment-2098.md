# Increment 2098 — file state queries serialize with Close

## Scope
Verify Access, CanRead, CanWrite, and IsClosed cannot observe an intermediate Close transition while the underlying closer is blocked.

## Changes
- Reuse the existing `blockingFileCloser` in `object/object_test.go`.
- Hold Close in the underlying closer, launch all four state queries, and confirm none completes before Close is released.
- Verify queries then observe the immutable access mode and fully finalized closed state.
- Keep object lifecycle tests together; no new test file or production change unless a defect is exposed.

## Validation
- [x] Plan archived before implementation.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [x] Ignore hosted CI results per user instruction.

## Status
Plan recorded; implementation pending.
