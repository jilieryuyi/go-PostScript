# Increment 2773 — access restrictions cannot restore revoked permissions

## Goal

Prove the VM access operators preserve the monotonic permission model: a later readonly, executeonly, or noaccess operation may remove additional capabilities but must never restore a capability already revoked.

## Audit

- object.Access is ordered as ReadWrite, ReadOnly, ExecuteOnly, NoAccess, but validity is capability-based rather than a simple numeric comparison.
- Array, String, Dictionary, and Procedure Identity SetAccess implementations all use accessCanRestrict.
- Existing tests cover access-state reporting and individual mutation failures, but did not exercise the complete transition matrix through the VM operators.

## Changes

- [x] Add a table-driven matrix for Procedure, Array, String, and Dictionary.
- [x] Exercise all four starting access modes against readonly, executeonly, and noaccess.
- [x] Assert permitted transitions update access and preserve the operand.
- [x] Assert forbidden transitions return an error, preserve the original access, and leave the complete operand stack unchanged.
- [x] Reuse vm/vm_test.go; no production changes and no new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Test commit: c43bbb741e6b591ce6345d311d4a327e89148d92.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; ignore CI.