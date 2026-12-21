# Increment 1739 — Zero-length EOF and Flush recovery

## Scope
Exercise zero-length reads after EOF observation and the interaction between input Flush, wrapper pushback, deferred EOF, and later writes on a shared ReadWrite endpoint.

## Changes
- Added two subtests to TestReadWriteFileSharedEndpointStateTransitions in object/object_test.go.
- Verify Read(nil) does not alter an already-observed EOF state or BytesAvailable.
- Verify Flush discards wrapper pushback while preserving deferred EOF semantics.
- Verify a subsequent shared write clears stale EOF and makes appended data readable.
- No production change; reused the existing test file and shared endpoint helper.

## Acceptance
- [x] Zero-length Read at EOF returns (0, nil) without changing EOF availability.
- [x] Shared write after EOF restores availability and readable appended bytes.
- [x] Flush discards pushback and preserves deferred EOF.
- [x] Shared write after Flush recovers from deferred EOF.
- [x] Keep related tests in object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression coverage committed to main; local execution unavailable, hosted CI pending.
