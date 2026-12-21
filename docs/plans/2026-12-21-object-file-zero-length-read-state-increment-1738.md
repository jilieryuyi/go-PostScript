# Increment 1738 — Zero-length Read state preservation

## Scope
Verify zero-length reads do not consume or mutate shared ReadWrite wrapper state, especially pending pushback and deferred non-EOF errors.

## Changes
- Added a subtest to TestReadWriteFileSharedEndpointStateTransitions in object/object_test.go.
- Reads data accompanied by a deferred non-EOF error, pushes the byte back, and performs a zero-length Read.
- Verifies pushback remains available, then verifies a zero-length Read does not consume the deferred error after pushback is consumed.
- Verifies BytesAvailable remains consistent before and after error delivery and recovers after a subsequent shared append.
- No production change and no new test file.

## Acceptance
- [x] Zero-length Read with pushback returns (0, nil) and preserves the byte.
- [x] Zero-length Read with deferred error returns (0, nil) and preserves the error.
- [x] BytesAvailable reflects pushback/error precedence.
- [x] Shared append is readable after deferred error delivery.
- [x] Reuse existing shared endpoint test group.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; local execution unavailable, hosted CI pending.
