# Increment 2865 — Second-element Stop preserves four-level outer executable-array continuation

## Goal
Verify that a Stop raised by the second element of the innermost Array Forall unwinds nested Forall scopes while the enclosing executable-array program resumes at its next operator.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; do not add a test file.
- Test-only unless a concrete production defect is demonstrated.
- Increment 2864 full-suite verification was subsequently supplied by the user and is recorded as VERIFIED / 100%.

## Coverage
- Execute a program whose outer executable array contains the four-level nested Array Forall and subsequent continuation operators.
- The innermost Forall processes 11, triggers Stop on 22, and does not process 33.
- Ensure `stopped` reports the interruption and the enclosing executable array resumes with a distinct sentinel operation after the nested procedure.
- Assert exact operand order, sentinel execution, stopped result, execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Inspected existing executable-array execution coverage and reused the four-level second-element Stop scenario.
- [x] Added `TestStopOnSecondElementInsideFourLevelNestedArrayForallPreservesOuterExecutableArrayContinuation` to existing `vm/vm_test.go`.
- [x] Wrapped the source Array, outer callback, Forall, and a trailing sentinel integer in one executable Array; verified the sentinel remains after both stopped callback results.
- [x] Asserts exact operand order, sentinel execution, stopped results, execution-stack cleanup, zeroed backing slots, and nil context execution stack.
- [x] Reuses existing test file; no production changes or new test files; CI ignored.
- [ ] Await a full-suite result after this test was committed; do not rerun preemptively.
- Status: implementation complete; verification pending (80%).
