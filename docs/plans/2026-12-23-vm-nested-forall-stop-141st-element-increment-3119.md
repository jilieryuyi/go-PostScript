# Increment 3119 — 141st nested Array forall stop element

## Goal
Extend the six-level nested Array forall stop regression boundary to the 141st inner element (1551), verifying stop propagation while preserving all 21 outer iterations.

## Scope
- Reuse `vm/vm_forall_stop_regression_test.go`; do not create another test source file.
- Preserve the prior 140 elements (11 through 1540) and append 1551 as element 141.
- Keep six-level nesting and 21 outer iterations.
- Retain operand-stack ordering/length, stopped/sentinel, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- No production changes unless the regression exposes a defect.

## Acceptance / Progress
- [x] Plan recorded.
- [x] Add the 141st-element regression to the existing VM test file.
- [x] Preserve prior values and append 1551.
- [x] Retain cleanup and stack assertions.
- [ ] User/local focused VM regression and full `go test ./... -count=1 -v -timeout 300s` validation.
- [ ] Update validation status after feedback; CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING — 80%. Direct commit to `main`.
