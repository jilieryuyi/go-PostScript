# Increment 2782 — nested executable-array execution budget audit

## Goal

Audit execution-budget exhaustion while nested executable arrays are being expanded and run. Confirm completed work remains accounted, pending sibling work is discarded, context resources are restored, and the same interpreter can resume after the caller grants additional budget.

## Scope

- Trace per-object step charging in the Execute loop and nested array scheduling.
- Verify exhaustion preserves already completed operand effects but does not execute later siblings.
- Verify execution stack contents/backing slots are cleared and context attachment/guard are restored.
- Verify steps are monotonic across failed Execute calls and budget extension.
- Verify interpreter reuse does not repeat completed objects or lose pending program work that was never started.
- Compare managed nested arrays and callback-triggered budget exhaustion.

## Checklist

- [ ] Inspect Execute step charging, budget exhaustion handling, and deferred cleanup.
- [x] Inventory existing callback budget, nested expansion overflow, and interpreter reuse tests in `vm/vm_test.go`.
- [x] Identify the nested-array boundary where the outer array, prefix, nested array, and first nested child consume the exact budget before the next nested child dispatch.
- [x] Add `TestExecuteNestedArrayBudgetExhaustionPreservesProgressAndAllowsReuse` to existing `vm/vm_test.go`; no new test file.
- [ ] Avoid production changes unless a concrete accounting/cleanup defect is established.
- [x] Regression committed; focused/full test execution is delegated to the user's reported test feedback.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not repeat an already reported successful run.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive with exact status/progress.

## Constraints

- Commit directly to `main`.
- Keep related tests in existing `vm/vm_test.go`; no new test file.
- Ignore all CI results.
- Do not weaken assertions or make speculative changes.

## Status

Regression committed; awaiting user test feedback. Approximately 90% complete.

- Test commit: `2679cd9c1b3b630714220b8138bebd006aca1bcc`.
