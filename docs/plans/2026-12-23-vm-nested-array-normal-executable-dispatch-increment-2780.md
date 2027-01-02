# Increment 2780 — normal executable dispatch of nested ordinary Array views

## Goal

Audit the normal interpreter dispatch path for executable managed Array views, separately from the explicit PostScript `exec` operator. Confirm that nested ordinary views use their visible range and view-local execution permissions, and remain isolated from sibling view restrictions.

## Findings and changes

- [x] Inspect `scheduleObject` and confirm managed arrays use `Array.ExecutableValues`.
- [x] Confirm normal dispatch is a distinct entry path from `scheduleExecObject` used by explicit `exec`.
- [x] Identify the missing VM-level coverage for an ExecuteOnly nested view dispatched as an executable object without explicit `exec`.
- [x] Add `TestInterpreterRunsNestedExecuteOnlyExecutableArrayViewWithSiblingIsolation` to existing `vm/vm_test.go`.
- [x] Assert only view-relative elements are executed, while root/view/sibling access states remain independent.
- [x] User reported full `go test ./... -count=1 -v -timeout 300s` passed after this regression commit; validation complete, no rerun performed.
- [x] No production changes; related tests remain in existing `vm/vm_test.go`, no new test file.
- [x] Update `DEVELOPMENT_PLAN.md` and this archive.

## Constraints

- Commit directly to `main`.
- Ignore all CI results.

## Status

Completed; 100%.

- Test commit: `374aa7f441c7a100e094b517bb74785b1176854c`.
