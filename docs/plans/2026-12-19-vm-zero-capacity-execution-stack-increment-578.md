# Increment 578 — zero-capacity interpreter execution-stack boundary

- Date: 2026-12-19
- Branch: `main`
- [x] Verified an empty program succeeds with a zero-capacity execution stack.
- [x] Verified a non-empty program fails atomically with ErrStackOverflow before operand or execution budget mutation.
- [x] Verified failed initial scheduling leaves the execution stack empty and releases the execution guard.
- [x] Verified the same interpreter remains reusable after the scheduling failure.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50430030824` and Runner Diagnostic run `50430030821` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Implementation commit: `51bfe3059c2fd5c0bdad14e7dcb91b14807a66a1`.