# Increment 2803 — nested executable-array budget exhaustion inside for scope

## Goal
Cover nested executable-array expansion exhausting the execution budget while a `for` continuation is active. Verify that failure unwinds the `for` marker and temporary dictionary scope without losing completed operands, and that the same interpreter can resume after its budget is extended.

## Audit finding
Existing `vm/vm_test.go` regressions cover nested executable-array budget exhaustion inside `loop`, `repeat`, and `forall` scopes, plus deep `stopped` scopes. A corresponding `for`-continuation budget-exhaustion regression was not present. Existing `for`-scope callback-panic coverage exercises a different failure path and does not replace this case.

## Scope
- Reuse the existing `vm/vm_test.go`; do not add a test file or fixture.
- Execute a `for` whose body opens a temporary dictionary, pushes a completed prefix, and begins a large nested executable array.
- Exhaust the exact execution budget during nested-array expansion, before the body's trailing object or another `for` iteration can run.
- Assert exact step accounting, completed operand order, dictionary rollback, execution-stack and backing-slot cleanup, caller execution-stack/sentinel restoration, guard release, and interpreter reuse after budget extension.
- Do not change production code unless the regression demonstrates a concrete defect.

## Checklist
- [x] Confirm Increment 2802 full-suite test feedback; do not rerun the suite.
- [x] Audit existing nested-array budget exhaustion coverage for loop/repeat/forall/stopped scopes and distinguish existing for-scope panic coverage.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsForScopeAndAllowsReuse` to existing `vm/vm_test.go`.
- [x] Statically review the test fixture and expected state against `operatorFor` and the `markerFor` continuation contract.
- [ ] Receive user validation feedback for the new regression; do not rerun the already reported full suite.

## Constraints
- Commit directly to `main`.
- Keep all related tests in `vm/vm_test.go`.
- No production changes unless a concrete defect is demonstrated.
- Ignore all CI results.

## Status
Regression committed and statically reviewed; runtime verification pending (approximately 90%).

- Test commit: `5076fea978c1158e18b5f439ff7e7168950be242`.
