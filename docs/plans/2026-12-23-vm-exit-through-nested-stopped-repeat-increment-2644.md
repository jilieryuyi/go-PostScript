# Increment 2644 — exit through nested stopped scopes to repeat

## Goal
Verify that `exit` selects the nearest loop marker even when multiple nested `stopped` operators lie between the executing procedure and an enclosing `repeat` marker. The repeat exit must unwind both stopped operators, while an outer `forall` remains active.

## Coverage
- `forall → repeat → outer stopped → inner stopped → exit`.
- Two forall elements independently execute the nested control-flow path.
- The inner stopped procedure pushes 5, executes exit, and has unreachable trailing work.
- Both stopped operators are abandoned because the repeat marker is outside them; neither emits a false result.
- Expected operand sequence: `10, 5, 20, 5`.
- Assert no trailing work survives and execution stack slots/context reference are fully cleaned.

## Implementation
- Reused `vm/vm_test.go`; no new test file.
- No production code change.
- Test commit: `451f2218ca94a3e6612636072e33b4c3375dd728`.

## Validation
- [ ] Focused test and full `go test ./... -count=1 -v -timeout 300s` pending user feedback.
- CI results intentionally ignored.

## Status
Regression authored and committed; runtime validation pending (about 85% overall).
