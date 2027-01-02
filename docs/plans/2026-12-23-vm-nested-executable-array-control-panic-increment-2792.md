# Increment 2792 — nested executable-array operator panic inside a control scope

## Goal
Verify panic recovery when a registered operator panics inside a nested executable array while a control marker is still active.

## Audit finding
Existing tests separately cover nested executable-array runtime errors, registered operator callback panics, and control-scope cleanup. The combined path—operator panic inside a nested executable array scheduled by a live control marker—was not explicitly covered.

## Implementation
- Added `TestExecuteNestedExecutableArrayOperatorPanicUnwindsControlScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- A repeat procedure opens a temporary dictionary scope and pushes a completed operand result. A nested executable array invokes a registered operator that deliberately panics.
- Assertions cover contextualized panic error, completed operand-prefix preservation, dictionary rollback, repeat marker and pending-work cleanup, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test file.
- No production source changes; ignore CI.

## Checklist
- [x] Audit nested-array runtime-error, operator-panic, and control-scope cleanup coverage.
- [x] Add the combined nested-array operator-panic regression under a live repeat marker.
- [x] Assert operand, dictionary, execution-stack, caller-state, guard, and reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2791 was confirmed by the user as passing the full Go test suite.
- Increment 2792 runtime validation is pending.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `36e31222d5da9e56cba8ab90ffa0fc3e3317eff8`.
