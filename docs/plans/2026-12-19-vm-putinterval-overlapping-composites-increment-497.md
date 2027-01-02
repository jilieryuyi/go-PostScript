# Increment 497 — putinterval overlapping composite storage

## Goal
Lock down snapshot semantics when source and destination Array/String objects share backing storage, including inline Array slices and managed composite views.

## Scope
- Managed Array overlapping views in both copy directions where practical.
- Inline Array Children overlapping slices sharing one backing slice.
- String overlapping Slice views sharing the same byte storage.
- Assert exact final backing contents and successful operand consumption.
- Keep all tests in vm/vm_test.go; no new test file.

## Checklist
- [x] Inspect Array/String Slice sharing behavior and putinterval source snapshot logic.
- [x] Add overlap tests for managed Array, inline Array, and String.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record observed outcome.

## CI follow-up
- Go CI Run `50411023776` and Runner Diagnostic Run `50411023860` both failed for test commit `f004ae75`.
- Both jobs returned `steps=null`; both log downloads returned `BlobNotFound`. The actual failure cause is unavailable.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no test pass is claimed.

## Validation policy
The operator currently snapshots source values/bytes before destination writes. Tests should prove that overlapping writes behave as if the source were copied before mutation. Do not claim local tests passed unless actually run.

## Test organization
Reuse vm/vm_test.go; do not create per-case test files.
