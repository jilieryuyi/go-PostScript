# Increment 2057 — nested getinterval access parity

## Scope
Compare nested VM `getinterval` behavior for managed arrays and strings, especially inherited ReadOnly permissions and backing-alias visibility.

## Work and acceptance
- [x] ReadOnly array nested intervals remain ReadOnly and readable.
- [x] ReadOnly string nested intervals remain ReadOnly and readable.
- [x] Nested intervals inherit restrictions from their parent; attempted writes are rejected and backing aliases remain unchanged.
- [x] ExecuteOnly/NoAccess parents reject nested interval creation without consuming operands for both composite types.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Managed arrays and strings have separate slice implementations. A paired VM-level regression protects parity in access inheritance, readability, and failure atomicity.

## Implementation
Added two grouped VM regression tests to `vm/vm_test.go` in commit `b554d05b8981811f9dcecfe6fc562187f48fa8b7`. Tests cover nested ReadOnly interval creation and reads for arrays and strings, rejected writes with unchanged backing values, and ExecuteOnly/NoAccess failure atomicity for both composite types. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
