# Increment 3242 — 264th nested Array Forall Stop

## Scope
Extend the six-level nested Array Forall Stop regression to the 264th inner element while preserving the established 21 outer iterations and cleanup assertions.

## Changes
- Add the 264th element Stop target (2904) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 263 source elements.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release checks.
- No production code changes and no new test file.

## Acceptance
- [x] Source array contains 264 values; terminal sequence includes 2871, 2882, 2893, 2904.
- [x] Stop target and expected operand value are 2904.
- [x] 21 outer iterations and stack/resource cleanup assertions remain.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static review complete; validation feedback pending. CI results are ignored.
