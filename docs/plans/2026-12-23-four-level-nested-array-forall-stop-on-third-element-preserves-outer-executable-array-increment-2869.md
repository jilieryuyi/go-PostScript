# Increment 2869 — Third-element Stop preserves outer executable-array continuation

## Goal
Verify that Stop raised by the third element of the innermost Array Forall unwinds nested scopes while the enclosing executable Array continues with its trailing operators.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2868 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Wrap the four-level nested Array Forall and a trailing sentinel in an executable Array.
- Innermost source is `[11, 22, 33, 44]`; consume 11 and 22, trigger Stop on 33, and skip 44.
- Verify the enclosing executable Array executes its trailing sentinel after stopped handling completes.
- Assert exact operand ordering, sentinel execution, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Inspected existing four-level nested Stop coverage and adapted the established executable-array continuation scenario.
- [x] Added `TestStopOnThirdElementInsideFourLevelNestedArrayForallPreservesOuterExecutableArrayContinuation` to existing `vm/vm_test.go`.
- [x] Changed the innermost callback to trigger Stop on 33; verified 11 and 22 are consumed, 44 is skipped, and both outer Forall iterations preserve their expected results.
- [x] Wrapped the complete sequence in an executable Array and asserted its trailing sentinel 909 executes after Stop handling.
- [x] Asserted exact operand order, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
