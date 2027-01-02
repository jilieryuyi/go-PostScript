# Increment 2598 — Zero-progress shared Discard with a host error

## Goal
Cover the distinction between a valid zero-progress Discard accompanied by a host error and a zero-progress Discard without an error. The former must return the original host error, preserve queued pushback and its still-valid unread history, and allow a later Flush retry.

## Checklist
- [x] Extend the existing invalid-Discard-count table with a zero-count plus host-error case.
- [x] Assert the original host error is returned rather than an invalid-count diagnostic or `io.ErrUnexpectedEOF`.
- [x] Assert zero host advancement preserves `canUnread` while the queued pushback remains.
- [x] Assert the retry succeeds, drains published input once, and establishes stable flushfile EOF.
- [x] Keep coverage in the existing `object/object_test.go`; no production changes or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; connected GitHub interface has no local Go shell. CI results ignored.

## Status
Regression added to an existing table-driven test; runtime Go verification pending.
