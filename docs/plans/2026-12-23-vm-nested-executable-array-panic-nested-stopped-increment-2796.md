# Increment 2796 — nested executable-array operator panic across nested stopped scopes

## Goal
Verify callback-panic cleanup when a nested executable array panics while two nested `stopped` markers are active.

## Audit finding
Increment 2791 covers ordinary runtime-error propagation across nested stopped scopes, while Increment 2793 covers callback panic under a single stopped marker. The combined two-marker callback-panic path is not explicitly tested.

## Implementation
- Add one focused regression to existing `vm/vm_test.go`.
- Execute an inner stopped procedure from an outer stopped procedure; trigger a registered operator panic inside a nested executable array in the inner body.
- Assert completed operand prefix preservation, temporary dictionary rollback, both stopped markers and pending work cleanup, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`; consolidate tests in `vm/vm_test.go`.
- No new test file; no production change unless a concrete defect is exposed.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2795 full-suite test feedback; mark it verified without rerunning.
- [x] Compare nested stopped ordinary-error coverage with single stopped callback-panic coverage.
- [x] Add `TestExecuteNestedExecutableArrayOperatorPanicUnwindsNestedStoppedScopesAndAllowsReuse` to existing `vm/vm_test.go`.
- [x] Review completed operand-prefix preservation, dictionary rollback, both marker/pending-work/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2795 was confirmed by the user as passing the full Go test suite.
- Increment 2796 runtime validation is pending.

## Status
Regression committed and statically reviewed; runtime validation pending (about 90%).
