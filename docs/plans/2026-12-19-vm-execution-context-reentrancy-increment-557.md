# Increment 557 — execution-context reentrancy guard

- Date: 2026-12-19
- Branch: `main`
- Scope: reject nested Execute calls that share an active ExecutionContext, regardless of Interpreter identity.
- [x] Add an unexported in-progress state to ExecutionContext.
- [x] Reject same-interpreter and cross-interpreter reentry with a stable error before mutating execution stacks.
- [x] Clear the in-progress state through deferred cleanup on success, returned errors, and panics.
- [x] Add grouped regression coverage in existing `vm/vm_test.go` for same/different Interpreter reentry and sequential reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Test files: existing `vm/vm_test.go`; no new test file.
