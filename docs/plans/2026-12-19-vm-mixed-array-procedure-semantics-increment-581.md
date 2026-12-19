# Increment 581 — mixed executable-array and procedure semantics

- Date: 2026-12-19
- Branch: `main`
- [x] Verified `ExecuteOnly` arrays remain executable through the dedicated executable snapshot path.
- [x] Verified nested executable arrays and explicitly invoked procedures preserve operand results and source execution order.
- [x] Verified array expansion uses a detached snapshot: a callback mutating the backing array does not rewrite already scheduled work.
- [x] Grouped coverage in `vm/vm_test.go`.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [ ] CI outcome pending.
- Test commit: `c206c772dfcc82cf9674859dc3573f269ad85de8`.