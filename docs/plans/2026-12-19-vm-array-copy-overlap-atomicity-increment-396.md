# Increment 396 — VM Array copy 重叠区间与权限失败原子性

## Goal
Verify PostScript array `copy` behaves correctly for overlapping interval views and rejects unreadable/unwritable arrays without mutation.

## Scope
- Add coverage to the existing `vm/vm_test.go`; do not create a test file.
- Cover forward-overlapping and backward-overlapping copies between views sharing one backing array.
- Verify source values are snapshotted before destination writes (memmove-like semantics).
- Cover readable ReadOnly source to writable destination success.
- Cover ExecuteOnly source and ReadOnly destination rejection; failures preserve operands and destination contents.
- No production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect `operatorCopy`, `runtimeArray`, and `object.Array.Slice/Values/Put`.
- [x] Add overlap and permission failure cases to `vm/vm_test.go`.
- [x] Assert exact backing-array contents for both overlap directions.
- [x] Assert copy returns the original destination view on success.
- [x] Assert rejected copies preserve operands and destination contents.
- [x] Update cumulative status, development log, and this increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution status.
- [x] Inspect push CI: Go CI run 50385061492 and Runner Diagnostic run 50385061497 failed with `steps=null`; no validation steps ran. Classified as CI/Runner infrastructure failure and non-blocking.

## Validation targets
- Forward overlap: [1,2,3,4,5] copied from [0:4] to [1:5] becomes [1,1,2,3,4].
- Backward overlap: [1,2,3,4,5] copied from [1:5] to [0:4] becomes [2,3,4,5,5].
- ReadOnly source is accepted; ExecuteOnly source is rejected.
- ReadOnly destination is rejected atomically.
- No additional test file; all VM tests remain grouped in `vm/vm_test.go`.
