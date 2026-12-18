# Increment 489 — VM String putinterval access-mode failure atomicity

## Goal
Verify that `putinterval` rejects ExecuteOnly and NoAccess source/destination strings without consuming operands or mutating shared backing bytes.

## Scope
- Extend the existing `vm/vm_test.go`; do not create a new test file.
- Exercise ExecuteOnly and NoAccess as source access modes.
- Exercise ExecuteOnly and NoAccess as destination access modes.
- Observe destination storage through a pre-created ReadWrite alias so the test can inspect bytes even after destination access is restricted.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect String access semantics and VM operatorPutInterval.
- [x] Add table-driven source/destination access failure coverage.
- [x] Assert operand stack identity/order is preserved after failure.
- [x] Assert shared destination bytes remain unchanged.
- [x] Keep tests grouped in existing vm/vm_test.go.
- [x] Archive plan and update development log/status.
- [ ] Run gofmt, go test ./vm, and go test ./...; not executed locally.
- [ ] Inspect CI for the implementation commit and record actual result.

## Validation policy
Never claim tests passed without execution evidence. CI failures do not block continued independent development.

## CI follow-up
- Go CI Run #2223 for implementation commit 09fbdd66 failed.
- Runner Diagnostic #1837 also failed.
- Job detail/log inspection is required to establish the cause; no local test execution was performed, so no test pass is claimed.
