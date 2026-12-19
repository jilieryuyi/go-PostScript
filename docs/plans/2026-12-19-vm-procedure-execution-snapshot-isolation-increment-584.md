# Increment 584 — procedure execution snapshot isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [ ] Add a regression in the existing `vm/vm_test.go` proving procedure execution copies its body into pending execution work before invoking the first operator.
- [ ] During execution, mutate the original procedure's later child through a registered operator.
- [ ] Assert the scheduled child retains its original value while the procedure source reflects the mutation.
- [ ] Assert both operand and execution stacks are clean after successful execution.
- [ ] Keep the regression in the existing VM test file; no new test file and no production change without a demonstrated defect.
- [ ] Run `gofmt`, `go test ./vm`, `go test ./...`, and `go test -race ./vm` when an executable Go environment is available; do not claim unrun tests passed.
- [ ] Record CI results and diagnostics; CI failures do not block the next increment.
