# Increment 3258 — 280th nested Array Forall Stop

## Scope
Extend the existing six-level nested Array Forall Stop regression to the 280th inner element while preserving the established 21 outer iterations.

## Changes
- Add the 280th element Stop target (3080) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 279 source elements and append the new terminal target.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- No production code changes and no new test file.

## Acceptance
- [x] Added a 280th-element regression with Stop target and expected operand value 3080.
- [x] Preserved the preceding 279 source elements, six-level nesting, and 21 outer iterations.
- [x] Reused the existing VM regression test file and cleanup assertions.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static source review complete; validation feedback pending. CI results are ignored.
