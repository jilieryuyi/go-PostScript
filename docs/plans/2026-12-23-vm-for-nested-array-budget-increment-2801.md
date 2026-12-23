# Increment 2801 — nested executable-array budget exhaustion inside for scope

## Goal
Cover the missing composition of nested executable-array expansion and execution-budget exhaustion while a `for` continuation is active. Verify that failure unwinds the `for` marker and temporary dictionary scope without losing completed operands, and that the same interpreter can resume after its budget is extended.

## Audit finding
Existing `vm/vm_test.go` regressions cover nested executable-array budget exhaustion inside `loop`, `repeat`, and `forall` scopes, plus deep `stopped` scopes. No matching regression was found for the `for` continuation.

## Scope
- Reuse the existing `vm/vm_test.go`; do not add a test file or fixture.
- Execute a `for` whose body opens a temporary dictionary, pushes a completed prefix, and begins a large nested executable array.
- Exhaust the exact execution budget during nested-array expansion, before the body's trailing object or another `for` iteration can run.
- Assert exact step accounting, completed operand order, dictionary rollback, execution-stack and backing-slot cleanup, caller execution-stack/sentinel restoration, guard release, and interpreter reuse after budget extension.
- Do not change production code unless the regression demonstrates a concrete defect.

## Checklist
- [x] Confirm Increment 2800 full-suite test feedback; do not rerun the suite.
- [x] Audit existing nested-array budget exhaustion coverage for loop/repeat/forall/stopped scopes.
- [ ] Add a focused `for`-scope regression to `vm/vm_test.go`.
- [ ] Review the test fixture and expected state against the existing `for` marker contract.
- [ ] Record user-provided full-suite validation without rerunning it.

## Constraints
- Commit directly to `main`.
- Keep all related tests in `vm/vm_test.go`.
- Ignore all CI results.

## Status
Planned; implementation pending.
