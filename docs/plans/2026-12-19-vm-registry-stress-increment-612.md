# Increment 612 — concurrent registry stress and callback error isolation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without actionable diagnostics; local validation unavailable
- Module: vm
- Scope: stress concurrent distinct-name registration, registry observation, and execution while callbacks return ordinary errors; verify callback failures do not corrupt registry state or prevent subsequent successful dispatch.
- Existing coverage reviewed: prior increments cover duplicate registration, concurrent readers, nested callbacks, panic recovery, zero-value initialization, and basic callback errors. This increment focuses on sustained overlap and per-call failure isolation.
- Test placement: extend `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] 16 concurrent workers registered distinct names while observing the shared registry.
  - [x] Each worker executed callbacks with its own ExecutionContext.
  - [x] Ordinary callback errors preserved errors.Is identity and consumed one step per dispatch.
  - [x] A subsequent successful execution on the same context succeeded while budget remained.
  - [x] Final registry enumeration was checked for sorted order and all 32 expected names.
  - [ ] GitHub Actions runs `50435922025` (Go CI) and `50435921964` (Runner Diagnostic) completed with failure; their summaries provide no actionable root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block subsequent development.

- Test commit: `eddeaea1b851596573aaa035e1e58e1e16c8dc47`.
