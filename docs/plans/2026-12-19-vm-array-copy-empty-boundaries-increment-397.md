# Increment 397 — VM Array copy 空数组与零长度区间边界

## Goal
Lock down array `copy` behavior for empty arrays, zero-length interval views, and copies ending exactly at array boundaries.

## Scope
- Extend the existing array-copy test in `vm/vm_test.go`; do not add another test file.
- Cover empty source to empty destination and empty source to non-empty destination.
- Cover zero-length source/destination views at the end boundary.
- Cover a non-empty copy whose source and destination ranges both end exactly at their backing-array lengths.
- Assert destination identity, operand-stack result shape, and unchanged backing contents for no-op cases.
- No production changes unless a concrete defect is found.

## Checklist
- [x] Inspect existing array-copy tests and interval-view semantics.
- [x] Extend the existing array-copy test with empty/zero-length/boundary cases.
- [x] Assert successful no-op copies return the original destination.
- [x] Assert exact-boundary copies update only the intended destination range.
- [x] Update plan, cumulative status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution status.
- [x] Inspect push CI: Go CI run 50385270906 and Runner Diagnostic run 50385270967 failed with `steps=null`; no validation steps ran. Classified as CI/Runner infrastructure failure and non-blocking.

## Validation targets
- Empty source to empty destination succeeds without mutation.
- Empty source to non-empty destination succeeds without mutation.
- Empty interval `[n:n]` at the end of storage is valid.
- Source/destination slices ending exactly at backing length copy successfully.
- No additional test file.
