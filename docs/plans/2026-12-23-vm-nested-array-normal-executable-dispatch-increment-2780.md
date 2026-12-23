# Increment 2780 — normal executable dispatch of nested ordinary Array views

## Goal

Audit the normal interpreter dispatch path for executable managed Array views, separately from the explicit PostScript `exec` operator. Confirm that nested ordinary views use their visible range and view-local execution permissions, and remain isolated from sibling view restrictions.

## Scope

- Trace `scheduleObject` for executable Array objects.
- Distinguish normal executable-array dispatch from `scheduleExecObject` used by explicit `exec`.
- Verify ExecuteOnly nested ordinary views are executable but not ordinarily readable.
- Verify NoAccess sibling views do not affect the target view or root access state.
- Preserve Procedure identity-backed execution semantics.

## Checklist

- [x] Inspect `scheduleObject` and confirm managed arrays use `Array.ExecutableValues`.
- [x] Confirm normal dispatch is a distinct entry path from explicit `exec`.
- [x] Identify missing VM-level coverage for an ExecuteOnly nested view dispatched as an executable object without explicit `exec`.
- [x] Add `TestInterpreterRunsNestedExecuteOnlyExecutableArrayViewWithSiblingIsolation` to existing `vm/vm_test.go`.
- [x] Assert only view-relative elements are executed, and root/view/sibling access modes remain independent.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s` after this regression commit.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive after test feedback.

## Constraints

- Commit directly to `main`.
- Keep related tests in existing `vm/vm_test.go`; no new test file.
- No production changes unless a concrete defect is established.
- Ignore all CI results and do not rerun user-reported successful full tests.

## Status

Regression committed; awaiting test feedback. Approximately 85% complete.

- Test commit: `374aa7f441c7a100e094b517bb74785b1176854c`.
