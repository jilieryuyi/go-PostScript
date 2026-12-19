# Increment 582 — executable string snapshot isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [x] Add a regression in the existing `vm/vm_test.go` proving `exec` parses an executable string from a detached source snapshot.
- [x] During execution, mutate the original backing `object.String` through a registered operator.
- [x] Assert already-scheduled instructions retain the original parsed value while the source string reflects the mutation.
- [x] Keep tests grouped in the VM module; do not add a new test file.
- [ ] Review formatting and run `go test ./vm`, `go test ./...`, and `go test -race ./vm` when an executable Go environment is available. Do not claim unrun tests passed.
- [ ] Record CI outcomes separately; CI startup/logging failures do not block the next increment.
- Implementation scope: test-only; no production defect was exposed.
- Test commit: `ed5c8a1a00f7fcef594737d16b880775a1ff4f3a`.
- [ ] Runtime test execution and CI outcome pending.
