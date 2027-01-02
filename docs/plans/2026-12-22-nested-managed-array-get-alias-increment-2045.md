# Increment 2045 — nested managed-array get alias semantics

## Scope
Audit and lock down scalar `get` behavior on nested array views created by the VM's `getinterval` operator, complementing Increment 2044's scalar `put` coverage.

## Work and acceptance
- [x] Create nested managed views through VM `getinterval` and verify `get` uses an index relative to the innermost view.
- [x] Verify reads resolve to the correct backing-array element and do not mutate either view or backing storage.
- [x] Verify negative and end-of-view indices report an error and preserve the complete operand stack.
- [x] Verify ReadOnly views remain readable, while ExecuteOnly and NoAccess views reject reads atomically.
- [x] Reuse the existing grouped array/operator tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused VM tests, full Go tests, Race, configured Fuzz, Vet, and coverage (not executable through the available GitHub file-edit workflow).
- [ ] Inspect hosted CI for the final source SHA; the run is expected to queue; inspect and repair any reported failure.

## Rationale
Increment 2044 established nested view-relative scalar writes. This increment checks the corresponding read path, including nested aliasing and access behavior, before expanding the audit to other composite operators.

## Implementation
Added two grouped regression tests to `vm/vm_test.go` in commit `14328f23c00ae6b5a95c2af6a6f4dbd6913fa2ee`. The success case creates nested VM managed views, checks innermost-view-relative indexing, verifies ReadOnly access, and confirms backing storage is unchanged. Failure cases cover negative and end-of-view indices plus ExecuteOnly and NoAccess, asserting operand-stack and backing-store atomicity. No production change was needed.

## Status
Implementation and test authoring complete; runtime validation and hosted CI acceptance remain pending. No test pass is claimed.
