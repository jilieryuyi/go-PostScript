# Increment 3631 — ArrayView access modes and backing storage

- [x] Cover ArrayView construction for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- [x] Verify read/write/execute permissions match each requested access mode.
- [x] Verify the view aliases caller-provided backing storage in both mutation directions where permitted.
- [x] Verify invalid access modes return a nil view and an error.
- [x] Reuse object/object_test.go; no production change and no new test file.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
