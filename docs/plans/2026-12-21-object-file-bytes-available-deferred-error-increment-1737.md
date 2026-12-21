# Increment 1737 — BytesAvailable with deferred non-EOF errors

## Scope
Make BytesAvailable consistent with Read ordering when a non-EOF read error is deferred and shared writes append more data.

## Findings and changes
- Read returns a deferred non-EOF error before consulting the underlying reader again.
- The previous BytesAvailable implementation could count bytes behind that error as immediately readable.
- Updated BytesAvailable to return 0 while the deferred non-EOF error is pending and no wrapper pushback byte exists.
- When pushback exists, reports exactly 1: Read can return that byte before delivering the deferred error, while underlying appended data remains blocked.
- Added regressions in TestReadWriteFileSharedEndpointStateTransitions for both states and for availability after the error is surfaced.
- Reused object/object_test.go; no new test file.

## Acceptance
- [x] No pushback + deferred non-EOF error reports 0 available bytes.
- [x] Shared appended bytes remain excluded until the deferred error is delivered.
- [x] Pushback + deferred error reports exactly 1 available byte.
- [x] After pushback and error consumption, appended data is counted and readable.
- [x] Reused existing shared endpoint test group.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Production fix and regression tests committed to main; local execution unavailable, hosted CI pending.
