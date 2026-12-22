# Increment 2365 — Shared Write After Partial Flush Failure

## Goal
Exercise the shared ReadWrite transition: a Flush publishes only a prefix and fails; the caller reads that prefix and observes EOF; a later Write appends new output while the old suffix remains staged; a retry Flush must publish and drain all bytes in original order.

## Scope
- object/object_test.go, existing shared File test group.
- No production change unless the regression demonstrates a defect.

## Acceptance
- Failed first Flush publishes only the configured prefix and retains the old suffix.
- Read observes only the published prefix, then EOF.
- A later shared Write reopens the input epoch without losing the staged suffix.
- Successful retry drains old suffix followed by newly written bytes exactly once (`old!`).
- Successful Flush EOF ownership remains recorded and the File remains open.

## Progress
- [x] Regression test added and statically reviewed.
- [x] Test commit: 13155687c338ed8cf59367dc5c0b8773ec1c4574.
- [ ] Focused and full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Estimated completion: 80% (test and static review complete; runtime validation pending).
