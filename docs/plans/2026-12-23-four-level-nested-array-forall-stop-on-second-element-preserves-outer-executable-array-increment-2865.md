# Increment 2865 — Second-element Stop preserves four-level outer executable-array continuation

## Goal
Verify that a Stop raised by the second element of the innermost Array Forall unwinds nested Forall scopes while the enclosing executable-array program resumes at its next operator.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; do not add a test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2864 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Execute a program whose outer executable array contains the four-level nested Array Forall and subsequent continuation operators.
- The innermost Forall processes 11, triggers Stop on 22, and does not process 33.
- Ensure `stopped` reports the interruption and the enclosing executable array resumes with a distinct sentinel operation after the nested procedure.
- Assert exact operand order, sentinel execution, stopped result, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [ ] Inspect existing executable-array continuation tests and choose a non-overlapping sentinel scenario.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review exact stack and continuation assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
