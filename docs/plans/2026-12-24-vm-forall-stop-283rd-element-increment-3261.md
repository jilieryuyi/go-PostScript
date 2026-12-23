# Increment 3261 — 283rd nested Array Forall Stop

## Scope
Extend the existing six-level nested Array Forall Stop regression to the 283rd inner element while preserving the established 21 outer iterations.

## Changes
- Add the 283rd element Stop target (3113) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 282 source elements and append the new terminal target.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- No production code changes and no new test file.

## Acceptance
- [x] Added a 283rd-element regression with Stop target and expected operand value 3113.
- [x] Preserved the preceding 282 source elements, six-level nesting, and 21 outer iterations.
- [x] Reused the existing VM regression test file and cleanup assertions.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static source review complete; validation feedback pending. CI results are ignored.
