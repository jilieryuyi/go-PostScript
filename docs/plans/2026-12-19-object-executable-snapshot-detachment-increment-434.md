# Increment 434 — Executable snapshot detachment and view scope

## Goal
Prove executable Array/String snapshots are detached copies and that view snapshots expose only the view's selected range.

## Audit
- Array.ExecutableValues and String.ExecutableBytes return copied backing slices.
- Slice views share their parent backing storage, so regression tests must distinguish view aliasing from snapshot isolation.
- ExecuteOnly composites cannot create new Slice views; this increment creates views before independently restricting them to ExecuteOnly.

## Changes
- Add TestCompositeExecutableSnapshotsAreDetachedAndViewScoped in object/object_test.go.
- Mutate root and view snapshots and verify subsequent snapshots remain unchanged.
- Verify Array and String view snapshots contain only their selected range.
- Verify ExecuteOnly views reject mutation.
- No production code changes and no new test files.

## Checklist
- [x] Inspect executable snapshot implementations.
- [x] Test detached Array root snapshots.
- [x] Test detached String root snapshots.
- [x] Test Array and String view range boundaries.
- [x] Test snapshot mutation cannot mutate backing storage.
- [x] Test ExecuteOnly view mutation is rejected.
- [x] Update cumulative plan, status, log, and this archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
