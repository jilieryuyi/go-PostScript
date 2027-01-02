# Increment 2047 — nested managed-string view put semantics

## Scope
Cover scalar `put` through nested byte-string interval views, complementing Increment 2046's nested string `get` coverage.

## Work and acceptance
- [x] Create nested string views through VM `getinterval`; verify view-relative `put` updates only the corresponding source byte.
- [x] Verify negative and end-of-view indices fail atomically.
- [x] Verify ReadOnly, ExecuteOnly, and NoAccess views reject writes without changing operands or source bytes.
- [x] Group coverage in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures without halting later increments.

## Rationale
Nested string slices share byte storage but maintain their own access attributes. Scalar writes therefore need explicit alias and permission regression coverage.

## Implementation
Added two grouped regression tests in `vm/vm_test.go` in commit `a814386a3b9bd3bf2fbe4984981b5f11e739572f`. The success test constructs both intervals through VM `getinterval` and verifies a nested view-relative byte write updates only the corresponding source byte. Failure cases cover negative/end bounds and ReadOnly/ExecuteOnly/NoAccess while asserting stack and source-byte atomicity. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
