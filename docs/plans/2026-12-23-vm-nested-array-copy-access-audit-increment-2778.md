# Increment 2778 — VM nested-array copy access audit

## Goal

Audit array `copy` over nested managed Array views. Confirm source readability, destination writability/capacity, overlap snapshot behavior, destination reference preservation, and separation between ordinary view-local permissions and Procedure identity-backed permissions.

## Scope

- Trace the array branch of `operatorCopy` and its runtime array helpers.
- Verify destination write permission is checked before source content reads.
- Verify source read permission and destination length are validated before any mutation or operand consumption.
- Verify overlapping source/destination views use a stable source snapshot.
- Verify nested offsets and lengths are relative to the supplied views.
- Compare ordinary managed arrays with Procedure-backed arrays and inline arrays.

## Checklist

- [ ] Inspect implementation and validation order.
- [ ] Inventory existing array-copy and nested-view copy tests in `vm/vm_test.go`.
- [ ] Cross-check source/destination access failures, overlap, bounds, and operand/backing atomicity.
- [ ] Add only evidence-backed missing assertions to existing `vm/vm_test.go`; no new test file.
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
