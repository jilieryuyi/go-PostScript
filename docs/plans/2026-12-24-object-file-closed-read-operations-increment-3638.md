# Increment 3638 — Closed File read-side operation validation

- [x] Inspect File lifecycle methods and existing post-Close regression coverage.
- [x] Extend TestFileObjectAccessAndLifecycle in object/object_test.go to verify BytesAvailable() after Close returns -1 and the closed-file error.
- [x] Verify UnreadByte() after Close returns the closed-file error rather than a generic unread-state error.
- [x] Keep regression assertions in the existing lifecycle test; no new test file.
- [ ] Await user-reported `go test ./... -json -timeout=300s` result; ignore all CI results.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
