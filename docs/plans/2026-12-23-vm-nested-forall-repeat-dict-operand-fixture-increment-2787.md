# Increment 2787 — nested forall/repeat operand fixture correction

## Goal
Preserve the completed body result while creating a temporary dictionary before the nested executable-array error.

## Root cause
The two procedure bodies pushed the expected result (`27852` / `27842`) and immediately executed `dict`. PostScript `dict` consumes the top integer operand as its capacity, so it correctly consumed the expected result. The observed operand depth of zero was caused by the test fixture, not by execution-error cleanup.

## Change
- Added a separate integer capacity operand `0` after the completed result in the forall body and before `dict`.
- Added the same separate capacity operand in the repeat body.
- `dict` now consumes only the capacity value; `begin` consumes the created dictionary; the completed result remains on the operand stack when the nested executable array raises `ErrUndefinedName`.
- Retained all assertions for dictionary rollback, execution-stack/backing-slot cleanup, caller execution-stack/sentinel restoration, guard release, and interpreter reuse.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test files.
- No production code changes. Ignore CI.

## Checklist
- [x] Identify `dict` operand contract as the cause of the lost result.
- [x] Add separate capacity operands to forall/repeat fixtures.
- [x] Preserve existing recovery assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Status
Fixture correction and static semantic review complete; runtime validation pending (about 90%).

- Test commit: `ada0a673b398aa8e6c7706dfd5eaa47052d4fb18`.