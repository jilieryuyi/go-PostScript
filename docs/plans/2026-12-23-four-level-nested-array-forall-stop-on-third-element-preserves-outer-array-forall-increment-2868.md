# Increment 2868 — Third-element Stop preserves four-level outer Array Forall continuation

## Goal
Verify that Stop raised by the third element of the innermost Array Forall unwinds its nested scopes while an enclosing Array Forall continues with its next source element.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2867 remains pending full-suite verification until a result covering its committed test is supplied.

## Coverage
- Use an outer Array Forall whose callback invokes the four-level nested Array Forall sequence.
- The innermost Forall consumes 11, triggers Stop on 33, and leaves 44 unprocessed.
- Verify that the outer Array Forall continues to its next source element and executes its callback continuation for each element.
- Assert exact operand order, stopped results, continuation markers, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Inspected existing outermost-continuation coverage and reused its four-level nested Array Forall structure.
- [x] Added `TestStopOnThirdElementInsideFourLevelNestedArrayForallPreservesOutermostContinuation` to existing `vm/vm_test.go`.
- [x] Extended the innermost source to `[11, 22, 33, 44]`; Stop triggers on 33, so 11 and 22 are consumed and 44 is skipped.
- [x] Verified the enclosing outer Array Forall resumes for its next source element (101 and 202), with exact operand ordering, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
