# Increment 577 — execution stack atomicity and reference cleanup

- Date: 2026-12-19
- Branch: `main`
- [x] Verified batch scheduling rejects capacity overflow without partially changing existing stack contents.
- [x] Verified procedure-scope expansion reserves the complete scope before mutation.
- [x] Verified successful batch scheduling preserves source execution order.
- [x] Verified marker removal clears removed backing slots and preserves stack invariants.
- [x] Verified ExecutionStack.Clear clears retained backing-array references.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429856780` and Runner Diagnostic run `50429856749` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Implementation commits: `5d6df9ec4d8c82ddd0a47962fbc90815b8cc561b`, `943f8485e43f20b05c75f7b0afbec0393a5104dd`.