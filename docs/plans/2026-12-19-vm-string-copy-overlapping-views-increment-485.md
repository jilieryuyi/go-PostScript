# Increment 485 — Overlapping String views in VM copy

## Goal
Lock down PostScript string `copy` behavior when source and destination are overlapping views over the same backing bytes.

## Scope
- Extend the existing `vm/vm_test.go`; do not create a new test file.
- Cover both forward and backward overlap directions.
- Use a ReadOnly source view and a writable destination sibling view.
- Verify the operator uses source-snapshot semantics, preserves backing bytes outside the destination, and leaves only the original destination operand on the stack.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect `operatorCopy` string handling and existing VM copy tests.
- [x] Confirm implementation obtains detached source bytes before writing destination.
- [x] Archive this incremental plan.
- [x] Add grouped forward/backward overlap regression cases to `vm/vm_test.go`.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; execution remains unverified through the current GitHub connection.
- [x] Inspect CI for the new commit and record its actual conclusion.
- CI Run #2217 and Runner Diagnostic #1831 both completed with failure; the job API exposes no steps or logs, so the failure cause cannot be attributed to the new test.

## Test organization
Keep string-copy coverage in the existing VM module test file alongside array and dictionary copy operator tests.

## Validation policy
Do not mark tests as passed unless they have actually run. CI failures are recorded independently and do not block unrelated implementation work.
