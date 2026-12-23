# Increment 2791 — nested executable-array error unwinding across nested stopped scopes

## Goal
Exercise nested executable-array runtime-error propagation while two `stopped` control markers are simultaneously active.

## Audit finding
The existing nested-stopped error regression uses an executable name that fails directly. Increment 2790 covers a nested executable-array error under one stopped marker. The combined path—nested executable-array failure while both inner and outer stopped markers are pending—was not explicitly covered.

## Implementation
- Added `TestExecuteNestedExecutableArrayErrorUnwindsNestedStoppedScopesAndAllowsReuse` to the existing `vm/vm_test.go`.
- The innermost stopped body opens a temporary dictionary scope, pushes a completed operand result, and executes a nested executable array that raises `ErrUndefinedName`.
- The error propagates through both stopped scopes. Assertions cover retained completed operand effects, dictionary rollback, cleanup of both stopped markers and their continuations, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test file.
- No production source changes; ignore CI.

## Checklist
- [x] Audit existing nested-stopped ordinary-error and single-stopped nested-array regressions.
- [x] Add the combined two-marker nested executable-array error regression.
- [x] Assert operand, dictionary, execution-stack, caller-state, guard, and reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2790 was confirmed by the user as passing the full Go test suite.
- Increment 2791 runtime validation is pending.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `cd7163d7929631006b09cfb7e79c9c8d55fa79fc`.
