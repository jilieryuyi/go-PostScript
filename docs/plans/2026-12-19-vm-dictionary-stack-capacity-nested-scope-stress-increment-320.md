# Increment 320 — Dictionary stack capacity and nested-scope stress

## Goal
Exercise dictionary-stack behavior at exact configured capacity across mixed and repeated dictionary references, failed begin, end-based slot reuse, full clear, and a second scope cycle.

## Audit
- Existing tests cover capacity 2 boundaries, a full-stack begin failure, repeated same-dictionary scopes, and rollback after end/cleardictstack.
- Missing focused integration coverage: a permanent base plus several mixed/repeated temporary dictionaries filling a larger capacity, followed by overflow, slot reuse, and repeated clear/refill cycles while checking lookup shadowing after each transition.

## Scope
- Extend existing `vm/vm_test.go`; do not create a new test file.
- Use a small fixed capacity with permanent dictionaries and a deliberately mixed sequence such as A, B, A, C.
- Verify exact-capacity behavior, overflow operand preservation, end freeing a slot, and successful reuse.
- Verify Current/Find/Lookup after the top scope changes, after cleardictstack, and after refilling to capacity.
- No production changes unless a real defect is demonstrated.

## Checklist
- [x] Audit existing dictionary capacity, repeated-scope, and rollback tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestDictionaryStackMixedScopesAtCapacityReuseAndClearCycles` to existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM test, and `go test ./...`; not executed in this session, so runtime validation remains unverified.
- [x] Inspect initial CI status for test commit `875e75d67d1d29b7168b572a95a7d38239148231`; both test and Go validation checks entered queued state.
- [ ] Update development plan, status, and log.

## Validation
Assert stack identities/order, exact capacity, operand preservation on overflow, slot reuse after end, Current/Find/Lookup shadow resolution, and nil backing slots after clear.
