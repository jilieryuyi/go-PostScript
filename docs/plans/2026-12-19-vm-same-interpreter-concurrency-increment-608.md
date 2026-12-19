# Increment 608 — same-interpreter concurrent and callback-driven reentry isolation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; GitHub Actions failed without actionable diagnostics; local validation unavailable
- Module: vm
- Scope: verify that the shared execution guard rejects concurrent/reentrant calls made through the same Interpreter instance without touching its in-flight execution stack.
- Rationale: Existing tests cover concurrent calls through two Interpreter instances sharing one context. The same-instance path additionally shares the exact same ExecutionStack object; a rejected second call must not clear or otherwise disturb the first call's pending objects.
- Test placement: extend the existing execution guard tests in `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] Blocked the first execution inside an operator while a later program object remained pending.
  - [x] Attempted Execute concurrently through the same Interpreter instance and verified the in-progress error.
  - [x] Verified the rejected call did not clear, append to, or mutate the first call's execution stack or operand state.
  - [x] Released the first call and verified it completed in source order with no pending work.
  - [x] Reused the same Interpreter successfully after release.
  - [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed.
  - [x] GitHub Actions runs `50434952671` (Go CI) and `50434952632` (Runner Diagnostic) both completed with failure. No actionable test/formatting diagnostic was available in the run summary; root cause is unconfirmed. CI failure does not block subsequent increments.

- Test commit: `d34bf9e565242abb82fd1b399cf062c3d4ae228d`.
