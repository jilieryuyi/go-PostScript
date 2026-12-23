# Increment 2771 — procedure access restrictions propagate through aliases

## Goal

Verify that readonly, executeonly, and noaccess update the shared Identity token of a procedure rather than only the stack copy.

## Audit

- Procedures are inline child-slice objects and use object.Identity as their stable shared identity/access token.
- operatorAccess validates procedure contents, then restrictObjectAccess updates Identity access.
- Existing coverage explicitly checked alias propagation for readonly, but did not assert it for executeonly and noaccess in a single matrix.

## Changes

- [x] Add a table-driven test for readonly, executeonly, and noaccess.
- [x] Retain a copied procedure alias before applying each operator.
- [x] Assert the alias retains the same Identity pointer and observes the requested access mode.
- [x] Assert the stack still contains the original procedure identity and expected operand count.
- [x] Reuse vm/vm_test.go; no production changes and no new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Test commit: 9bd4c1a374426ba10cd61a1fe8ea7ae9a33a1e83.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; ignore CI.