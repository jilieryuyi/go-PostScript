# Increment 562 — execution guard identity integrity

- Date: 2026-12-19
- Branch: `main`
- Scope: ensure an operator callback cannot replace the shared execution guard that admitted the current Execute call.
- [x] Capture the admitted guard identity for the complete Execute lifecycle.
- [x] Detect callback-time replacement of `ExecutionContext.executionGuard`, restore the original pointer, and return a dedicated integrity error.
- [x] Restore the original guard during deferred cleanup as a final safety net.
- [x] Add grouped regression coverage to the existing `vm/vm_test.go`; verify error, guard identity restoration, guard release, execution-stack cleanup, and interpreter reuse.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; execution is not available through the current GitHub connection and no pass is claimed.
- [x] Record CI outcome: Go CI run `50427569793` and Runner Diagnostic run `50427569779` both failed for test commit `ed50f479`; job records expose `steps=null` and `logs_url=null`. No Go test output or actionable root cause is available, so the failure is not attributed to this change.
- Test organization: reuse `vm/vm_test.go`; no new test file.
