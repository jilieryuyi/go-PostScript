# Increment 573 — concurrent registry observation and callback reentry

- Date: 2026-12-19
- Branch: `main`
- [x] Added concurrent writer/read coverage for Register, Has, and Names.
- [x] Asserted Names results are lexically sorted detached snapshots and cannot mutate registry-owned state.
- [x] Added callback reentry coverage: an executing callback calls Has, Names, and Register to add a second operator.
- [x] Kept all cases grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [x] CI outcome: Go CI run `50429424542` and Runner Diagnostic run `50429424624` failed; both job records expose `steps=null` and `logs_url=null`, so no Go test output or actionable root cause is available. Local tests remain unexecuted; no pass is claimed.
- Implementation commit: `2df84b39706d8b4727798c502182ddcecc60d7f7`.
