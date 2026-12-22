# Increment 2325 — Shared Flush with deferred non-EOF read error

## Goal
Verify shared writer Flush publication does not consume or discard a deferred reader error, and preserves queued pushback until the caller observes that error.

## Changes
- Add a focused subtest to the existing TestReadWriteFileSharedEndpointStateTransitions suite in object/object_test.go.
- Reader returns data and a non-EOF error together; the byte is pushed back before Flush.
- Flush publishes staged output, then returns the still-pending read error. Assert the pushback byte and original error remain queued, while UnreadByte eligibility is revoked.
- Assert Read order is pushback byte, deferred error, then newly published output.
- Retry Flush after error delivery and assert stable flushfile EOF ownership and cleared pushback.
- No production changes or new test files.

## Validation
- [x] Regression test added and statically reviewed against File.Flush and File.Read.
- [ ] Run focused shared ReadWrite tests, object package tests, and full Go suite locally.
- CI results are intentionally ignored per repository workflow.
