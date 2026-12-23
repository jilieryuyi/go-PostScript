# Increment 2766 — procedure xcheck is independent of access mode

## Context

The `xcheck` operator reports an object's executable attribute/type semantics, while `readonly`, `executeonly`, and `noaccess` restrict access to composite contents or execution. These are separate properties. The procedure branch in `operatorXCheck` returns true for a valid procedure, but the existing direct cases only exercised an unrestricted procedure.

## Scope

- Extend the existing `TestExecutableAndAccessCheckOperators` cases in `vm/vm_test.go`.
- Exercise valid procedure objects whose shared Identity is set to ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- Assert `xcheck` remains true in every mode; retain the existing ordinary executable/literal name, array, string, and scalar cases.
- Do not change production behavior; do not create a new test file.
- Update the development plan and commit directly to `main`. Ignore CI results and do not rerun the user's completed full suite.

## Status

- [x] Audited `operatorXCheck`: valid Procedure objects are classified executable independently of their shared access mode.
- [x] Extended the existing `TestExecutableAndAccessCheckOperators` table with four procedure access-mode cases.
- [x] Reused `vm/vm_test.go`; no production code changes and no new test file.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.
- Test commit: `a41b37453fa63af9bfa52086f0e22fabc63aee0d`.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commit to `main`; group tests in existing VM test files; ignore CI results.
