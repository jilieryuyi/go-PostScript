# Increment 2777 — VM nested-array aload/astore access audit

## Goal

Audit `aload` and `astore` over nested managed Array views. Confirm readable/writable access checks, view-relative element ordering, stack-capacity preflight, target-reference preservation, and failure atomicity.

## Scope

- Trace `operatorAload` and `operatorAstore` plus runtime array helpers.
- Verify aload rejects ExecuteOnly/NoAccess arrays before stack mutation and expands only the supplied view's elements in order.
- Verify astore rejects non-writable views before consuming values or changing backing storage.
- Verify stack overflow/underflow and malformed payload failures preserve operands and backing slots.
- Distinguish ordinary view-local access snapshots from Procedure identity-backed shared access.
- Compare implementation with existing nested managed-array view tests in `vm/vm_test.go`.

## Checklist

- [ ] Inspect aload/astore implementation and helper validation order.
- [ ] Inventory existing nested-view tests and identify any missing assertions.
- [ ] Add only evidence-backed regression assertions to existing `vm/vm_test.go`; no new test file.
- [ ] Avoid production changes unless a concrete semantic defect is established.
- [ ] Run focused VM tests only if source/tests change.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not repeat an already reported successful run.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive with exact status/progress.

## Constraints

- Commit directly to `main`.
- Keep related tests grouped in the existing module test file.
- Ignore all CI results.
- Do not weaken existing assertions or make speculative changes.

## Status

Planned; 0% complete.
