# Increment 572 — concurrent operator registration and execution

- Date: 2026-12-19
- Branch: `main`
- [x] Add a grouped VM regression test that concurrently registers uniquely named operators and immediately executes each newly registered operator.
- [x] Give each worker an independent ExecutionContext so the test isolates registry synchronization from execution-context sharing.
- [x] Verify each callback result and the final registry size.
- [x] Keep the test in the existing `vm/vm_test.go`; avoid creating multiple small test files.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [ ] Record CI outcome.
- Implementation commit: `9924373cf3345b3e74b25dc7e7d8f1df97bd91a3`.
