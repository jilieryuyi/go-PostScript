# Increment 575 — distinct concurrent registrations and execution failure isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Added concurrent registration coverage for 240 unique operator names across 12 workers.
- [x] Verified complete membership, deterministic sorted enumeration, and execution results for every registered callback.
- [x] Verified duplicate registration rejection preserves the original callback implementation.
- [x] Verified callback errors are returned without removing registrations.
- [x] Verified callback panics are recovered and later operator execution remains possible.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429624829` and Runner Diagnostic run `50429624775` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Implementation commit: `1098c73305e65bc867c03fcb852b1b5d4ac7707b`.
