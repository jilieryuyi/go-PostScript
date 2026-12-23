# Increment 2802 — nested executable-array budget exhaustion inside forall scope

## Goal
Verify that execution-budget exhaustion while expanding a nested executable array in a `forall` body unwinds the active forall continuation and restores interpreter state.

## Audit finding
Existing coverage includes nested executable-array ordinary errors inside forall, ordinary forall budget exhaustion, and stop behavior. The combination where nested executable-array expansion exhausts the budget while a forall iteration marker is active was missing.

## Implementation
- Add one focused regression to existing `vm/vm_test.go`; do not create a new test file.
- Use a multi-element source array and a forall procedure that discards the iteration item, creates a temporary dictionary, pushes a completed prefix, and executes a large nested executable array.
- Set a finite budget that expires partway through nested-array expansion.
- Verify ErrExecutionLimit, budget accounting, completed iteration prefix and partial nested-array progress, dictionary rollback, forall marker/pending-work/backing-slot cleanup, caller stack/sentinel restoration, guard release, and interpreter reuse after extending the budget.

## Constraints
- Commit directly to `main`.
- No production changes unless a concrete defect is exposed.
- Keep tests in `vm/vm_test.go`; ignore CI.

## Checklist
- [x] Confirm Increment 2801 full-suite test feedback; mark it verified without rerunning.
- [x] Audit existing forall error and budget coverage.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsForallScopeAndAllowsReuse` to existing `vm/vm_test.go`.
- [x] Statically review budget accounting, partial nested-array progress, dictionary rollback, forall marker/backing-slot cleanup, caller stack/sentinel restoration, guard release and Interpreter reuse.
- [ ] Await user full-suite validation.

## Validation
- Increment 2801 was confirmed by the user as passing the full Go test suite.
- Increment 2802 runtime validation is pending; no local test execution was performed.

## Status
Regression committed and statically reviewed; awaiting user full-suite validation (about 90%).


## Commit
- Test implementation: `791a2b1f2ffc18f91d3fcc873862b3dc02b87dba`.
