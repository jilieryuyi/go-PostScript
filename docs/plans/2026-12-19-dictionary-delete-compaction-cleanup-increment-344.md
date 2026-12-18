# Increment 344 — Dictionary Delete compaction and reference cleanup

## Goal
Strengthen the deletion invariant for insertion-ordered dictionaries: deleting an entry from the middle must preserve the relative order of survivors, release the vacated tail slot, return the removed value without cloning it, and allow subsequent deletion/reinsertion without stale associations.

## Checklist
- [x] Add one focused test to the existing `object/object_test.go`; do not create another test file.
- [x] Build a dictionary with several entries, including composite values with distinct pointers.
- [x] Delete a middle entry and verify survivor order, length, returned value identity, and that the vacated final backing-array slot is the zero `Entry`.
- [x] Delete the first and last remaining entries to cover compaction boundaries and repeated tail clearing.
- [x] Reinsert a deleted key and verify it is appended at the end rather than restoring its old position; verify no stale composite reference remains in active entries.
- [ ] Run gofmt and focused object tests if an execution environment is available; otherwise explicitly mark runtime validation unverified.
- [ ] Run `go test ./...` when possible; CI runner startup failures are non-blocking and must not stop the next increment.

## Scope constraints
- No production behavior change is planned; this increment validates the existing `Delete` implementation's copy-and-zero behavior.
- Keep all dictionary tests together in `object/object_test.go`.
- Archive this plan and update development status/log with explicit completion and verification states.
