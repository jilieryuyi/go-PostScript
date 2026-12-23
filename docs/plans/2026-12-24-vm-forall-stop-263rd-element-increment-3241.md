# Increment 3241 — 263rd nested Array Forall Stop

## Scope
Extend the six-level nested Array Forall Stop regression to the 263rd inner element while preserving the established 21 outer iterations and cleanup assertions.

## Changes
- Add the 263rd element Stop target (2893) in `vm/vm_forall_stop_regression_test.go`.
- Preserve the preceding 262 source elements.
- Retain operand stack ordering/depth, stopped/sentinel behavior, execution-stack cleanup, backing-slot clearing, and context-reference release checks.
- No production code changes and no new test file.

## Acceptance
- [x] Source array contains 263 values; terminal sequence includes 2860, 2871, 2882, 2893.
- [x] Stop target and expected operand value are 2893.
- [x] 21 outer iterations and stack/resource cleanup assertions remain.
- [ ] User-reported full Go test result for this exact increment.

## Status
Implementation and static review complete; validation feedback pending. CI results are ignored.
