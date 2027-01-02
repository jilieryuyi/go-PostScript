# Increment 2794 — nested executable-array operator panic inside a for scope

## Goal
Verify callback-panic recovery when a registered operator panics inside a nested executable array while a `for` marker is active.

## Audit finding
Increment 2789 covers an ordinary nested executable-array error under a for marker. Increments 2792 and 2793 cover callback panic under repeat and stopped markers. The corresponding for-marker panic path was not explicitly covered.

## Implementation
- Added `TestExecuteNestedExecutableArrayOperatorPanicUnwindsForScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- The for body consumes its iteration value, opens a temporary dictionary scope, retains a completed operand result, and invokes a deliberately panicking registered operator from a nested executable array.
- Assertions cover contextualized panic error, iteration-value handling, completed operand-prefix preservation, dictionary rollback, for marker and pending-work cleanup, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test file.
- No production source changes; ignore CI.

## Checklist
- [x] Confirm Increment 2793 full-suite test feedback and mark it verified.
- [x] Audit for-marker ordinary-error and repeat/stopped-marker panic coverage.
- [x] Add the for-marker nested executable-array callback-panic regression.
- [x] Assert operand, dictionary, execution-stack, caller-state, guard, and reuse invariants.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2793 was confirmed by the user as passing the full Go test suite.
- Increment 2794 runtime validation is pending.

## Status
Regression committed; runtime validation pending (about 90%).

- Test commit: `77db8cdabad358c022386b86801bac7d1504aa1a`.
