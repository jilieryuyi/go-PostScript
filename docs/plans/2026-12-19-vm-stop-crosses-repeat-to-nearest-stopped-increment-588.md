# Increment 588 — stop crossing Repeat to nearest Stopped scope

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing interleaved Loop/Repeat/Stopped tests and identify an uncovered control-scope ordering.
- [x] Add a regression in existing `vm/vm_test.go` where `stop` executes inside a Repeat nested in an outer Stopped scope.
- [x] Verify stop terminates the nearest Stopped scope, also discarding intervening Repeat work and iterations.
- [x] Verify the Stopped boolean result, preserved operand side effects, following outer program execution, and empty execution stack.
- [x] Keep tests grouped in `vm/vm_test.go`; make production changes only if the regression exposes a defect.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked after test commit: commit status `pending`, `total_count=0`; no workflow runs were visible at check time.

- Test commit: `c429bbe88e9d006047e90470087fa844a1e19b60`.
