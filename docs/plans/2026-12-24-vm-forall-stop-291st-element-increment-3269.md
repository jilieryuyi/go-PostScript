# Increment 3269 — 291st nested Array Forall Stop

## Scope
Extend the existing six-level nested Array Forall Stop regression to the 291st inner element while preserving the established 21 outer iterations.

## Changes
- Add the 291st element Stop target (3201) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 290 source elements and append the new terminal target.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release assertions.
- Reuse the existing VM regression test file; no production code or fixture changes.

## Acceptance
- [x] Added a 291st-element regression with Stop target and expected operand value 3201.
- [x] Preserved the preceding 290 source elements, six-level nesting, and 21 outer iterations.
- [x] Reused existing stack and cleanup assertions; no new test file.
- [x] Static review confirmed 291 source values and the final sequence 3080/3091/3102/3113/3124/3135/3146/3157/3168/3179/3190/3201.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static source review complete; validation feedback pending. 90%. CI results are ignored.
