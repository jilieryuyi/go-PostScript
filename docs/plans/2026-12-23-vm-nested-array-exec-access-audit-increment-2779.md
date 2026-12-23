# Increment 2779 — VM nested-array exec access audit

## Goal

Audit execution of ordinary managed Array views and Procedure-backed array views. Confirm executable permission, readable element access, nested view-local snapshots, and Procedure identity-backed shared access are applied consistently.

## Audit findings

- `operatorExec` delegates Array execution to `scheduleExecObject`.
- `scheduleExecObject` uses `Array.ExecutableValues` for managed arrays, which allows ReadWrite, ReadOnly, and ExecuteOnly, but rejects NoAccess.
- `ExecutableValues` snapshots only the supplied view's visible elements, so nested offsets and lengths are respected.
- Procedure execution follows its separate shared-Identity permission path.
- A VM regression now proves an ExecuteOnly nested ordinary view executes only its visible range even when an independently aliased sibling view is NoAccess.

## Changes

- [x] Inspect exec dispatch and array/procedure expansion validation order.
- [x] Inventory existing executable-array, nested-view, and Procedure identity tests.
- [x] Add `TestExecRunsNestedExecuteOnlyArrayViewWithSiblingIsolation` to `vm/vm_test.go`.
- [x] Verify the regression checks view-relative element order, ExecuteOnly read denial, sibling NoAccess isolation, root/view access states, and cleared execution state.
- [x] Keep related tests in existing `vm/vm_test.go`; no new test file.
- [x] User reported full `go test ./... -count=1 -v -timeout 300s` passed after the new regression was committed; no rerun performed.
- [x] Update `DEVELOPMENT_PLAN.md` and this archive.

## Constraints

- Commit directly to `main`.
- Ignore all CI results.
- No production change was needed.

## Status

Completed; 100%.

- Test commit: `0f208aebd40c845558800cf002c01564932de566`.
