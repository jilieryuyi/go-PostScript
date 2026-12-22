# Increment 2597 — Partial Discard error followed by zero-progress retry

## Goal
Cover a multi-attempt shared ReadWrite Flush sequence where the first buffered Discard advances partially and returns an error, the next attempt reports valid zero progress, and a later attempt succeeds.

## Checklist
- [x] Audit existing partial-Discard-error and zero-progress regressions; their individual cases existed, but not this ordered combination.
- [x] Extend the existing `sharedFlushPartialDiscardStream` fixture with a call-indexed zero-progress outcome.
- [x] Add `TestReadWriteFileSharedFlushPartialDiscardErrorThenZeroProgressPreservesPushback` to the existing `object/object_test.go`.
- [x] Verify partial progress revokes stale unread eligibility while retaining queued pushback.
- [x] Verify the subsequent zero-progress attempt returns `io.ErrUnexpectedEOF`, retains pushback and does not read or discard remaining host bytes.
- [x] Verify a third Flush retry discards the remainder without duplicate host reads and leaves stable flushfile EOF.
- [x] No production code or new test file added.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; connected GitHub interface has no local Go shell. CI results ignored.

## Status
Regression authored and statically reviewed; runtime Go verification pending.
