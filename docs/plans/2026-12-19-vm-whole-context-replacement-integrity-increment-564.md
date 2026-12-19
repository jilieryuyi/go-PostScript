# Increment 564 — whole-context replacement integrity

- Date: 2026-12-19
- Branch: `main`
- [x] Audit callback mutation paths for whole-value `ExecutionContext` assignment.
- [x] Add a shared logical identity token to `ExecutionContext`; shallow copies preserve the token while independently created contexts receive distinct tokens.
- [x] Pin the context identity on each Interpreter and validate it at Execute admission.
- [x] Detect callback-time context identity replacement, restore the original token, and return a dedicated integrity error.
- [x] Restore the pinned context identity during deferred cleanup, including panic unwinding.
- [x] Add grouped regression coverage in `vm/vm_test.go` for whole-context replacement, nested execution through a second Interpreter, restoration of runtime stack/guard identity, and subsequent reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection, no pass claimed.
- [ ] Record CI outcome for the test commit; no push workflow run was returned at the initial check.
- Test organization: reuse `vm/vm_test.go`; no new test file.
