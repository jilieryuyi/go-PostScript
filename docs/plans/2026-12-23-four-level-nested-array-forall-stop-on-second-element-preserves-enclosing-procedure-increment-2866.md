# Increment 2866 — Second-element Stop preserves four-level enclosing procedure continuation

## Goal
Verify that Stop raised by the second element of the innermost Array Forall does not discard the remaining operators in the enclosing procedure after the nested Forall returns.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2865 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Use a named or directly invoked enclosing procedure containing the four-level nested Array Forall.
- The innermost Forall consumes 11, triggers Stop on 22, and leaves 33 unprocessed.
- After the nested Forall, the enclosing procedure must run a distinct sentinel operation and return normally.
- Assert exact operand order, sentinel execution, stopped result, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [ ] Inspect existing procedure invocation and continuation tests.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review exact operand and cleanup assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
