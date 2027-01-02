# Increment 395 — VM Dictionary copy 自身别名与权限边界

## Goal
Lock down the dictionary `copy` operator when source and destination are the same dictionary object.

## Scope
- Add the regression matrix to the existing `vm/vm_test.go`; do not create another test file.
- Exercise self-copy under ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- ReadWrite self-copy must be a no-op that returns the same dictionary object.
- Non-writable self-copy must fail without consuming operands or mutating dictionary entries, length, or capacity.
- No production changes unless the regression exposes a concrete implementation defect.

## Checklist
- [x] Inspect the latest `main` implementation of `operatorCopy` and `Dictionary.CopyFrom`.
- [x] Extend the existing self-copy access-mode matrix with length/capacity invariants.
- [x] Assert successful result identity and exact no-op dictionary state.
- [x] Assert rejected self-copy preserves operands and dictionary state.
- [x] Update cumulative status and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not available through GitHub editing workflow.
- [x] Inspect push CI: Go CI run 50384750521 and Runner Diagnostic run 50384750255 failed with `steps=null`; no validation steps ran. Classified as CI/Runner infrastructure failure and non-blocking.

## Validation targets
- Four access modes are explicitly exercised.
- ReadWrite self-copy returns the original destination object and preserves entries, length, and capacity.
- ReadOnly, ExecuteOnly, and NoAccess self-copy fail atomically.
- No new test file is added; all VM dictionary operator tests remain in `vm/vm_test.go`.
