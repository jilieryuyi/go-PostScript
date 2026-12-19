# Increment 555 — execution budget state integrity

- Date: 2026-12-19
- Branch: `main`
- Scope: protect the execution budget and monotonic step counter from registered operator callbacks.
- [x] Snapshot the execution budget and entry step count at Execute startup.
- [x] Validate budget immutability and monotonic/bounded step accounting after each operator dispatch.
- [x] Restore invalid budget/step mutations and report a deterministic integrity error.
- [x] Add grouped regression coverage in the existing `vm/vm_test.go`, including cleanup and interpreter reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Test files: existing `vm/vm_test.go`; no new test file.
