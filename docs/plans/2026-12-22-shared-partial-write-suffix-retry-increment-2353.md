# Increment 2353 — Retry only the unwritten suffix after a partial shared write

## Goal
Verify recovery after a partial write on a shared ReadWrite endpoint when a deferred non-EOF read error and wrapper pushback are also present.

## Scope
- Extend the existing `sharedPartialWriteErrorStream` fixture with opt-in one-shot write-error behavior.
- Add a regression in the existing `object/object_test.go` shared File test group.
- Do not add test files or modify production behavior without a demonstrated defect.

## Acceptance
1. Reader returns `a` with a deferred non-EOF error; the caller pushes `a` back.
2. `Write("bc")` commits only `b` and returns the configured write error.
3. The caller reads pushed-back `a`, then receives the original deferred read error.
4. The caller retries only the unwritten suffix with `Write("c")`.
5. The shared endpoint exposes exactly `bc`, not `bbc`; BytesAvailable reports two committed bytes, the endpoint buffer empties after reading, and EOF follows.

## Implementation
- Added opt-in one-shot write-error behavior to `sharedPartialWriteErrorStream`; existing fixture uses are unchanged by default.
- Added `TestReadWriteFileRetriesOnlyUnwrittenSuffixAfterDeferredReadError` in `object/object_test.go`.
- Test commit: `7a4db8db4a11651c8adbd42e5f5ee959078b7d9a`.
- No production code changes and no new test file.

## Validation
- Source-level review completed.
- Focused and full Go tests have not been run in this environment; runtime validation remains pending.
- CI results intentionally ignored per project instruction.

## Progress
- Regression implementation: complete.
- Documentation: complete.
- Runtime validation: pending.
- Overall: implementation complete, verification pending (80%).
