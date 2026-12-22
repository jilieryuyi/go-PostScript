# Increment 2360 — Partial shared Flush retries with deferred read errors

## Goal
Cover the combination of partial output publication across repeated failing shared Flush calls and a pending non-EOF read error with wrapper pushback.

## Scope
- Add one regression beside the existing shared Flush/deferred-error tests in `object/object_test.go`.
- Reuse `sharedFlushAppendAvailabilityStream` and its existing append/partial-flush behavior.
- No new test file; no production change unless the regression demonstrates a defect.

## Acceptance
1. Read `old` with a deferred non-EOF error and push back the final byte.
2. Stage `new`; successive failing Flush calls publish only `n`, then `e`, retaining the exact staged suffix.
3. Preserve pushback and the original deferred error across both partial publication failures.
4. Deliver input in order: pushed-back `d`, deferred error, then published prefix `ne`.
5. A final successful Flush publishes/drains `w`; verify the endpoint's consumed bytes are exactly `oldnew`, with no duplication or loss, and stable EOF.

## Implementation
- Added `TestReadWriteFileSharedPartialFlushRetriesPreserveDeferredReadErrorOrder`.
- Reuses existing helper; no production changes or new test files.

## Validation
- Static source review: complete.
- Go test execution: pending; not run in this GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Plan and regression implementation: complete.
- Runtime validation: pending.
- Overall: 80%.
