# Increment 3637 — Closed File empty-buffer write validation

- [x] Inspect File lifecycle coverage and confirm zero-length Read after Close already checks closed-state precedence.
- [x] Extend TestFileObjectAccessAndLifecycle in object/object_test.go to verify Write(nil) after Close returns the closed-file error.
- [x] Verify WriteDiscardingUnread(nil) after Close also returns the closed-file error.
- [x] Keep regression assertions in the existing lifecycle test; no new test file.
- [x] User-reported validation: `go test ./... -json -timeout=300s` — all tests passed.
- **Status: COMPLETE / 100%.**
- CI results are intentionally ignored.
