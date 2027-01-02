# Increment 2797 — deep nested stopped-scope callback-panic unwinding

## Goal
Stress callback-panic cleanup across several simultaneously active `stopped` markers, extending the two-level regression from Increment 2796.

## Audit finding
Increment 2796 verifies two nested stopped markers. Existing deep-scope control-flow regressions exercise other exit/error paths, but the nested executable-array operator-panic path has no depth-scaled regression proving cleanup remains complete as marker depth grows.

## Implementation
- Add a table-driven regression to existing `vm/vm_test.go` for 3, 6, and 12 nested stopped scopes.
- Trigger a registered operator panic from a nested executable array in the innermost procedure.
- Verify error context, preserved completed operand prefix, dictionary rollback, execution stack and backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse at each depth.

## Constraints
- Direct commit to `main`; no new test file.
- No production changes unless a concrete defect is exposed.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2796 full-suite test feedback; mark it verified without rerunning.
- [x] Identify depth-scaled coverage gap beyond the two-level stopped-scope panic regression.
- [x] Add `TestExecuteNestedExecutableArrayOperatorPanicUnwindsDeepStoppedScopesAndAllowsReuse` to existing `vm/vm_test.go`, with depth 3/6/12 subtests.
- [x] Review panic context, completed operand prefix, dictionary rollback, execution stack/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2796 was confirmed by the user as passing the full Go test suite.
- Increment 2797 runtime validation is pending.

## Status
Regression committed and statically reviewed; runtime validation pending (about 90%).
