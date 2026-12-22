# Increment 2357 — Zero-progress WriteDiscardingUnread retry state

## Goal
Verify the boundary between a failed zero-progress discard write and a later retry that commits bytes on a shared ReadWrite endpoint while a pushed-back byte and deferred non-EOF read error are pending.

## Scope
- Add one focused regression beside the existing WriteDiscardingUnread tests in `object/object_test.go`.
- Reuse `sharedWriteCountStream`; mutate its configured write count between attempts to model retry progress.
- No production changes absent a demonstrated defect; no new test file.

## Acceptance
1. Read `a` with a deferred non-EOF error and push it back.
2. A zero-byte write returning a real error preserves both pushback and deferred error.
3. A later partial write commits `X`, returns `io.ErrShortWrite`, discards pushback, and retains the deferred error.
4. Retry only `Y`; the deferred error remains pending.
5. Deliver the deferred error before reading exactly `XY`, followed by EOF.

## Implementation
- Regression: `TestFileWriteDiscardingUnreadZeroProgressRetryPreservesDeferredReadError`.
- Reuses existing helper and test file; no production changes.

## Validation
- Source review: complete.
- Focused and full Go tests: pending; not run in this GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Plan: complete.
- Regression implementation: complete.
- Runtime validation: pending.
- Overall: 80%.
