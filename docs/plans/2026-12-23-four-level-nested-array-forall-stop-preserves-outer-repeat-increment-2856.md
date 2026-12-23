# Increment 2856 — Four-level nested Array Forall Stop preserves outer Repeat

## Goal
Verify that Stop from the first item of the innermost Array Forall unwinds four nested Array Forall scopes while the enclosing Repeat completes its current stopped result and continues its next iteration.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Work directly on `main`; ignore CI.

## Coverage
- Outer Repeat runs twice.
- Each iteration invokes four nested Array Forall levels.
- The innermost first element triggers Stop.
- Explicit `exec` invokes nested procedure objects.
- Assert exact operand sequence for both Repeat iterations, stopped true and continuation marker per iteration, execution stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] User confirms Increment 2855 full-suite test passes; mark VERIFIED / 100%.
- [x] Added the four-level nested Array Forall / outer Repeat regression to existing `vm/vm_test.go`.
- [x] No production code changed and no new test file created.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: implementation committed; runtime verification pending (about 90%).
