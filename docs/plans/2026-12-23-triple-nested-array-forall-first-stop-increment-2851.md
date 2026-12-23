# Increment 2851 — Triple-nested Array Forall first-element Stop unwinding

## Goal
Verify that a Stop raised by the first element of the innermost Array Forall unwinds the intermediate Array Forall and is caught at the outer callback boundary, while the outermost Array Forall resumes with its next element.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only change unless a concrete production defect is demonstrated.
- Ignore CI.

## Acceptance
- [x] Build three nested Array Forall levels, each with two elements.
- [x] Trigger Stop on the first element of the innermost Array Forall.
- [x] Verify the middle and inner loops are unwound and the outermost loop continues with its second element.
- [x] Assert exact operand stack contents and execution-stack/backing-slot/context cleanup.
- [ ] Wait for user confirmation of `go test ./... -count=1 -v -timeout 300s`; do not rerun preemptively.
- Status: implementation and static review complete; runtime verification pending (about 90%).
