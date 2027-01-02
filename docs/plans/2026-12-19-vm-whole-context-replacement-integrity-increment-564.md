# Increment 564 — whole-context replacement integrity

- Date: 2026-12-19
- Branch: `main`
- [x] Audit callback mutation paths for whole-value `ExecutionContext` assignment.
- [x] Add a non-zero-sized shared logical identity token to `ExecutionContext`; shallow copies preserve the token while independently created contexts receive distinct tokens.
- [x] Pin the context identity on each Interpreter and validate it at Execute admission.
- [x] Detect callback-time context identity replacement, restore the original token, and return a dedicated integrity error.
- [x] Restore the pinned context identity during deferred cleanup, including panic unwinding.
- [x] Add grouped regression coverage in `vm/vm_test.go` for whole-context replacement, nested execution through a second Interpreter, restoration of runtime stack/guard identity, and subsequent reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection, no pass claimed.
- [x] Record CI outcome: Go CI `50427925728` / `50428002387` and Runner Diagnostic `50427925677` / `50428002474` failed. Jobs exposed `steps=null` and `logs_url=null`; explicit log retrieval returned `BlobNotFound`. The failure cause and Go test result are unknown; no test pass/failure is inferred.
- Test organization: reuse `vm/vm_test.go`; no new test file.
