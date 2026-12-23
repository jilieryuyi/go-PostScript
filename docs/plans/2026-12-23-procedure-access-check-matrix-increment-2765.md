# Increment 2765 — procedure rcheck/wcheck access-mode matrix

## Context

The VM's `rcheck` and `wcheck` implementations explicitly handle Procedure objects through their shared Identity access state. The existing four-mode matrix covered managed arrays, strings, and dictionaries, but omitted procedures. That left the procedure-specific branch without a direct regression for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.

## Scope

- Extend the existing `TestExecutableAndAccessCheckOperators` matrix to include procedures.
- Construct procedures with a valid shared Identity and non-nil Children, then apply each access mode.
- Verify `rcheck` is true only for ReadWrite/ReadOnly and `wcheck` only for ReadWrite.
- Keep production behavior unchanged and use existing `vm/vm_test.go`.
- Update development plans and status; commit directly to `main`; ignore CI and do not rerun the user's completed full suite.

## Status

- [x] Audited `operatorRCheck`, `operatorWCheck`, and `procedureAccess`; procedure access is derived from Identity.
- [x] Extended the existing cross-type access matrix with valid procedure objects in all four access modes.
- [x] Corrected the matrix type list to include `procedure`; verified the Procedure branch is now actually executed.
- [x] Preserved the expected access semantics: ReadWrite (r/w), ReadOnly (r only), ExecuteOnly (neither), NoAccess (neither).
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s` after the matrix-list correction.
- Test commits: `d4b01950c921a67f2781af2015a9d6185c0bd5ab`, `0f195938aba1e10a7f9a08fdbd49551776b1cc58`.
- User's latest full-suite pass predates the matrix-list correction and does not validate the now-reachable Procedure cases.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

No production changes and no new test file. Ignore CI results.
