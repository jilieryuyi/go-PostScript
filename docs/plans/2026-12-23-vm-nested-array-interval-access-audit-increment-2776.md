# Increment 2776 — VM nested ordinary-array interval access audit

## Goal

Audit VM `getinterval` and `putinterval` behavior over nested ordinary Array views. Confirm permission checks, view-relative offsets, overlap handling, and failure atomicity remain consistent without conflating ordinary view-local access state with Procedure identity-backed shared access.

## Scope

- Trace `getinterval` and `putinterval` operator implementations and their object-layer calls.
- Verify getinterval requires a readable source and returns a view with the source view's current access mode.
- Verify putinterval checks destination writability and source readability before mutation, including overlapping nested views.
- Verify all offsets are relative to the supplied view, not its root backing array.
- Verify rejected operations preserve operand stack, source/destination contents, and access modes.
- Compare ordinary arrays with Procedure-backed array views, whose Identity access state is shared.

## Checklist

- [ ] Inspect operator implementations and helper validation order.
- [ ] Inventory matching tests in existing `vm/vm_test.go`.
- [ ] Cross-check ordinary nested views, restricted source/destination, overlap, empty ranges, and malformed payloads.
- [ ] Add only evidence-backed missing assertions to `vm/vm_test.go`; no new test file.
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
