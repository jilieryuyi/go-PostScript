# Increment 2774 — ordinary array view access restrictions remain local

## Goal

Verify that applying VM access operators to an ordinary Array slice restricts only that view, while its parent and sibling views retain their independent permissions. This distinguishes ordinary slices from procedure-backed views, which intentionally share procedure identity access state.

## Audit

- `Array.Slice` creates a view with its own access state unless the source is a procedure-identity view.
- Existing coverage validates this behavior directly at the object layer; procedure-backed nested views are already covered through VM `getinterval`.
- Add VM-level coverage to ensure `readonly`, `executeonly`, and `noaccess` operate on the supplied ordinary view without leaking restrictions to the parent or sibling.

## Changes

- [x] Add a table-driven VM test for readonly, executeonly, and noaccess on ordinary array slices.
- [x] Verify only the target view receives the new access mode; parent and sibling remain ReadWrite.
- [x] Verify the operand retains the original view reference.
- [x] Verify rcheck/wcheck results for the restricted view and unrestricted parent.
- [x] Reuse vm/vm_test.go; no production changes and no new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Test commit: 63c833827d9c268d235f9369b1584ffdb3a74fcf.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; ignore CI.