# Increment 2870 — Third-element Stop preserves enclosing procedure continuation

## Goal
Verify that Stop raised by the third element of the innermost Array Forall unwinds nested scopes while the enclosing procedure continues with its trailing operators.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2869 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Execute a four-level nested Array Forall sequence inside an enclosing procedure.
- Innermost source is `[11, 22, 33, 44]`; consume 11 and 22, trigger Stop on 33, and skip 44.
- Verify the enclosing procedure continues with trailing sentinel 919 after stopped handling completes.
- Assert exact operand ordering, sentinel execution, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Inspected existing third-element nested Stop and enclosing-procedure continuation coverage.
- [x] Added `TestStopOnThirdElementInsideFourLevelNestedArrayForallPreservesEnclosingProcedureContinuation` to existing `vm/vm_test.go`.
- [x] Reused the established nested fixture and verified the third-element Stop and outer continuation expectations in the test assertions.
- [x] Added trailing sentinel 919 and exact operand/cleanup assertions.
- [x] Reuse existing test file; no production changes or new test files; CI ignored.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
