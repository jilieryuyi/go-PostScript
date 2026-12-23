# Increment 3129 — 151st nested Array forall stop element

## Goal
Extend the six-level nested Array forall Stop regression boundary to the 151st inner element (1661), verifying Stop propagation while preserving all 21 outer iterations.

## Scope
- Reuse `vm/vm_forall_stop_regression_test.go`; do not create another test source file.
- Preserve the prior 150 elements (11 through 1650) and append 1661 as element 151.
- Keep six-level nesting and 21 outer iterations.
- Retain operand-stack ordering/length, stopped/sentinel, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- No production changes unless the regression exposes a defect.

## Acceptance / Progress
- [x] Plan recorded.
- [x] Add the 151st-element regression to the existing VM test file.
- [x] Preserve prior values (11 through 1650) and append 1661.
- [x] Retain cleanup and stack assertions.
- [ ] User/local focused VM regression and full `go test ./... -count=1 -v -timeout 300s` validation.
- [ ] Update validation status after feedback; CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING — 80%. Direct commit to `main`; await user test feedback. CI ignored.
