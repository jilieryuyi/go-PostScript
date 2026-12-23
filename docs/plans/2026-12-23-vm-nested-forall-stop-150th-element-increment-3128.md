# Increment 3128 — 150th nested Array forall stop element

## Goal
Extend the six-level nested Array forall Stop regression boundary to the 150th inner element (1650), verifying Stop propagation while preserving all 21 outer iterations.

## Scope
- Reuse `vm/vm_forall_stop_regression_test.go`; do not create another test source file.
- Preserve the prior 149 elements (11 through 1639) and append 1650 as element 150.
- Keep six-level nesting and 21 outer iterations.
- Retain operand-stack ordering/length, stopped/sentinel, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- No production changes unless the regression exposes a defect.

## Acceptance / Progress
- [x] Plan recorded.
- [x] Add the 150th-element regression to the existing VM test file.
- [x] Preserve prior values (11 through 1639) and append 1650.
- [x] Retain cleanup and stack assertions.
- [ ] User/local focused VM regression and full `go test ./... -count=1 -v -timeout 300s` validation.
- [ ] Update validation status after feedback; CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING — 80%. Direct commit to `main`; await user test feedback. CI ignored.
