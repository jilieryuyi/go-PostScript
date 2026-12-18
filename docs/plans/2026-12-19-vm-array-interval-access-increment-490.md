# Increment 490 — VM Array interval views and putinterval access atomicity

## Goal
Strengthen managed Array interval behavior coverage: nested views must share backing storage while retaining the access snapshot captured at creation, and putinterval access failures must be atomic.

## Scope
- Add tests to existing vm/vm_test.go only.
- Verify nested Array.Slice views compose offsets and share storage.
- Restrict an outer view after creating a nested view; confirm the nested view retains its original access mode and writes through to aliases.
- Exercise ExecuteOnly and NoAccess source/destination arrays in putinterval.
- Verify failed operations preserve operand order/identity and destination contents through a pre-created observer view.
- No production changes unless tests expose a concrete defect.

## Checklist
- [x] Inspect Array and VM interval operator behavior.
- [x] Add nested managed-array view/access snapshot coverage.
- [x] Add putinterval source/destination permission failure matrix.
- [x] Assert failure atomicity for stack and backing values.
- [x] Keep tests grouped in vm/vm_test.go; no new test file.
- [ ] Run gofmt, go test ./vm, go test ./...; not executed locally.
- [ ] Inspect CI and record outcome.

## Validation policy
CI failures do not block independent development. Do not claim test success without execution evidence.

## CI follow-up
- Go CI Run #2224 for implementation commit 1e923515 failed.
- Runner Diagnostic #1838 also failed.
- Local gofmt and Go test commands were not executed. No passing test result is claimed and no root cause is inferred.
