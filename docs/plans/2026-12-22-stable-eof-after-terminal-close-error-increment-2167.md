# Increment 2167 — stable EOF after terminal Close error

## Problem
The previous increment made readStreamByteWithEOFPolicy reject every retry after a terminal Close error. Current regression tests and the existing closed-file operator matrix establish a different contract: the operation that first observes EOF propagates the Close error, while subsequent reads of the now-closed readable file return stable EOF (false for read/readline).

## Change
- Remove the extra File.CloseError state/API; File.Close continues returning its original flush/close error on the first close attempt.
- Make readStreamByteWithEOFPolicy treat any already-closed readable file as io.EOF.
- Keep the first EOF-triggered Close error propagation unchanged.
- Restore retry assertions for read and readline to empty/false.
- Update CR lookahead retry coverage to the same stable EOF contract.
- Keep tests consolidated in vm/vm_test.go.

## Acceptance
- [x] First EOF observation still propagates host Close error.
- [x] Repeated read after terminal Close returns false without another Close call.
- [x] Repeated readline after terminal Close returns empty/false without another Close call.
- [x] Normally closed-file operator matrix retains read=false.
- [x] CR lookahead preserves deferred EOF and then stable EOF on retry.
- [ ] Run focused and full Go tests; CI ignored.

## Status
Implementation and regression updates committed directly to main. Runtime validation pending.
