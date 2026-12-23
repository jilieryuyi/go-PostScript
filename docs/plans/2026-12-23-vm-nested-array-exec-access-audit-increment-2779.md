# Increment 2779 — VM nested-array exec access audit

## Goal

Audit execution of ordinary managed Array views and Procedure-backed array views. Confirm executable permission, readable element access, nested view-local snapshots, and Procedure identity-backed shared access are applied consistently.

## Audit findings

- `operatorExec` delegates Array execution to `scheduleExecObject`.
- `scheduleExecObject` uses `Array.ExecutableValues` for managed arrays, which allows ReadWrite, ReadOnly, and ExecuteOnly, but rejects NoAccess.
- `ExecutableValues` snapshots only the supplied view's visible elements, so nested offsets and lengths are respected.
- Procedure execution follows its separate shared-Identity permission path.
- Existing tests covered direct ExecuteOnly arrays and NoAccess rejection, but lacked a direct VM regression proving an ExecuteOnly nested ordinary view executes its own range while an independently restricted sibling remains isolated.
- Added one focused regression to the existing `vm/vm_test.go`; no new test file and no production change.

## Changes

- [x] Inspect exec dispatch and array/procedure expansion validation order.
- [x] Inventory existing executable-array, nested-view, and Procedure identity tests.
- [x] Add `TestExecRunsNestedExecuteOnlyArrayViewWithSiblingIsolation` to `vm/vm_test.go`.
- [x] Verify the regression checks view-relative element order, ExecuteOnly read denial, sibling NoAccess isolation, root/view access states, and cleared execution state.
- [x] Keep related tests in existing `vm/vm_test.go`; no new test file.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s` for the newly added regression. The earlier successful report predates this change; do not treat it as validation of this test.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive after test feedback.

## Constraints

- Commit directly to `main`.
- Ignore all CI results.
- Do not weaken existing assertions or make speculative production changes.

## Status

Implementation and regression test committed; awaiting test feedback. Approximately 85% complete.

- Test commit: `0f208aebd40c845558800cf002c01564932de566`.
