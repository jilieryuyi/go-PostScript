# Increment 2798 — deep nested stopped-scope runtime-error unwinding

## Goal
Complement Increment 2797's depth-scaled callback-panic coverage with ordinary runtime-error propagation through deeply nested `stopped` scopes.

## Audit finding
Increment 2791 covers ordinary nested stopped-scope errors at two levels; Increment 2797 expands callback-panic cleanup to depths 3, 6, and 12. The corresponding deep ordinary-error path is not yet covered by a depth-scaled regression.

## Implementation
- Add a table-driven regression to existing `vm/vm_test.go` for 3, 6, and 12 nested stopped scopes.
- Trigger an undefined executable name inside a nested executable array in the innermost procedure.
- Assert error identity/context, completed operand prefix, dictionary rollback, execution stack/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`; no new test file.
- No production changes unless a concrete defect is exposed.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2797 full-suite test feedback; mark it verified without rerunning.
- [x] Compare two-level ordinary-error coverage with deep callback-panic coverage.
- [x] Add `TestExecuteNestedExecutableArrayErrorUnwindsDeepStoppedScopesAndAllowsReuse` to existing `vm/vm_test.go`, with depth 3/6/12 subtests.
- [x] Review ErrUndefinedName identity/name, completed operand prefix, dictionary rollback, execution stack/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2797 was confirmed by the user as passing the full Go test suite.
- Increment 2798 runtime validation is pending.

## Status
Regression committed and statically reviewed; runtime validation pending (about 90%).
