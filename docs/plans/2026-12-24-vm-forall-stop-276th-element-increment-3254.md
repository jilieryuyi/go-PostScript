# Increment 3254 — 276th nested Array Forall Stop

## Scope
Extend the existing six-level nested Array Forall Stop regression to the 276th inner element while preserving the established 21 outer iterations and cleanup assertions.

## Changes
- Add the 276th element Stop target (3036) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 275 source elements and append the new terminal target.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release checks.
- No production code changes and no new test file.

## Acceptance
- [x] Added a 276th-element regression with Stop target and expected operand value 3036.
- [x] Preserved six-level nesting, 21 outer iterations, and existing cleanup assertions.
- [x] Reused the existing VM regression test file.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static source review complete; validation feedback pending. CI results are ignored.
