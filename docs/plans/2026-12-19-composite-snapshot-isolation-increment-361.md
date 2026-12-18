# Increment 361 — Composite snapshot isolation

## Goal
Strengthen the observable copy contract of Array.Values and String.Bytes: each returned slice is detached from the composite object's backing storage, and separately requested snapshots are independent of one another. Distinguish snapshots from Slice views without implying recursive/deep cloning of values stored inside Object.

## Checklist
- [ ] Add snapshot-isolation tests to existing object/object_test.go only.
- [ ] Array.Values: mutate source after taking a snapshot and verify the snapshot remains unchanged.
- [ ] Array.Values: mutate one snapshot and verify the source and a second snapshot remain unchanged.
- [ ] Array.Values from a slice view: verify returned snapshot is detached from both the view and root array in both mutation directions.
- [ ] String.Bytes: mutate source after taking a snapshot and verify the snapshot remains unchanged.
- [ ] String.Bytes: mutate one snapshot and verify the source and a second snapshot remain unchanged.
- [ ] String.Bytes from a slice view: verify returned bytes are detached from both view and root string in both mutation directions.
- [ ] Verify empty snapshots are valid, independent zero-length results.
- [ ] Keep assertions at the slice/byte-buffer level; do not claim deep cloning of reference-bearing values nested inside Object.
- [ ] Run gofmt, focused object tests, and go test ./... if an executable checkout is available; otherwise record validation as unverified.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md and record CI diagnostics.

## Scope
Test-only clarification of Values/Bytes copy semantics. Keep tests in object/object_test.go; no new test file and no production API changes. CI runner infrastructure failures do not block development.
