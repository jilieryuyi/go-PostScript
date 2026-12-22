# Increment 2355 — Repeated short shared writes preserve write-error retry state

## Goal
Extend the shared ReadWrite endpoint regression matrix to cover a partial write that returns a real writer error, followed by repeated retries of only the unwritten suffix while wrapper pushback and a deferred non-EOF read error are outstanding.

## Scope
- Keep the regression beside the existing shared File tests in `object/object_test.go`.
- Reuse `sharedPartialWriteErrorStream` and its one-shot write-error behavior.
- Build on Increment 2353's single suffix retry and Increment 2354's repeated short-write ordering coverage.
- Do not add a new test file or change production code unless the new regression demonstrates a concrete defect.

## Acceptance
1. Read `a` with a deferred non-EOF read error and push `a` back.
2. Write `bcde`; the stream commits only `b` and returns its configured write error.
3. Retry the exact unwritten suffix `cde`, then `de`, then `e`; each call commits only its first byte, with `io.ErrShortWrite` on incomplete writes and success on the final byte.
4. After every write attempt, verify the pushed-back `a` and original deferred read error remain intact.
5. Verify pushback is read before the deferred read error, and the deferred error is delivered before the committed output becomes readable.
6. Verify the final output is exactly `bcde`, with no duplicated or skipped bytes, and EOF follows after the output is consumed.

## Implementation
- Planned regression: `TestReadWriteFileRepeatedShortSharedWritesPreserveWriteErrorRetryState` in `object/object_test.go`.
- No production changes are authorized absent a demonstrated failing invariant.
- No new test file.

## Validation
- Source-level review of the adjacent Increment 2353–2354 tests completed.
- Focused and full Go tests: pending.
- CI results intentionally ignored per project instruction.

## Progress
- Plan: complete.
- Regression implementation: complete in `object/object_test.go`.
- Source review: complete; the fixture's one-shot writer error is followed by one-byte short writes on exact suffixes.
- Runtime validation: pending (focused and full Go tests not run in this GitHub-only execution).
- Overall: implementation and documentation complete; verification pending (80%).
