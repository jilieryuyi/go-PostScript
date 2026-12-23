# Increment 2864 — Second-element Stop preserves four-level outer Loop continuation

## Goal
Verify that Stop on the second element of the innermost Array Forall unwinds four nested Array Forall scopes without terminating or corrupting the enclosing PostScript `loop` continuation.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; do not create a new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2863 full-suite verification was subsequently supplied by the user and is recorded as VERIFIED / 100%.

## Coverage
- Run an outer Loop with a bounded counter and two observable iterations.
- Each iteration enters four nested Array Forall levels.
- The innermost Forall discards 11, triggers Stop on 22, and leaves 33 unprocessed.
- Verify `stopped` catches the interruption and the outer Loop resumes and terminates normally.
- Assert final counter/iteration evidence, exact operand order, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Reviewed existing first-element outer-Loop regression and reused its bounded two-iteration Loop structure.
- [x] Added `TestStopOnSecondElementInsideFourLevelNestedArrayForallPreservesOuterLoopContinuation` to existing `vm/vm_test.go`.
- [x] Innermost Forall consumes 11, triggers Stop on 22, and leaves 33 unprocessed; the outer Loop resumes, increments its counter, and exits after two iterations.
- [x] Asserts final counter, execution-stack cleanup, zeroed backing slots, and nil context execution stack.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
