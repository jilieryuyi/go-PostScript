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
- [x] CI checked: Go CI run `50431159429` and Runner Diagnostic run `50431159380` both failed; both job records expose `steps=null` and `logs_url=null`. No Go test output or actionable root cause is available; CI failure does not block continued development.

- Test commit: `3f8fe6646c38c61af4627c4484d384c65ed13d87`.
