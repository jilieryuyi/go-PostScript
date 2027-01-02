# Increment 2799 — execution-budget exhaustion through deep stopped scopes

## Goal
Exercise execution-budget exhaustion while work is being expanded from a nested executable array inside several active `stopped` scopes.

## Audit finding
The suite separately covers nested executable-array budget exhaustion and deep stopped-scope cleanup for ordinary errors and callback panics. It does not combine budget exhaustion, nested-array expansion, and multiple active stopped markers, leaving the budget-abort cleanup path unverified for that composition.

## Implementation
- Add a table-driven depth 3/6/12 regression in existing `vm/vm_test.go`.
- Place a large executable array after a completed operand prefix and inside a temporary dictionary scope in the innermost procedure.
- Exhaust a bounded execution budget during nested-array expansion, before trailing procedure/scope work can execute.
- Verify ErrExecutionLimit, exhausted budget/step accounting, retained completed operands, dictionary rollback, execution stack/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse after extending the budget.

## Constraints
- Direct commit to `main`; no new test file.
- No production changes unless a concrete defect is exposed.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2798 full-suite test feedback; mark it verified without rerunning.
- [x] Identify missing composition of nested-array budget exhaustion and deep stopped-scope cleanup.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsDeepStoppedScopesAndAllowsReuse` to existing `vm/vm_test.go`, with depth 3/6/12 subtests.
- [x] Review ErrExecutionLimit, exact steps/remaining-budget accounting, retained contiguous nested-array prefix, dictionary rollback, execution stack/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse after budget extension.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2798 was confirmed by the user as passing the full Go test suite.
- Increment 2799 runtime validation is pending.

## Status
Regression committed and statically reviewed; runtime validation pending (about 90%).


## Follow-up compile fix
- [x] Corrected the budget test constant to `uint64`, matching `NewExecutionContext`, `Steps()`, and cumulative budget accounting types.
- [x] Removed the invalid `int(budget)` conversions from construction and assertions.
- [x] Committed fix: `a4ad1f69ffa3ee59d6e30a56a1537ec04870072c`.
- [ ] Await user full-suite validation; do not rerun the reported command automatically.
