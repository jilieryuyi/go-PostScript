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
- [x] User reported the full `go test ./... -count=1 -v -timeout 300s` suite passed after the variable-reference fix.
- [x] Fixed the Stop procedure references in the 282nd and 283rd element tests; fix commit `16a921854933b76f4471ab59793af8252e63bb1c`.

## Status
VERIFIED / 100%. User-reported full Go test passed. The suite was not rerun; CI results are ignored.
