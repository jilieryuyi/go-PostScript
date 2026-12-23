# Increment 2772 — composite access restrictions propagate through runtime aliases

## Goal

Verify that readonly, executeonly, and noaccess update the shared runtime references for arrays, strings, and dictionaries, and that rcheck/wcheck immediately report the resulting permissions.

## Audit

- restrictObjectAccess delegates composite restrictions to the runtime Array, String, and Dictionary SetAccess methods.
- Existing coverage exercises many individual access failures and some interval/view propagation, but lacks one compact cross-type matrix proving alias visibility and rcheck/wcheck results for all three restriction operators.

## Changes

- [x] Add a table-driven test for Array, String, and Dictionary runtime objects.
- [x] For each type, exercise readonly, executeonly, and noaccess.
- [x] Retain a copied object alias and assert its shared runtime reference observes the changed access mode.
- [x] Assert the operator leaves the original runtime reference on the operand stack.
- [x] Assert rcheck is true only for readonly and wcheck is false for all restricted modes.
- [x] Reuse vm/vm_test.go; no production changes and no new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Test commit: bd8596f05c181d2ce1886493d8d6e1e56512815a.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; ignore CI.