# Increment 2866 — Second-element Stop preserves four-level enclosing procedure continuation

## Goal
Verify that Stop raised by the second element of the innermost Array Forall does not discard the remaining operators in the enclosing procedure after the nested Forall returns.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2865 full-suite verification was subsequently supplied by the user and is recorded as VERIFIED / 100%.

## Coverage
- Use a named or directly invoked enclosing procedure containing the four-level nested Array Forall.
- The innermost Forall consumes 11, triggers Stop on 22, and leaves 33 unprocessed.
- After the nested Forall, the enclosing procedure must run a distinct sentinel operation and return normally.
- Assert exact operand order, sentinel execution, stopped result, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Inspected existing `exec`-invoked procedure tests and reused the four-level second-element Stop scenario.
- [x] Added `TestStopOnSecondElementInsideFourLevelNestedArrayForallPreservesEnclosingProcedureContinuation` to existing `vm/vm_test.go`.
- [x] Executed an enclosing procedure containing the nested Forall and a trailing sentinel integer; verified the procedure resumes and emits the sentinel after both stopped callbacks.
- [x] Asserts exact operand order, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
