# Increment 583 — exec string stack-capacity atomicity

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [ ] Add a regression in the existing `vm/vm_test.go` for a valid executable string whose parsed object batch exceeds the remaining execution-stack capacity.
- [ ] Verify `exec` returns `ErrStackOverflow` without consuming the source string or scheduling a partial parsed prefix.
- [ ] Verify the execution stack is clean after failure and the source string remains unchanged.
- [ ] Keep the test in the existing VM module test file; do not add a new test file or production code without a demonstrated defect.
- [ ] Run `gofmt`, `go test ./vm`, `go test ./...`, and `go test -race ./vm` when an executable Go environment is available; do not claim unrun tests passed.
- [ ] Record CI outcomes; CI startup/logging failures do not block the next increment.
