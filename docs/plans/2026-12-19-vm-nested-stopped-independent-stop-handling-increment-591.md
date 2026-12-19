# Increment 591 — independently catch stop in nested Stopped scopes

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing nested Stopped tests; identify missing case where both inner and outer scopes independently catch a stop.
- [x] Add regression to existing `vm/vm_test.go`: inner Stopped catches first stop, outer body resumes, then outer Stopped catches a second stop.
- [x] Verify each scope returns its own true result, inner post-stop work is discarded, outer continuation runs, and outer post-stop work is discarded.
- [ ] Verify operand order and empty execution stack.
- [x] Keep tests in `vm/vm_test.go`; change production code only if a defect is exposed.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.

- Test commit: `890055978729510afc14d913d99c294f2e99e2ed`.
