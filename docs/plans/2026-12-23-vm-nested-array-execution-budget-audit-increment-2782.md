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
- [ ] Inventory existing callback budget, nested expansion overflow, and interpreter reuse tests in `vm/vm_test.go`.
- [ ] Identify any untested nested executable-array budget boundary.
- [ ] Add only evidence-backed assertions to existing `vm/vm_test.go`; no new test file.
- [ ] Avoid production changes unless a concrete accounting/cleanup defect is established.
- [ ] Run focused VM tests only if source/tests change.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not repeat an already reported successful run.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive with exact status/progress.

## Constraints

- Commit directly to `main`.
- Keep related tests in existing `vm/vm_test.go`; no new test file.
- Ignore all CI results.
- Do not weaken assertions or make speculative changes.

## Status

Planned; 0% complete.
