# Increment 2595 — Shared Flush zero-progress Buffered Discard recovery

## Goal
Cover the shared read/write endpoint path where `Buffered()` reports pending bytes but `Discard(n)` returns a valid zero count with no error. The Flush contract reports `io.ErrUnexpectedEOF`; because the host reader did not advance, queued wrapper pushback and its unread history should remain intact and a later Flush should retry the same buffered bytes.

## Checklist
- [x] Reuse `sharedFlushPartialDiscardStream` and the existing `object/object_test.go`.
- [x] Add `TestReadWriteFileSharedFlushZeroProgressDiscardPreservesPushbackAndRetries`.
- [x] Assert zero progress returns `io.ErrUnexpectedEOF`, leaves the published byte buffered, preserves pushback and `canUnread`, and keeps the file open.
- [x] Consume the preserved pushback, retry Flush, and assert the buffered byte is discarded exactly once without an extra host Read.
- [x] Assert successful retry records stable `flushfile` EOF while leaving the file open.
- [x] No production code, fixture type, or additional test file required.
- [ ] Run the focused Object regression and `go test ./... -count=1 -v -timeout 10s` locally; the connected GitHub interface has no local Go shell. CI results are ignored.

## Status
Regression authored and statically reviewed; runtime Go verification pending.
