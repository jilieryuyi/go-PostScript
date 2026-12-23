# Increment 2868 — Second-element Stop preserves four-level outer Array Forall continuation

## Goal
Verify that Stop raised by the second element of the innermost Array Forall unwinds its nested scopes while an enclosing Array Forall continues with its next source element.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2867 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Use an outer Array Forall whose callback invokes the four-level nested Array Forall sequence.
- The innermost Forall consumes 11, triggers Stop on 22, and leaves 33 unprocessed.
- Verify that the outer Array Forall continues to its next source element and executes its callback continuation for each element.
- Assert exact operand order, stopped results, continuation markers, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [ ] Inspect existing outermost Array Forall continuation tests and adapt the most relevant scenario.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review exact iteration and cleanup assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
