# Increment 2781 — VM executable-array nested expansion atomicity

## Goal

Audit rollback and failure atomicity when executable arrays recursively expand and a nested array fails due to access restrictions, capacity exhaustion, or malformed contents.

## Audit findings

- `pushExecutionObjects` checks the complete batch capacity before appending, and reverses only the physical stack storage so pop order remains source order.
- `scheduleObject` uses `ExecutableValues` to snapshot managed-array contents before scheduling. A nested array is expanded only when it reaches the top of the execution stack.
- `Execute` defers execution-stack clearing and context-stack detachment. The cleanup clears the entire execution-stack backing storage, releases the execution guard, and preserves already completed operand effects for ordinary language errors.
- Nested managed-array expansion overflow was already covered by `TestExecuteNestedManagedArrayExpansionOverflowRestoresOperandAndCallerStack`, including caller-owned stack restoration and interpreter reuse.
- Malformed executable-array dispatch and direct NoAccess exec failures were covered, but a nested NoAccess child after earlier siblings had been scheduled lacked a regression proving pending sibling work is discarded while completed operand effects remain inspectable.
- Added `TestExecuteNestedNoAccessArrayExpansionClearsPendingWorkAndAllowsReuse` to the existing `vm/vm_test.go`.

## Changes

- [x] Inspect `pushExecutionObjects`, `scheduleObject`, nested array expansion, and Execute deferred cleanup.
- [x] Inventory existing nested overflow, malformed-array, NoAccess, and interpreter-reuse tests.
- [x] Add a nested NoAccess regression with a completed prefix and a later pending sibling.
- [x] Assert pending execution work and backing slots are cleared, completed operand effects remain, context attachment/guard are restored, and the same interpreter can be reused.
- [x] Reuse existing `vm/vm_test.go`; no new test file.
- [x] No production code change; existing nested overflow and malformed-payload behavior remains unchanged.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s` after this regression commit.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive after test feedback.

## Constraints

- Commit directly to `main`.
- Ignore all CI results.
- Do not rerun user-reported successful full tests.

## Status

Regression committed; awaiting test feedback. Approximately 90% complete.

- Test commit: `feeee8613ada791febfded2328671030c7061c6d`.
