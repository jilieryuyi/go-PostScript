# Increment 2867 — Stop cleanup permits interpreter reuse after four-level nested Array Forall

## Goal
Verify that a completed Stop inside the second element of a four-level nested Array Forall leaves the interpreter reusable for a subsequent independent program execution.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2866 full-suite verification was subsequently supplied by the user and is recorded as VERIFIED / 100%.

## Coverage
- Trigger Stop on 22 after consuming 11 inside the innermost Array Forall; 33 must remain unprocessed.
- Confirm the first program reports `stopped` and all execution state/backing slots are cleaned.
- Execute a second independent program using the same interpreter and context; verify its result and that no stale Stop/Forall continuation leaks into it.
- Assert operand ordering, second-program result, execution-stack cleanup, zeroed backing slots, and nil context execution stack after each run.

## Progress
- [x] Inspected existing interpreter reuse-after-unwind tests and reused their cleanup assertions.
- [x] Added `TestFourLevelNestedArrayForallSecondElementStopAllowsInterpreterReuse` to existing `vm/vm_test.go`.
- [x] Verified the first nested Stop execution leaves the interpreter execution stack empty, backing slots zeroed, and context execution stack nil.
- [x] Cleared the first execution's asserted operand results, then executed an independent `7 8 add` program on the same interpreter/context and verified result 15 with clean execution state.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
