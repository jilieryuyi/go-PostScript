# Increment 2351 — Shared write recovery after deferred read error

## Goal
Verify that a shared ReadWrite File can accept new input after a deferred non-EOF reader error has been delivered, without retaining stale unread eligibility or misreporting availability.

## Scope
- Extend the existing `sharedWriteCountStream` fixture with an optional one-shot data-plus-error read result.
- Add the regression beside related shared ReadWrite tests in `object/object_test.go`.
- Do not add a new test file or modify production code without evidence of a defect.

## Assertions
1. Initial shared Read returns `old` and defers the configured read error.
2. The next Read delivers the original error and clears `pendingErr`.
3. `UnreadByte` is rejected after delivery of the non-EOF error.
4. A successful shared Write appends `x`; `BytesAvailable()` reports 1.
5. Reading `x` consumes it exactly once; availability becomes 0 and the next Read returns EOF.

## Implementation
- Test-only fixture and regression change in commit `2af5f00331fc1e6cfa290a2a6a460fad597cf4d7`.
- No production code changes and no new test file.

## Validation
- Source-level review completed.
- Focused and full Go tests have not been run in this environment; validation remains pending.
- CI results intentionally ignored per project instruction.

## Progress
- Regression implementation: complete.
- Documentation: complete.
- Runtime validation: pending.
- Overall: implementation complete, verification pending (80%).
