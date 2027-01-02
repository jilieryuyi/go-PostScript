# Increment 3382 — Six-level nested Array Forall 458th-element Stop

## Goal
Extend the existing nested Array Forall Stop regression by one inner element, preserving the preceding 457 source values and checking cleanup across 21 outer iterations.

## Implementation
- Add the 458th inner source value, `5038`, after the existing 457th value `5027`.
- Trigger `stop` only when the 458th value is reached.
- Reuse `vm/vm_forall_stop_regression_test.go`; do not create another test file or fixture.
- Preserve assertions for OperandStack order/depth, stopped/sentinel, ExecutionStack cleanup, zeroed backing slots, and released context reference.
- No production-code change is planned because this increment extends an existing regression boundary.

## Acceptance
- [x] Extend the existing six-level nested Array Forall regression to the 458th element.
- [x] Preserve all 457 preceding source values and append only `5038`.
- [x] Verify the Stop predicate targets `5038`.
- [x] Correct the expected operand-stack value to `5038` after user-reported regression exposed the stale `5027` expectation.
- [x] Verify test name and diagnostic text use the 458th-element identity.
- [x] Keep the test suite consolidated; no new test file or fixture.
- [ ] Re-run full Go tests after correcting the stale expected stack value; await user feedback.

## Status
IMPLEMENTED / VALIDATION PENDING / 90% (previous verification invalidated by the reported stale expectation). CI results are intentionally ignored.
