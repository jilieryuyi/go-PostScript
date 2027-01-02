# Increment 582 — executable string snapshot isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [x] Add a regression in the existing `vm/vm_test.go` proving `exec` parses an executable string from a detached source snapshot.
- [x] During execution, mutate the original backing `object.String` through a registered operator.
- [x] Assert already-scheduled instructions retain the original parsed value while the source string reflects the mutation.
- [x] Keep tests grouped in the VM module; do not add a new test file.
- [ ] Review formatting and run `go test ./vm`, `go test ./...`, and `go test -race ./vm` when an executable Go environment is available. Do not claim unrun tests passed.
- [x] Checked CI: Go CI run `50430741925` and Runner Diagnostic run `50430741727` both failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. CI failure does not block the next increment.
- Implementation scope: test-only; no production defect was exposed.
- Test commit: `ed5c8a1a00f7fcef594737d16b880775a1ff4f3a`.
- [ ] Local gofmt, `go test ./vm`, `go test ./...`, and `go test -race ./vm` remain unexecuted; no pass is claimed.
