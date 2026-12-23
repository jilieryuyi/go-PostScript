# Increment 2790 — nested executable-array error recovery in stopped scope

## Goal
Cover ordinary runtime-error cleanup while a `stopped` procedure marker is still active.

## Audit finding
Existing stop-then-error regressions exercise an error after a successful `stop` has already removed the stopped marker. They do not directly exercise a nested executable array failing inside the stopped procedure while `markerStopped` remains pending.

## Implementation
- Added `TestExecuteNestedExecutableArrayErrorRestoresStoppedScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- The stopped procedure establishes a temporary dictionary scope, pushes a completed result, and executes a nested executable array that raises `ErrUndefinedName`.
- Assert completed operand effects remain, temporary dictionary scope rolls back, the stopped marker and remaining pending work are cleared, execution backing slots are zeroed, caller execution stack/sentinel are restored, guard is released, and the same Interpreter can be reused.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test file.
- No production source changes; ignore CI.

## Checklist
- [x] Audit the stopped marker error path and existing adjacent tests.
- [x] Add the missing nested executable-array error regression.
- [x] Preserve stack, dictionary, guard, and interpreter-reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2789 was confirmed by the user as passing the full Go test suite.
- Increment 2790 runtime validation is pending.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `3d62312719b188f5c4c97987b887ee8c7a8ee5e9`.
