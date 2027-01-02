# Increment 2593 — Shared Flush replaces deferred data EOF ownership

## Goal
Verify a successful shared ReadWrite Flush replaces a still-deferred data-bearing EOF with a fresh `flushfile`-owned EOF when wrapper pushback is queued.

## Scope and constraints
- Work directly on `main`.
- Keep the regression with related File state-machine tests in `object/object_test.go`.
- Reuse `sharedFlushAppendStream`; do not add fixture types or test files.
- Preserve production behavior unless a reproducible defect is demonstrated.
- Ignore CI results; do not claim Go tests passed unless executed locally.

## Checklist
- [x] Trace `Read` data+EOF deferral and `UnreadByte` pushback state.
- [x] Trace shared writer `Flush` resetting the prior EOF epoch and arming pushback coalescing.
- [x] Add a regression where initial `old` data returns with EOF, the final byte is unread, staged `new` data is published, and successful input Flush drains the new epoch.
- [x] Assert the old `readstring` EOF ownership is replaced by `flushfile`, queued pushback is discarded by successful Flush, and the file remains open.
- [x] Assert subsequent Read observes stable Flush-owned EOF without extra host reads.
- [x] Reuse the existing Object test file and fixture; no production code or fixture additions.
- [x] Update root/docs development plans, log, and status.
- [ ] Run the focused regression, adjacent shared Flush regressions, and `go test ./... -count=1 -v -timeout 10s` locally; runtime verification remains pending because the connected GitHub interface has no Go shell.

## Status
Static audit and regression authoring complete; runtime verification pending.

- Follow-up review corrected the pre-Flush assertion: `UnreadByte` queues the byte with `coalescePending=false`; the shared writer Flush is the transition that arms coalescing. Commit: `a74bcbf32a46dc255b458da0b9a97652bf6a6edd`.
