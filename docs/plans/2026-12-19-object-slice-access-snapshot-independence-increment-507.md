# Increment 507 — Slice access snapshot and independent restriction semantics

## Goal
Make the existing permission contract explicit: a Slice captures the source object's access mode at creation; later SetAccess calls restrict only that particular view and do not retroactively mutate ancestors, siblings, or already-created descendants. New nested slices inherit the access mode of the view from which they are created.

## Checklist
- [x] Inspect Array/String access fields and Slice construction.
- [x] Inspect existing tests for monotonic restrictions and parent/child independence.
- [x] Confirm the implementation intentionally stores access by value per view.
- [x] Add Array regression coverage for source restriction after view creation and inherited restrictions on subsequently created views.
- [x] Add String regression coverage for the same contract.
- [x] Verify independent child restrictions do not rewrite parent or pre-existing descendant permissions.
- [x] Reuse object/object_test.go; no new test file.
- [ ] Run gofmt on object/object_test.go.
- [ ] Run go test ./object.
- [ ] Run go test ./vm.
- [ ] Run go test ./....

## Expected semantics
- Slice creation copies the source view's current Access value.
- Restricting a parent later does not retroactively alter an existing view.
- A slice created after restriction inherits that restricted mode and cannot elevate it.
- Restricting one view does not change its parent or an already-created descendant.
- Restrictions are monotonic within each individual view.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block development; record observed metadata without inferring causes from missing logs.

## Current verification
- Source inspection confirms Array and String hold Access by value and Slice copies that value.
- Existing tests already assert parts of the independent-view contract; this increment adds direct paired Array/String regression coverage.
- Local gofmt and Go tests have not yet been executed.
- CI for test commit f0522b23a2ad0e0eac0cc3fc0c5ab70bc2c3c7cc: Go CI Run 50413099316 and Runner Diagnostic Run 50413099386 both failed. Job records show steps=null and logs_url=null; root cause is unknown.
