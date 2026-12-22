# Increment 2327 — Shared Flush partial publication before error

## Goal
Verify that a shared ReadWrite endpoint starts a fresh read-side EOF epoch when writer Flush publishes bytes and then returns an error, without losing wrapper pushback.

## Scope
- Extend the existing shared endpoint state-transition test in object/object_test.go.
- Reuse sharedFlushAppendStream; simulate partial publication with flushLimit and a non-nil flushErr.
- Start from data-bearing EOF with an explicit readstring owner and a queued UnreadByte.
- Verify published bytes remain readable, stale EOF ownership is cleared, pushback is retained/coalesced, and a successful retry publishes the remainder and establishes flushfile EOF ownership.
- No new test file; no production change unless the regression reveals a defect.

## Acceptance
- [x] Test grouped in the existing shared ReadWrite endpoint transition function.
- [x] Partial publication followed by writer Flush error is covered.
- [x] Old EOF owner and deferred EOF metadata are cleared while pushback is retained.
- [x] Published bytes remain readable in order; retry publishes the remainder and drains to stable flushfile EOF.
- [ ] Run focused shared endpoint test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression implementation and static review in progress; local Go runtime validation pending.

## Implementation
- Test commits: 043e1abc230ce7458e0513f681d01a7b7f1e63a2 (initial regression) and 94fd896a43cbd1efea21c492d7e7a1cf807d048b (unread-eligibility expectation correction).
