# Increment 2646 — exit through stopped to an enclosing for

## Goal
Verify the reverse nesting direction from prior coverage: when `exit` runs inside a `stopped` operator nested in a `for`, it must target the enclosing for marker, unwind stopped, and preserve still-outer repeat and forall scopes.

## Scenario
`forall → repeat → for → stopped → exit`

- Two forall elements, with two repeat iterations per element.
- The stopped procedure pushes 5, executes exit, and has unreachable trailing work.
- The for marker is outside stopped; therefore stopped is unwound and does not produce false.
- The remainder of the for body is discarded, but the enclosing repeat body resumes after the for.
- Both repeat iterations complete, and forall advances to its next element.
- Assert the complete operand sequence, execution-stack length, cleared backing slots, and restored context execution-stack reference.

## Implementation
- Reused `vm/vm_test.go`; no new test file.
- No production code change.
- Test commit: `5e6cf015d23c1a52ad53953d5809204e4e13c7cd`.

## Validation
- [ ] Focused and full `go test ./... -count=1 -v -timeout 300s` pending user feedback.
- CI results intentionally ignored.

## Status
Regression authored and committed; runtime validation pending (about 85% overall).
