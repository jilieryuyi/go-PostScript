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
- [x] Record CI outcome: Go CI `50426152986` and Runner Diagnostic `50426153026` both failed; job details expose no steps or log URLs. No test output or root cause is available, so no test pass/fail conclusion is inferred.
- Test files: existing `vm/vm_test.go`; no new test file.
