# Increment 3236 — 258th nested Array Forall Stop

## Scope
Extend the existing six-level nested Array Forall Stop regression by one element, preserving the 21 outer iterations and validating complete Stop unwinding.

## Changes
- Add the 258th inner element (2838) case to `vm/vm_forall_stop_regression_test.go`.
- Reuse the existing test file and its established stack/resource-cleanup assertions.
- No production change and no additional test file.

## Acceptance
- [x] The stop procedure targets the 258th inner element.
- [x] The test retains the preceding 257 source elements.
- [x] Operand stack order and depth are asserted for all 21 outer iterations.
- [x] Execution stack emptiness, cleared backing slots, and released context stack reference are asserted.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static review recorded; validation feedback pending. CI results are intentionally ignored.
