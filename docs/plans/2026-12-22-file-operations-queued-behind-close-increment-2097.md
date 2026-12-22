# Increment 2097 — file operations queued behind Close

## Scope
Verify that Read, Write, Flush, BytesAvailable, and UnreadByte cannot access host endpoints after a concurrent Close has entered its terminal transition and released the file lock.

## Changes
- Reuse `vmBlockingCloser` and `vmSharedFlushReadWriteEndpoint` in `vm/vm_test.go`.
- Hold Close inside the underlying closer while it owns the File mutex; start the other operations while Close is in progress, then release Close.
- Assert Close succeeds, all queued operations reject the closed file, and no host Read/Write/Flush is performed after the single Close-time Flush.
- No new test file; no production change unless this exposes a lifecycle defect.

## Validation
- [x] Plan archived before implementation.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] CI results are intentionally ignored per user instruction.

## Status
Plan recorded; implementation pending.
