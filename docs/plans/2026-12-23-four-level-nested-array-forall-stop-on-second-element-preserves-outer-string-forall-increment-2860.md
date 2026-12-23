# Increment 2860 — Second-element Stop preserves four-level outer String Forall continuation

## Goal
Verify that when the innermost Array Forall discards its first element and Stop fires on its second element, all four nested Array Forall scopes unwind while the enclosing String Forall resumes at its next character.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Work directly on `main`; ignore CI.

## Coverage
- Four nested Array Forall levels execute under an outer String Forall over `XY`.
- Innermost Array Forall processes and discards 11, triggers Stop on 22, and has a later element 33 that must not be processed in that interrupted iteration.
- The outer String Forall resumes for character Y.
- Assert exact operand sequence, stopped result, continuation marker, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] User confirms full suite passes after Increment 2858 cleanup correction; mark Increment 2858 VERIFIED / 100%.
- [x] User confirms full suite passes with Increment 2859 second-element outermost Array Forall regression; mark Increment 2859 VERIFIED / 100%.
- [x] Reviewed first-element String Forall coverage; added the distinct second-element Stop position.
- [x] Added `TestStopOnSecondElementInsideFourLevelNestedArrayForallPreservesOuterStringForallContinuation` to existing `vm/vm_test.go`.
- [x] No production code changed and no new test file created.
- [x] User confirms full `go test ./... -count=1 -v -timeout 300s` passes; runtime verification accepted.
- Status: VERIFIED / 100%. No test rerun performed.
