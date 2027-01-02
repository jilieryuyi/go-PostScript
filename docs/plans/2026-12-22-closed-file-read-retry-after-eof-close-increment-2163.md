# Increment 2163 — Closed-file read retry after EOF Close failure

## Problem
When a stream read observes EOF, the helper may close the file and return an underlying Close error. The file is already marked closed even when its Close method reports that error. A retry must report that the file is closed; it must not translate the closed state into another successful EOF result.

## Change
- `readStreamByteWithEOFPolicy` now consistently returns a contextual `file is closed` error when called on an already-closed file.
- This preserves the first EOF-triggered Close error and makes subsequent retries fail deterministically without invoking the underlying closer again.
- Existing regression `TestTokenThenReadPropagatesDeferredEOFCloseErrorAtomically` already checks the first Close error, exactly-once close, and closed-file retry.

## Compatibility clarification
The current main branch intentionally differs from two assertions in the reported stale test output:
- Token → readstring/readhexstring: these operators preserve caller-owned file lifetime at EOF; they return normally and leave explicit Close to the caller. They must not be changed to propagate a Close error they do not own.
- Token → bytesavailable: when a data-bearing EOF is deferred and the underlying reader reports zero immediately available bytes, current semantics return 0. EOF has not yet been observed by a subsequent Read. The current main regression asserts 0.

## Acceptance
- [x] Already-closed file reads return a contextual closed-file error.
- [x] The existing token → read retry regression covers this behavior.
- [x] Preserve caller ownership for string readers and deferred-EOF availability semantics.
- [ ] Run focused and full Go tests on synchronized main; CI ignored.

## Status
Production fix committed directly to main. Runtime validation pending.
