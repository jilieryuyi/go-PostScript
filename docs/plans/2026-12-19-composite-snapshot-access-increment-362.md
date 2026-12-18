# Increment 362 — Composite snapshot access semantics

## Goal
Define the access-control contract for Array.Values, Array.ExecutableValues, String.Bytes, and String.ExecutableBytes. Confirm which access modes may obtain each snapshot, that denied requests fail without changing the object, and that snapshots already returned remain detached when the object's access mode is subsequently restricted.

## Checklist
- [ ] Add access/snapshot lifecycle tests to existing object/object_test.go only.
- [ ] Verify Array.Values succeeds for ReadWrite and ReadOnly, and rejects ExecuteOnly and NoAccess.
- [ ] Verify String.Bytes succeeds for ReadWrite and ReadOnly, and rejects ExecuteOnly and NoAccess.
- [ ] Verify Array.ExecutableValues succeeds for ReadWrite and ExecuteOnly, and rejects ReadOnly and NoAccess.
- [ ] Verify String.ExecutableBytes succeeds for ReadWrite and ExecuteOnly, and rejects ReadOnly and NoAccess.
- [ ] Verify rejected snapshot requests leave source contents and length unchanged.
- [ ] Verify snapshots obtained before SetAccess restrictions remain unchanged and detached from source storage.
- [ ] Verify a new snapshot request after restriction follows the object's current access mode.
- [ ] Verify nil receivers reject all four snapshot methods without panic.
- [ ] Keep assertions at the returned slice/byte-buffer level; do not imply deep cloning of nested Object values.
- [ ] Run gofmt, focused object tests, and go test ./... if an executable checkout is available; otherwise record validation as unverified.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md and record CI diagnostics.

## Scope
Test-only contract coverage; preserve the existing object/object_test.go test organization. No new test file or production API changes. CI runner infrastructure failures do not block development.
