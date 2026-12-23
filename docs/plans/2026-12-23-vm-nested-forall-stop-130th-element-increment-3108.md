# Increment 3108 — 130th nested Array forall stop element

## Goal
Extend the six-level nested Array forall regression boundary to the 130th inner element (1430), verifying stop propagation while preserving all 21 outer iterations.

## Scope
- Reuse `vm/vm_forall_stop_regression_test.go`; do not create another test source file.
- Preserve the prior 129 elements (11 through 1419) and append 1430 as element 130.
- Keep the existing six-level nesting and 21 outer iterations.
- Assert complete operand-stack length/order, stopped and sentinel values, execution-stack emptiness, cleared backing slots, and released context execution-stack reference.
- No production changes unless the regression exposes a defect.

## Acceptance / Progress
- [x] Plan recorded before implementation.
- [x] Add the 130th-element stop regression to the existing VM regression file.
- [x] Preserve the previous 129 elements and append 1430.
- [x] Retain existing stack and execution-state cleanup assertions.
- [ ] Focused VM regression and full `go test ./... -count=1 -v -timeout 300s`.
- [ ] Update status/log after test feedback; CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING — 80%. Direct commit to `main`.