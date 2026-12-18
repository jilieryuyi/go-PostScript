# Increment 432 — Nested Slice access non-escalation

## Goal
Make the non-escalation contract explicit and symmetric for nested Array and String slice views.

## Audit
- Existing coverage checks ReadOnly slice inheritance and some monotonic restrictions, but does not consistently assert that both child and grandchild views reject an attempted upgrade to ReadWrite.
- The public contract is that Slice copies the current access mode and SetAccess only permits further restriction.

## Changes
- Add TestCompositeSliceAccessCannotBeElevatedAcrossNestedViews in object/object_test.go.
- For both Array and String, restrict the root to ReadOnly, create child and grandchild views, and assert both inherit ReadOnly.
- Attempt to raise each view to ReadWrite and assert rejection.
- Attempt writes through each view and assert rejection; verify root storage remains unchanged.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing slice permission inheritance and monotonicity coverage.
- [x] Add symmetric Array/String nested-view non-escalation regression coverage.
- [x] Verify child and grandchild cannot elevate to ReadWrite.
- [x] Verify rejected escalation leaves backing storage unchanged.
- [x] Keep tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Validation targets
- ReadOnly root produces ReadOnly child and grandchild views.
- Neither nested view can elevate its access to ReadWrite.
- Rejected writes do not mutate the shared root storage.
