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
- [ ] Inspect existing third-element nested Stop tests and adapt the executable-array continuation scenario.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review exact stack and cleanup assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
