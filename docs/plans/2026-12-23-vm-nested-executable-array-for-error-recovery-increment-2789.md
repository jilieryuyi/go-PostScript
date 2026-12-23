# Increment 2789 — nested executable-array error recovery in for scope

## Goal
Complete the nested executable-array runtime-error recovery matrix for the `for` control marker, alongside the existing `forall`, `repeat`, and `loop` regressions.

## Coverage
- Adds `TestExecuteNestedExecutableArrayForErrorRestoresControlScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- Runs a single-iteration `for` whose procedure first consumes its current iteration value, establishes a temporary dictionary scope, pushes a completed body-prefix result, and then executes a nested executable array that raises `ErrUndefinedName`.
- Asserts the completed body prefix remains, the temporary dictionary scope is rolled back, and trailing body work is not executed.
- Asserts the for marker and nested pending work are cleared, execution backing slots are zeroed, the caller-owned execution stack and sentinel are restored, the execution guard is released, and the same Interpreter can be reused.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test files.
- No production source changes; ignore CI.

## Checklist
- [x] Add the missing `markerFor` nested executable-array error regression.
- [x] Preserve the existing recovery and interpreter-reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Related validation
- User confirmed the full test suite passed after Increment 2788; Increment 2784–2788 are marked verified.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `214e764c0700e59f9ad40facd2ad64039b87d63d`.