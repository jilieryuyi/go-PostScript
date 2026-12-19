# Increment 582 — executable string snapshot isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [ ] Add a regression in the existing `vm/vm_test.go` proving `exec` parses an executable string from a detached source snapshot.
- [ ] During execution, mutate the original backing `object.String` through a registered operator.
- [ ] Assert already-scheduled instructions retain the original parsed value while the source string reflects the mutation.
- [ ] Keep tests grouped in the VM module; do not add a new test file.
- [ ] Review formatting and run `go test ./vm`, `go test ./...`, and `go test -race ./vm` when an executable Go environment is available. Do not claim unrun tests passed.
- [ ] Record CI outcomes separately; CI startup/logging failures do not block the next increment.
- Implementation scope: test-only unless the regression exposes a concrete production defect.
