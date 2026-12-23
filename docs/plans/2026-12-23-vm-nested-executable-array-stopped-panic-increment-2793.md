# Increment 2793 — nested executable-array operator panic inside a stopped scope

## Goal
Verify callback-panic recovery when a registered operator panics inside a nested executable array while a `stopped` marker is active.

## Audit finding
Increment 2790 covers an ordinary runtime error inside a stopped procedure's nested executable array. Increment 2792 covers a nested executable-array operator panic under a repeat marker. The corresponding panic path under a stopped marker was not explicitly covered.

## Implementation
- Added `TestExecuteNestedExecutableArrayOperatorPanicUnwindsStoppedScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- The stopped procedure opens a temporary dictionary scope, pushes a completed operand result, and executes a nested executable array invoking a deliberately panicking registered operator.
- Assertions cover contextualized panic error, completed operand-prefix preservation, dictionary rollback, stopped marker and pending-work cleanup, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test file.
- No production source changes; ignore CI.

## Checklist
- [x] Confirm Increment 2792 full-suite test feedback and mark it verified.
- [x] Audit stopped-marker nested-array error and repeat-marker nested-array panic coverage.
- [x] Add the stopped-marker nested executable-array callback-panic regression.
- [x] Assert operand, dictionary, execution-stack, caller-state, guard, and reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2792 was confirmed by the user as passing the full Go test suite.
- Increment 2793 runtime validation is pending.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `92b4b0f14204ae5a188cec554b4d3be146b55ce8`.
