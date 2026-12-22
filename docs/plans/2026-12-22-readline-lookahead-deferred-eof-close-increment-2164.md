# Increment 2164 — readline CR lookahead defers EOF close

## Problem
The current test suite contained contradictory expectations. The established ownership regression requires a bare-CR lookahead to leave the caller-owned file open, while a separate lookahead recovery test expected the same first readline call to close the file and return a host Close error.

## Change
- Preserve the non-closing CR lookahead policy.
- Rewrite the conflicting regression to assert that the first readline on `\r` returns an empty line / true and leaves the file open.
- The next readline performs an actual stream read, observes the deferred EOF, closes the file, and propagates the host Close error.
- A further retry reports `file is closed` without invoking the underlying closer again.
- Keep all coverage in `vm/vm_test.go`; no new test file.

## Existing report reconciliation
- The reported `TestTokenThenStringReadersPropagateDeferredEOFCloseErrorAtomically` is not present on current main; it was replaced by `TestTokenThenStringReadersPreserveDeferredEOFWithoutClosingFile`, which asserts caller ownership.
- Current `TestTokenThenReadPropagatesDeferredEOFCloseErrorAtomically` already asserts that a retry after failed EOF Close returns a closed-file error. Production `operatorRead` propagates non-EOF errors from `readStreamByte`.

## Acceptance
- [x] Keep CR lookahead non-closing.
- [x] Verify the subsequent actual read owns EOF close and error propagation.
- [x] Verify closed-file retry is rejected and Close remains exactly once.
- [ ] Run focused and full Go tests on synchronized main; CI ignored.

## Status
Test correction committed directly to main. Runtime validation pending.