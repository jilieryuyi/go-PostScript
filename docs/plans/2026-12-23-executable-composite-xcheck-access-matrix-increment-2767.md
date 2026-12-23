# Increment 2767 — executable array/string xcheck access matrix

## Context

`xcheck` reports whether an array or string object is executable. This is distinct from the object's ReadWrite/ReadOnly/ExecuteOnly/NoAccess capability. Existing cases checked an executable array and executable string, but did not systematically prove that their `xcheck` result is independent of access restrictions. Increment 2766 established this distinction for Procedure objects.

## Scope

- Extend the existing `TestExecutableAndAccessCheckOperators` in `vm/vm_test.go`.
- Exercise executable arrays and executable strings in all four access modes.
- Assert `xcheck` remains true for every access mode.
- Preserve existing literal-array and scalar cases.
- No production code changes; no new test file.
- Commit directly to `main`; ignore CI; do not rerun the user's completed full suite.

## Status

- [x] Audited `operatorXCheck`: ArrayKind and StringKind use the Executable flag independently of runtime access metadata.
- [x] Added ReadWrite, ReadOnly, ExecuteOnly, and NoAccess executable-array cases.
- [x] Added ReadWrite, ReadOnly, ExecuteOnly, and NoAccess executable-string cases.
- [x] Reused `vm/vm_test.go`; no production changes and no new test file.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.
- Test commit: `841371c2fe4929e1b0c3e5f0c7ae2ea3048241f6`.
- Completion: test implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commit to `main`; keep VM tests in the existing VM test file; ignore CI.
