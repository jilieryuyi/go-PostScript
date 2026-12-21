# Increment 2058 — nested getinterval invalid-bound atomicity

## Scope
Lock down matching invalid-range behavior for nested managed-array and managed-string views.

## Work and acceptance
- [x] Negative start is rejected for nested array and string intervals without consuming operands.
- [x] Negative count is rejected for both composite types without consuming operands.
- [x] Start/count extending beyond the nested view is rejected without exposing or modifying adjacent backing data.
- [x] Exact end-boundary interval remains accepted for both composite types.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Nested views must validate offsets against their visible length rather than the backing allocation. Paired array/string tests ensure identical boundary and stack-atomicity behavior.

## Implementation
Added one grouped table-driven VM regression test to `vm/vm_test.go` in commit `861e64df9d072de3fed4a3554705f2a80c0941a6`. It covers negative starts/counts, ranges extending beyond nested array/string view boundaries, unchanged operands/backing values on failure, and accepted empty intervals at the exact end boundary. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
