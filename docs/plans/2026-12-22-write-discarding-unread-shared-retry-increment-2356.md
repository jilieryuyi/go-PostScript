# Increment 2356 — WriteDiscardingUnread preserves deferred read errors across shared write retries

## Goal
Cover repeated short-write retries through `WriteDiscardingUnread` when the shared ReadWrite endpoint has both wrapper pushback and a deferred non-EOF read error.

## Scope
- Add the regression beside the existing shared File tests in `object/object_test.go`.
- Reuse `sharedPartialWriteErrorStream` and its one-shot writer error.
- Confirm the stream operator's explicit discard policy without weakening deferred read-error delivery.
- No production changes unless the regression exposes a concrete defect; no new test file.

## Acceptance
1. Read and push back `a` while retaining a deferred non-EOF read error.
2. First `WriteDiscardingUnread("bcde")` commits `b` and returns the configured write error.
3. Retry only `cde`, `de`, and `e`, verifying one-byte commits and expected short-write results.
4. Once output commits, wrapper pushback is discarded, but the deferred read error remains pending through every retry.
5. The deferred read error is delivered before the committed output; final output is exactly `bcde`, followed by EOF.

## Implementation
- Regression: `TestReadWriteFileDiscardingUnreadRetriesSharedWriteErrorBeforeDeferredReadError` in `object/object_test.go`.
- No new test file.

## Validation
- Source review: complete.
- Focused and full Go tests: pending; not executable in the current GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Plan: complete.
- Regression implementation: complete.
- Runtime validation: pending.
- Overall: 80%.
