# Increment 2864 — Second-element Stop preserves four-level outer Loop continuation

## Goal
Verify that Stop on the second element of the innermost Array Forall unwinds four nested Array Forall scopes without terminating or corrupting the enclosing PostScript `loop` continuation.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; do not create a new test file.
- Test-only unless a concrete production defect is demonstrated.
- Keep Increment 2863's full-suite verification pending until the user supplies a result from a run that includes its committed test.

## Coverage
- Run an outer Loop with a bounded counter and two observable iterations.
- Each iteration enters four nested Array Forall levels.
- The innermost Forall discards 11, triggers Stop on 22, and leaves 33 unprocessed.
- Verify `stopped` catches the interruption and the outer Loop resumes and terminates normally.
- Assert final counter/iteration evidence, exact operand order, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [ ] Review existing first-element outer-Loop regression and choose a non-overlapping second-element scenario.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review expected loop termination and cleanup assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
