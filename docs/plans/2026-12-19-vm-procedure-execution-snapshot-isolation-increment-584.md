# Increment 584 — procedure execution snapshot isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [x] Add a regression in the existing `vm/vm_test.go` proving procedure execution copies its body into pending execution work before invoking the first operator.
- [x] During execution, mutate the original procedure's later child through a registered operator.
- [x] Assert the scheduled child retains its original value while the procedure source reflects the mutation.
- [x] Assert both operand and execution stacks are clean after successful execution.
- [x] Keep the regression in the existing VM test file; no new test file and no production change without a demonstrated defect.
- [ ] Local `gofmt`, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no pass is claimed.
- [x] Checked CI status after test commit: `state=pending`, `total_count=0`; no workflow runs or status checks are visible yet.

- Test commit: `3f8fe6646c38c61af4627c4484d384c65ed13d87`.
