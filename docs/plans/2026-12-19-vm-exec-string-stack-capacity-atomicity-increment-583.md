# Increment 583 — exec string stack-capacity atomicity

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [x] Add a regression in the existing `vm/vm_test.go` for a valid executable string whose parsed object batch exceeds the remaining execution-stack capacity.
- [x] Verify `exec` returns `ErrStackOverflow` without consuming the source string or scheduling a partial parsed prefix.
- [x] Verify the execution stack is clean after failure and the source string remains unchanged.
- [x] Keep the test in the existing VM module test file; do not add a new test file or production code without a demonstrated defect.
- [ ] Local `gofmt`, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no pass is claimed.
- [x] Checked commit status; no workflow runs or status checks have been reported yet (`state=pending`, `total_count=0`).

- Test commit: `019e3c5b77e4520da8d9e7a2dd5dddd83629572d`.
