# Increment 2852 — Four-level nested Array Forall first-element Stop unwinding

## Goal
Verify that a Stop raised by the first element of the innermost Array Forall unwinds three nested callback scopes and is caught by the outermost Array Forall body, which must continue with its next element.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only change unless a concrete production defect is demonstrated.
- Ignore CI.

## Correction
The level3 and level2 procedure literals are now explicitly invoked with `exec`; previously they were only pushed onto the operand stack, so the test did not enter the intended nested Forall/Stop path.

## Acceptance
- [x] Build four nested Array Forall levels, each with two elements.
- [x] Trigger Stop on the first element of the innermost Array Forall.
- [x] Verify the three inner loops unwind and the outermost loop processes both elements.
- [x] Assert the retained active values, stopped=true, continuation marker 97, and exact operand stack contents.
- [x] Assert execution stack, backing slots, and context execution stack are cleaned up.
- [x] Corrected both nested procedure bodies to invoke their procedure objects with `exec`.
- [x] User confirmed the corrected full `go test ./... -count=1 -v -timeout 300s` suite passed; Increment 2852 is VERIFIED / 100%.
- [x] No test rerun; CI ignored.
- Status: VERIFIED / 100%.
