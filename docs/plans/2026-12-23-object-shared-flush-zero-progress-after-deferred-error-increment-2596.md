# Increment 2596 — Zero-progress shared Discard after deferred read-error delivery

## Goal
Exercise the interaction between a previously deferred non-EOF host read error, its delivery to the caller, a subsequent successful read and pushback, and a shared writer Flush whose buffered Discard makes valid zero progress.

## Checklist
- [x] Reuse `sharedFlushPartialDiscardStream` and existing `object/object_test.go`.
- [x] Add `TestReadWriteFileSharedFlushZeroProgressDiscardAfterDeferredErrorPreservesPushback`.
- [x] Verify the deferred read error is delivered exactly once before Flush and cleared from wrapper state.
- [x] Verify zero-progress Discard returns `io.ErrUnexpectedEOF` without consuming queued pushback or revoking its unread eligibility.
- [x] Verify retry drains the remaining buffered input without another host Read and leaves stable flushfile EOF.
- [x] No production code, fixture type, or test file added.
- [ ] Run focused Object regression and `go test ./... -count=1 -v -timeout 10s` locally; connected GitHub interface has no local Go shell. CI results ignored.

## Status
Regression authored and statically reviewed; runtime Go verification pending.
