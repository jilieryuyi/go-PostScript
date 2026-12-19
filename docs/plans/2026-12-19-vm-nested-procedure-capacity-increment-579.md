# Increment 579 — exact-capacity and nested procedure expansion

- Date: 2026-12-19
- Branch: `main`
- [x] Verified procedure expansion succeeds when it exactly fills the execution-stack capacity.
- [x] Verified nested procedure expansion succeeds when it exactly fills the remaining capacity while a sibling remains pending.
- [x] Verified nested expansion overflow is rejected without losing the pending operand procedure; pending execution siblings are cleared.
- [x] Verified execution guard release, expected step accounting, and interpreter reuse after nested expansion overflow.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430216965` and Runner Diagnostic run `50430216939` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Implementation commit: `11fe87e68161e155cf10de49519c873a48c2cc71`.