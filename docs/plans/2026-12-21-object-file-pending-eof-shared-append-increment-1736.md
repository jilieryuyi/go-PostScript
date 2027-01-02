# Increment 1736 — Deferred errors with shared append

## Scope
Audit deferred read-error state when writing to the same ReadWrite endpoint, distinguishing recoverable EOF from non-EOF errors.

## Changes
- Reused the existing sharedEOFAppendStream EOF recovery coverage in TestReadWriteFileSharedEndpointStateTransitions; did not duplicate that scenario.
- Added sharedDeferredErrorStream and a regression in the same existing test group.
- Verifies a data+non-EOF-error read defers the error, a shared append does not erase it, the next Read reports the original error, and a subsequent Read returns appended data.
- No production change and no new test file.

## Acceptance
- [x] Existing shared EOF recovery coverage was audited and reused.
- [x] Non-EOF deferred error survives a subsequent shared write.
- [x] Deferred error is delivered before newly appended data.
- [x] Appended data remains readable after the deferred error is surfaced.
- [x] Reuse object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression committed to main; formatting, execution, and CI validation pending.
