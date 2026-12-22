# Increment 2324 — Shared Flush EOF ownership across publish failure and retry

## Goal
Verify that a shared writer Flush which publishes bytes and then fails invalidates stale EOF ownership, while a later successful retry records the new flushfile EOF owner.

## Changes
- Extend the existing TestReadWriteFileSharedFlushFailureAfterPublishPreservesPushbackForRetry in object/object_test.go.
- Mark the original data-bearing EOF as owned by readstring before Flush.
- Assert a publishing Flush error clears observedDataEOF, flushEOF, DataEOFOrigin, and WasFlushedToEOF while preserving pushback.
- Assert a successful retry drains the now-published input and records flushfile as the new EOF owner.
- No new test file and no production change.

## Validation
- [x] Regression assertions added and statically reviewed against File.Flush.
- [ ] Run focused shared Flush tests, object package tests, and full Go suite locally.
- CI results are intentionally ignored per repository workflow.
