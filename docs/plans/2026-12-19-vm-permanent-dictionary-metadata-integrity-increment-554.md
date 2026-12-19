# Increment 554 — permanent dictionary metadata integrity

- Date: 2026-12-19
- Branch: `main`
- Scope: preserve the identity of `SystemDictionary` and `UserDictionary` across operator callbacks.
- [x] Audit Execute's stack-identity snapshot and deferred rollback.
- [x] Snapshot permanent dictionary metadata at Execute entry.
- [x] Detect metadata replacement during the execution loop and at deferred cleanup.
- [x] Restore original metadata pointers and roll back dictionary-stack entries on integrity failure.
- [x] Add grouped regression coverage in `vm/vm_test.go` for callback mutation, rollback, and interpreter reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Test files: existing `vm/vm_test.go`; no new test file.
