# Increment 2867 — Stop cleanup permits interpreter reuse after four-level nested Array Forall

## Goal
Verify that a completed Stop inside the second element of a four-level nested Array Forall leaves the interpreter reusable for a subsequent independent program execution.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2866 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Trigger Stop on 22 after consuming 11 inside the innermost Array Forall; 33 must remain unprocessed.
- Confirm the first program reports `stopped` and all execution state/backing slots are cleaned.
- Execute a second independent program using the same interpreter and context; verify its result and that no stale Stop/Forall continuation leaks into it.
- Assert operand ordering, second-program result, execution-stack cleanup, zeroed backing slots, and nil context execution stack after each run.

## Progress
- [ ] Inspect existing interpreter reuse-after-unwind tests and reuse their assertions.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review cleanup between first and second executions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned (0%).
