# Increment 2044 — nested managed-array view `put` aliasing

## Scope
Verify that scalar `put` addresses indices relative to nested managed-array interval views and that failures preserve both operands and backing storage.

## Work and acceptance
- [x] Create nested views through the VM `getinterval` operator and write using a view-relative index.
- [x] Verify the mutation is visible through an independent full-range alias and the nested view.
- [x] Verify negative and end-of-view indices fail atomically.
- [x] Verify ReadOnly, ExecuteOnly, and NoAccess nested views reject writes atomically.
- [x] Keep tests in `vm/vm_test.go`; no extra test file or production change.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for final source SHA.

## Findings
Managed-array `put` correctly applies an index relative to the view and mutates shared backing storage. Bounds and access failures leave the operand stack and backing array unchanged. Existing `putinterval` overlap/snapshot tests already cover bulk alias writes, so this increment adds only the missing scalar nested-view case.

## Status
Tests committed directly to `main` in `e44ef38810cd757476239e88cbc451021ddaa90c`. Runtime validation has not been executed in this workflow; no test pass is claimed.
