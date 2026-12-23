# Increment 2801 — nested executable-array budget exhaustion inside repeat scope

## Goal
Verify that execution-budget exhaustion during nested executable-array expansion correctly unwinds an active `repeat` continuation, restores temporary dictionary state and caller execution state, and leaves the interpreter reusable after the budget is extended.

## Audit finding
The suite now covers nested executable-array budget exhaustion inside a `loop` scope (Increment 2800), and separately covers repeat continuation budget exhaustion and nested executable-array ordinary errors inside repeat. The corresponding combination—nested executable-array expansion exhausting the budget while a repeat marker is active—was not covered.

## Implementation
- Add one regression to existing `vm/vm_test.go`; do not create another test file.
- Run a multi-iteration `repeat` whose body creates a temporary dictionary, pushes a completed prefix, and executes a large nested executable array.
- Set the budget so exhaustion occurs during nested-array expansion, before trailing body work or another repeat iteration can execute.
- Verify ErrExecutionLimit, exact budget accounting, retained completed operands and partial nested-array progress, dictionary rollback, repeat-marker/pending-work/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse after extending the budget.

## Constraints
- Commit directly to `main`.
- No production changes unless a concrete defect is exposed.
- Keep tests in `vm/vm_test.go`; ignore CI.

## Checklist
- [x] Confirm Increment 2800 full-suite test feedback; mark it verified without rerunning.
- [x] Audit existing repeat marker and nested executable-array budget coverage.
- [ ] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsRepeatScopeAndAllowsReuse`.
- [ ] Review all cleanup and reuse assertions.
- [ ] Await user full-suite validation.

## Validation
- Increment 2800 was confirmed by the user as passing the full Go test suite.
- Increment 2801 runtime validation is pending.

## Status
Planned; implementation in progress.
