# Increment 2851 — Triple-nested Array Forall first-element Stop unwinding

## Goal
Verify that a Stop raised by the first element of the innermost Array Forall unwinds the intermediate Array Forall and is caught at the outer callback boundary, while the outermost Array Forall resumes with its next element.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only change unless a concrete production defect is demonstrated.
- Ignore CI.

## Correction
The nested procedure literal is not invoked automatically by the VM. The middle Forall body now explicitly executes the inner procedure with `exec`, so the regression genuinely reaches the innermost `stop`.

## Acceptance
- [x] Build three nested Array Forall levels, each with two elements.
- [x] Trigger Stop on the first element of the innermost Array Forall.
- [x] Verify the middle and inner loops are unwound and the outermost loop continues with its second element.
- [x] Assert exact operand stack contents and execution-stack/backing-slot/context cleanup.
- [x] 用户确认全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；Increment 2851 验收 VERIFIED / 100%，不重复运行。
- [x] CI 忽略。
- 完成度：100%。
- Status: VERIFIED / 100%; user confirmed the corrected full Go test suite passed. No rerun performed.
