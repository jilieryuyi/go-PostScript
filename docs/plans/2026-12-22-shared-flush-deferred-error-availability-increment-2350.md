# Increment 2350 — Shared Flush deferred-error availability boundary

## Goal
Lock down the visibility boundary between wrapper pushback, a deferred non-EOF read error, and bytes published by a shared writer Flush.

## Scope
- Extend the existing `TestFileReadWriteSharedFlushDefersPublishedBytesBehindPendingReadError` in `object/object_test.go`.
- Keep related shared File tests together; do not add a new test file.
- Use a test-local wrapper implementing `Len()` so the existing fixture's readable buffer can be measured without changing other tests.

## Regression assertions
1. After output Flush publishes `new`, the deferred read error still blocks access to those bytes. With pushed-back `d`, `BytesAvailable()` is 1.
2. After reading `d`, the deferred error is still pending and `BytesAvailable()` is 0.
3. After the next Read delivers the original deferred error, the three published bytes become available and `BytesAvailable()` is 3.
4. After reading `new`, availability is 0 until the later input Flush drains EOF.
5. Preserve existing error identity, byte ordering, no-duplicate-publication, retry and open-file assertions.

## Implementation
- Test-only change in commit `c227d31610b803032e13318ff6f0f62ebb748005`.
- No production code changes and no new test file.

## Validation
- Static source review completed.
- Focused and full Go tests have not been executed in this environment; validation remains pending.
- CI results are intentionally ignored per project instruction.

## Progress
- Test implementation: complete.
- Documentation: complete.
- Runtime validation: pending.
- Overall: implementation complete, verification pending (80%).
