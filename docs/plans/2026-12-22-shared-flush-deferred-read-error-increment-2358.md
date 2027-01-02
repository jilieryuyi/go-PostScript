# Increment 2358 — Shared Flush failure with deferred read error

## Goal
Exercise the interaction between a shared endpoint's publishing output Flush failure, wrapper pushback, and a previously deferred non-EOF read error.

## Scope
- Add one regression in the existing shared File Flush test group in `object/object_test.go`.
- Reuse `sharedFlushAppendStream`, which can publish staged bytes before returning a Flush error and can return data with a deferred read error.
- No production changes unless the test demonstrates a defect; no new test file.

## Acceptance
1. Read `a` with a deferred non-EOF error and push it back.
2. Stage `b`; the first Flush publishes `b` but returns its configured error.
3. Confirm pushback and deferred read error survive the failed publishing Flush.
4. Retry Flush: output flush succeeds, but input drain remains blocked by the deferred read error; UnreadByte eligibility is revoked without losing pushback.
5. Read in order: pushed-back `a`, deferred read error, published `b`.
6. A subsequent Flush drains to EOF and leaves the file open with stable EOF.

## Implementation
- Regression: `TestReadWriteFileSharedFlushFailurePreservesPushbackAndDeferredReadError`.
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
