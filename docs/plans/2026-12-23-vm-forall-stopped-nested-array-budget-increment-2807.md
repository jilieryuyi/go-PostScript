# Increment 2807 — nested executable-array budget exhaustion across Forall and Stopped scopes

## Goal
Exercise execution-budget exhaustion during nested executable-array expansion while a Forall iteration continuation and a Stopped scope are simultaneously active.

## Audit finding
Existing coverage tests Forall and Stopped nested-array error/budget behavior separately, and covers Forall+Loop nested-array budget exhaustion. It does not exercise Forall+Stopped cleanup when the nested-array expansion itself exhausts the execution budget.

## Implementation
- Add the regression to the existing `vm/vm_test.go`; do not create a new test file.
- Execute a one-element source array with `forall`; its procedure discards the current Forall iteration value, then invokes `stopped` around a large executable array.
- Exhaust a finite execution budget during that array expansion.
- Assert exact budget accounting, ordered partial array results, cleanup of both scopes and execution backing slots, caller stack/sentinel restoration, guard release, and interpreter reuse after budget extension.

## Constraints
- Commit directly to `main`.
- No production changes unless the regression demonstrates a concrete defect.
- Keep related tests together in `vm/vm_test.go`.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2806 full-suite pass feedback without rerunning.
- [x] Audit existing Forall, Stopped, and nested-array budget tests.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsForallStoppedScopesAndAllowsReuse` to `vm/vm_test.go`.
- [x] Statically review fixture nesting, including the Forall iteration operand at stack index zero, followed by nested-array results, budget boundary, partial-array ordering, scope cleanup, and reuse assertions.
- [x] Correct the paired Forall+Loop fixture to discard its iteration operand before checking nested-array results at operand-stack index zero.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed; no rerun performed.

## Status
Regression committed and statically reviewed; runtime verification passed by user-reported full-suite result (100%).

## Commit
- Test implementation: `6b8368b2051e1b1e37766a979d23a0773c5ea557`.