# Increment 2764 — array and string length metadata across access modes

## Context

Increment 2761 established that dictionary length/capacity are public metadata, and Increment 2763 applied the same distinction to procedure-array length. The ordinary managed Array and String branches of `arrayLength` also read only their stored length, without inspecting elements or bytes. This increment adds an explicit regression matrix so future access-control changes cannot accidentally gate metadata queries or weaken content-read restrictions.

## Scope

- Verify `length` succeeds for Array and String objects in ReadWrite, ReadOnly, ExecuteOnly, and NoAccess modes.
- Verify `get` still succeeds only for ReadWrite and ReadOnly and fails atomically for ExecuteOnly and NoAccess.
- Verify length returns byte count for strings and element count for arrays.
- Keep tests in existing `vm/vm_test.go`; no production code change and no new test file.
- Develop directly on `main`; do not rerun the user's already-completed full suite. Ignore CI.

## Status

- [x] Audited the Array and String branches of `arrayLength`: both use Len metadata and do not read contents.
- [x] Added `TestArrayAndStringLengthMetadataAvailableAcrossAccessModes`, covering both types and all four access modes.
- [x] Verified in the regression that `get` remains available for ReadWrite/ReadOnly and rejected atomically for ExecuteOnly/NoAccess.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun it here.
- Test commit: `e136ec33d8a2eaa146a7b451f878635d1c4b4e2f`.
- Completion: regression coverage committed; runtime validation pending (about 90%).

## Constraints

Keep tests in `vm/vm_test.go`. Do not add files beyond this plan document. Ignore CI results.
