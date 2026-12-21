# Increment 2045 — nested managed-array get alias semantics

## Scope
Audit and lock down scalar `get` behavior on nested array views created by the VM's `getinterval` operator, complementing Increment 2044's scalar `put` coverage.

## Work and acceptance
- [ ] Create nested managed views through VM `getinterval` and verify `get` uses an index relative to the innermost view.
- [ ] Verify reads resolve to the correct backing-array element and do not mutate either view or backing storage.
- [ ] Verify negative and end-of-view indices report the expected range error and preserve the complete operand stack.
- [ ] Verify ReadOnly views remain readable, while ExecuteOnly and NoAccess views reject reads atomically.
- [ ] Reuse the existing grouped array/operator tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused VM tests, full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI for the final source SHA; repair failures and continue subsequent work even if unrelated runs remain queued.

## Rationale
Increment 2044 established nested view-relative scalar writes. This increment checks the corresponding read path, including nested aliasing and access behavior, before expanding the audit to other composite operators.

## Status
Planned on `main` after Increment 2044. No implementation or test result is claimed yet.
