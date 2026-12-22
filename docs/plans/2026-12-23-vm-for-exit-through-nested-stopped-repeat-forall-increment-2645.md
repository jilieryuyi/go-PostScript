# Increment 2645 — for exit inside nested stopped scopes

## Goal
Verify that exit inside a for nested beneath two stopped operators selects only the nearest loop marker. Both stopped operators should subsequently complete normally, and the enclosing repeat and forall scopes must remain active.

## Scenario
`forall → repeat → outer stopped → inner stopped → for → exit`

- Two forall elements, with two repeat iterations per element.
- The for body leaves its current iteration value on the operand stack, executes exit, and has trailing work that must be discarded.
- After for exits, the inner stopped returns false; the outer stopped also returns false.
- The repeat body continues after the outer stopped, and forall advances to its next element.
- Assert the complete operand sequence, execution-stack length, cleared backing slots, and restored context execution-stack reference.

## Implementation
- Reused `vm/vm_test.go`; no new test file.
- No production code change.
- Test commit: `9d094873b4380e2c30fe2a7f13a4f353a9ccf746`.
- Go syntax compatibility adjustment: `6a9260a480c5b25ed1a4755e135530789562ac8d`.

## Validation
- [ ] Focused and full `go test ./... -count=1 -v -timeout 300s` pending user feedback.
- CI results intentionally ignored.

## Status
Regression authored and committed; runtime validation pending (about 85% overall).
